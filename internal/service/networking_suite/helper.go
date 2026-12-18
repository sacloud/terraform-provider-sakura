// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	nws_seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	nws_seg_v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
)

func createClient(zone string, apiClient *common.APIClient) (*v1.Client, error) {
	client, err := apiClient.SaClient.DupWith(saclient.WithZone(zone))
	if err != nil {
		return nil, err
	}

	networkingSuiteClient, err := networkingsuite.NewClient(client)
	if err != nil {
		return nil, err
	}
	return networkingSuiteClient, nil
}

func createSEGClient(zone string, apiClient *common.APIClient) (*nws_seg_v1.Client, error) {
	client, err := apiClient.SaClient.DupWith(saclient.WithZone(zone))
	if err != nil {
		return nil, err
	}
	segClient, err := nws_seg.NewClient(client)
	if err != nil {
		return nil, err
	}
	return segClient, nil
}

func findSEGByName[T any](ctx context.Context, name, kind string, list func(context.Context, string) ([]T, string, error), getName func(T) string) (*T, error) {
	var found *T
	cursor := ""
	cursors := make(map[string]struct{})
	for {
		items, next, err := list(ctx, cursor)
		if err != nil {
			return nil, fmt.Errorf("failed to list networking suite SEG %ss: %w", kind, err)
		}
		for i := range items {
			if getName(items[i]) != name {
				continue
			}
			if found != nil {
				return nil, fmt.Errorf("multiple networking suite SEG %ss found with name=%q", kind, name)
			}
			found = &items[i]
		}
		if next == "" {
			break
		}
		if _, ok := cursors[next]; ok {
			return nil, fmt.Errorf("failed to list networking suite SEG %ss: repeated cursor %q", kind, next)
		}
		cursors[next] = struct{}{}
		cursor = next
	}
	if found == nil {
		return nil, fmt.Errorf("no networking suite SEG %s found with name=%q", kind, name)
	}
	return found, nil
}

func importZonalSRN(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, client *common.APIClient) {
	// Import format: zone/srn or srn
	parts := strings.Split(req.ID, "/")
	if len(parts) == 1 {
		zone := common.GetZone(types.StringUnknown(), client, &resp.Diagnostics)
		parts = []string{zone, parts[0]}
	}
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Import: ID Format Error", fmt.Sprintf("expected import ID format: zone/srn or srn, got: %q", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("srn"), parts[1])...)
}
