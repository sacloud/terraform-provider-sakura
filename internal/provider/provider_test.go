// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package sakura

import (
	"context"
	"iter"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/sacloud/sacloud-sdk-go/api/iaas"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/defaults"
	"github.com/stretchr/testify/require"
)

func envs() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, entry := range os.Environ() {
			if k, v, ok := strings.Cut(entry, "="); !ok {
				continue
			} else if ok = yield(k, v); !ok {
				return
			}
		}
	}
}

func isolateProviderEnvironment(t *testing.T) string {
	t.Helper()
	for k, v := range envs() {
		switch {
		case !strings.HasPrefix(k, "SAKURA_"):
			continue
		case !strings.HasPrefix(k, "SAKURACLOUD_"):
			continue
		case !strings.HasPrefix(k, "USACLOUD_"):
			continue
		default:
			require.NoError(t, os.Unsetenv(k))
			t.Cleanup(func() {
				if err := os.Setenv(k, v); err != nil {
					t.Errorf("restore environment variable %s: %v", k, err)
				}
			})
		}
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	t.Setenv("SAKURA_PROFILE_DIR", dir)
	return dir
}

func providerConfig(t *testing.T, p *sakuraProvider, values map[string]any) tfsdk.Config {
	var res provider.SchemaResponse

	t.Helper()
	ctx := t.Context()
	p.Schema(ctx, provider.SchemaRequest{}, &res)
	require.False(t, res.Diagnostics.HasError(), "%v", res.Diagnostics)

	attrs := make(map[string]tftypes.Value, len(res.Schema.Attributes))
	for name, attribute := range res.Schema.Attributes {
		typ := attribute.GetType().TerraformType(ctx)
		attrs[name] = tftypes.NewValue(typ, values[name])
	}
	return tfsdk.Config{
		Schema: res.Schema,
		Raw:    tftypes.NewValue(res.Schema.Type().TerraformType(ctx), attrs),
	}
}

func profileFixture(name, prefix string) *saclient.Profile {
	return &saclient.Profile{
		Name: name,
		Attributes: map[string]any{
			"AccessToken":          prefix + "-token",
			"AccessTokenSecret":    prefix + "-secret",
			"Zone":                 prefix + "-zone",
			"Zones":                []string{prefix + "-zone1", prefix + "-zone2"},
			"TraceMode":            "api",
			"AcceptLanguage":       "ja-JP",
			"APIRootURL":           "https://" + prefix + ".example.test",
			"RetryMax":             7,
			"RetryWaitMin":         3,
			"RetryWaitMax":         6,
			"HTTPRequestTimeout":   2,
			"HTTPRequestRateLimit": 4,
		},
	}
}

func profileSettings(prefix string) map[string]any {
	return map[string]any{
		"AccessToken":         prefix + "-token",
		"AccessTokenSecret":   prefix + "-secret",
		"Zone":                prefix + "-zone",
		"Zones":               []string{prefix + "-zone1", prefix + "-zone2"},
		"TraceMode":           "api",
		"AcceptLanguage":      "ja-JP",
		"APIRootURL":          "https://" + prefix + ".example.test",
		"RetryMax":            int64(7),
		"RetryWaitMin":        int64(3),
		"RetryWaitMax":        int64(6),
		"APIRequestTimeout":   2 * time.Second,
		"APIRequestRateLimit": int64(4),
	}
}

func TestConfigureProfile(t *testing.T) {
	zones := func(values ...string) []tftypes.Value {
		result := make([]tftypes.Value, 0, len(values))
		for _, value := range values {
			result = append(result, tftypes.NewValue(tftypes.String, value))
		}
		return result
	}
	overrides := map[string]any{
		"token": "config-token", "secret": "config-secret",
		"zone": "config-zone", "zones": zones("config-zone1", "config-zone2"),
		"trace": "http", "api_root_url": "https://config.example.test",
		"retry_max": 8, "retry_wait_min": 2, "retry_wait_max": 9,
		"api_request_timeout": 11, "api_request_rate_limit": 6,
	}
	overrideSettings := map[string]any{
		"AccessToken": "config-token", "AccessTokenSecret": "config-secret",
		"Zone": "config-zone", "Zones": []string{"config-zone1", "config-zone2"},
		"TraceMode": "http", "AcceptLanguage": "ja-JP",
		"APIRootURL": "https://config.example.test",
		"RetryMax":   int64(8), "RetryWaitMin": int64(2), "RetryWaitMax": int64(9),
		"APIRequestTimeout": 11 * time.Second, "APIRequestRateLimit": int64(6),
	}
	defaultValues := map[string]any{
		"zone": defaults.Zone, "zones": zones(iaas.SakuraCloudZones...),
		"retry_max": defaults.RetryMax, "api_request_timeout": defaults.APIRequestTimeout, "api_request_rate_limit": defaults.APIRequestRateLimit,
	}
	defaultSettings := map[string]any{
		"Zone": defaults.Zone, "Zones": iaas.SakuraCloudZones,
		"RetryMax": int64(defaults.RetryMax), "APIRequestTimeout": time.Duration(defaults.APIRequestTimeout) * time.Second, "APIRequestRateLimit": int64(defaults.APIRequestRateLimit),
	}

	partialSettings := profileSettings("test")
	partialSettings["AccessToken"] = "config-token"
	partialSettings["AccessTokenSecret"] = "config-secret"
	partialSettings["Zone"] = "config-zone"

	languageSettings := profileSettings("test")
	languageSettings["AcceptLanguage"] = "en-US"

	withDefaults := profileSettings("default")
	for key, value := range defaultSettings {
		withDefaults[key] = value
	}

	withTestDefaults := profileSettings("test")
	for key, value := range defaultSettings {
		withTestDefaults[key] = value
	}

	testWithDefaults := map[string]any{"profile": "test"}
	for key, value := range defaultValues {
		testWithDefaults[key] = value
	}

	tests := []struct {
		name     string
		profiles []string
		current  string
		values   map[string]any
		env      map[string]string
		want     map[string]any
		selected string
		wantErr  string
	}{
		{
			name:   "no profile",
			values: defaultValues,
			want:   defaultSettings,
		},
		{
			name:     "current profile",
			profiles: []string{"default", "test"},
			current:  "test",
			want:     profileSettings("test"),
			selected: "test",
		},
		{
			name:     "current profile with partial overrides",
			profiles: []string{"default", "test"},
			current:  "test",
			values:   map[string]any{"token": "config-token", "secret": "config-secret", "zone": "config-zone"},
			want:     partialSettings,
			selected: "test",
		},
		{
			name:     "current profile with config overrides",
			profiles: []string{"default", "test"},
			current:  "test",
			values:   overrides,
			want:     overrideSettings,
			selected: "test",
		},
		{
			name:     "language override from environment",
			profiles: []string{"test"},
			current:  "test",
			env:      map[string]string{"SAKURA_ACCEPT_LANGUAGE": "en-US"},
			want:     languageSettings,
			selected: "test",
		},
		{
			name:     "default current profile with defaults",
			profiles: []string{"default"},
			current:  "default",
			values:   defaultValues,
			want:     withDefaults,
			selected: "default",
		},
		{
			name:     "default current profile with empty config",
			profiles: []string{"default"},
			current:  "default",
			want:     profileSettings("default"),
			selected: "default",
		},
		{
			name:     "default current profile with overrides",
			profiles: []string{"default"},
			current:  "default",
			values:   overrides,
			want:     overrideSettings,
			selected: "default",
		},
		{
			name:     "missing explicit profile",
			profiles: []string{"default"},
			values:   map[string]any{"profile": "test"},
			wantErr:  "failed to open",
		},
		{
			name:     "explicit profile with defaults",
			profiles: []string{"default", "test"},
			current:  "default",
			values:   testWithDefaults,
			want:     withTestDefaults,
			selected: "test",
		},
		{
			name:     "explicit profile with empty config",
			profiles: []string{"default", "test"},
			current:  "default",
			values:   map[string]any{"profile": "test"},
			want:     profileSettings("test"),
			selected: "test",
		},
		{
			name:     "default profile without current selection",
			profiles: []string{"default"},
			want:     map[string]any{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := isolateProviderEnvironment(t)
			ctx := t.Context()
			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			op, err := saclient.NewProfileOp([]string{"SAKURA_PROFILE_DIR=" + dir})
			require.NoError(t, err)

			for _, name := range tt.profiles {
				require.NoError(t, op.Create(profileFixture(name, name)))
			}
			if tt.current != "" {
				require.NoError(t, op.SetCurrentName(tt.current))
			}

			p := &sakuraProvider{version: "test"}
			var resp provider.ConfigureResponse
			p.Configure(ctx, provider.ConfigureRequest{Config: providerConfig(t, p, tt.values)}, &resp)
			if tt.wantErr != "" {
				require.True(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
				require.Contains(t, resp.Diagnostics.Errors()[0].Detail(), tt.wantErr)
				require.Contains(t, resp.Diagnostics.Errors()[0].Detail(), "test")
				return
			}

			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			require.NotNil(t, p.client)

			actual := p.client.SaClient.JSON()
			for key, value := range tt.want {
				require.Equal(t, value, actual[key], "setting %s", key)
			}

			profile, err := p.client.SaClient.Profile()
			require.NoError(t, err)

			if tt.selected == "" {
				require.Nil(t, profile)
				require.NotContains(t, actual, "AccessToken")
				require.NotContains(t, actual, "AccessTokenSecret")
			} else {
				require.NotNil(t, profile)
				require.Equal(t, tt.selected, profile.Name)
			}
		})
	}
}

func TestConfigureProfileDirectoryServiceClient(t *testing.T) {
	dir := isolateProviderEnvironment(t)
	ctx := t.Context()

	op, err := saclient.NewProfileOp([]string{"SAKURA_PROFILE_DIR=" + dir})
	require.NoError(t, err)
	require.NoError(t, op.Create(profileFixture("test", "test")))

	p := &sakuraProvider{version: "test"}
	req := provider.ConfigureRequest{Config: providerConfig(t, p, map[string]any{"profile": "test"})}
	var res provider.ConfigureResponse

	p.Configure(ctx, req, &res)
	require.False(t, res.Diagnostics.HasError(), "%v", res.Diagnostics)
	require.NotNil(t, p.client)
	require.Same(t, p.client, res.DataSourceData)
	require.Same(t, p.client, res.ResourceData)
	profileDir, profileName := p.client.SaClient.ProfileName()
	require.NotNil(t, profileDir)
	require.NotNil(t, profileName)
	require.Equal(t, dir, *profileDir)
	require.Equal(t, "test", *profileName)

	type credentials struct{ token, secret string }
	requests := make(chan credentials, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, secret, _ := r.BasicAuth()
		requests <- credentials{token, secret}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	_, err = p.client.Do(context.Background(), http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	require.Equal(t, credentials{"test-token", "test-secret"}, <-requests)
}
