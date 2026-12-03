// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package seg

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/sacloud/sacloud-sdk-go/api/iaas"
	seg "github.com/sacloud/sacloud-sdk-go/api/service-endpoint-gateway"
	v1 "github.com/sacloud/sacloud-sdk-go/api/service-endpoint-gateway/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
)

func isAvailableZoneForVSwitch(ctx context.Context, client *common.APIClient, zone string, vswitchID types.String, diags *diag.Diagnostics) error {
	iaasID := common.ExpandSakuraCloudID(vswitchID)

	swOp := iaas.NewSwitchOp(client)
	_, err := swOp.Read(ctx, zone, iaasID)
	if err != nil {
		if iaas.IsNotFoundError(err) {
			return err
		}
		diags.AddError("API Read Error", fmt.Sprintf("failed to read vSwitch[%s] : %s", vswitchID.ValueString(), err))
		return err
	}
	return nil
}

func getServiceEndpointGatewayAPIClient(client *common.APIClient, zone string) (*v1.Client, error) {
	clientAPI, err := client.SaClient.DupWith(saclient.WithZone(zone))
	if err != nil {
		return nil, err
	}
	return seg.NewClient(clientAPI)
}

func expandServersIPAddresses(d types.List) []v1.ModelsRemarkServerRemark {
	var servers []v1.ModelsRemarkServerRemark

	if d.IsNull() || d.IsUnknown() {
		return servers
	}

	ipList := common.TlistToStrings(d)
	for _, ip := range ipList {
		servers = append(servers, v1.ModelsRemarkServerRemark{
			IPAddress: ip,
		})
	}
	return servers
}

func expandSEGCreateRequest(d *segResourceModel) v1.ModelsApplianceCreateServiceEndpointGatewayRequest {
	return v1.ModelsApplianceCreateServiceEndpointGatewayRequest{
		Appliance: v1.ModelsApplianceApplianceCreateBody{
			Remark: v1.ModelsRemarkApplianceCreateRemark{
				Switch: v1.ModelsRemarkSwitchRemark{
					ID: d.VSwitchID.ValueString(),
				},
				Network: v1.ModelsRemarkNetworkRemark{
					NetworkMaskLen: d.NetMask.ValueInt32(),
				},
				Servers: expandServersIPAddresses(d.ServerIPAddresses),
			},
		},
	}
}

func expandSEGUpdateRequest(d *segResourceModel) v1.ModelsApplianceUpdateServiceEndpointGatewayRequest {
	dnsForwardSetting := expandDNSForwardingSettings(d.DNSForwarding)
	enabledServices := expandEndpointSetting(d.EndpointSetting)
	return v1.ModelsApplianceUpdateServiceEndpointGatewayRequest{
		Appliance: v1.ModelsApplianceApplianceUpdateBody{
			Settings: v1.ModelsSettingsApplianceSettings{
				ServiceEndpointGateway: v1.ModelsSettingsServiceEndpointGatewaySettings{
					EnabledServices: enabledServices,
					MonitoringSuite: func(enable types.Bool) v1.OptModelsSettingsMonitoringSuiteSettings {
						if enable.IsNull() || enable.IsUnknown() {
							return v1.OptModelsSettingsMonitoringSuiteSettings{
								Set: false,
							}
						}
						value := v1.ModelsSettingsMonitoringSuiteSettingsEnabledFalse
						if enable.ValueBool() {
							value = v1.ModelsSettingsMonitoringSuiteSettingsEnabledTrue
						}
						return v1.NewOptModelsSettingsMonitoringSuiteSettings(
							v1.ModelsSettingsMonitoringSuiteSettings{
								Enabled: value,
							},
						)
					}(d.MonitoringSuiteEnabled),
					DNSForwarding: dnsForwardSetting,
				},
			},
		},
	}
}

func expandEndpointSetting(d types.Object) []v1.ModelsSettingsEnabledService {
	var model segEndpointSettingModel

	if d.IsNull() || d.IsUnknown() {
		return []v1.ModelsSettingsEnabledService{}
	}

	diags := d.As(context.Background(), &model, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return []v1.ModelsSettingsEnabledService{}
	}

	var settings []v1.ModelsSettingsEnabledService

	if !model.ObjectStorageEndpoints.IsNull() {
		settings = append(settings, v1.ModelsSettingsEnabledService{
			Type: v1.ModelsSettingsEnabledServiceTypeObjectStorage,
			Config: v1.ModelsSettingsServiceConfig{
				Endpoints: common.TlistToStrings(model.ObjectStorageEndpoints),
			},
		})
	}

	if !model.MonitoringSuiteEndpoints.IsNull() {
		settings = append(settings, v1.ModelsSettingsEnabledService{
			Type: v1.ModelsSettingsEnabledServiceTypeMonitoringSuite,
			Config: v1.ModelsSettingsServiceConfig{
				Endpoints: common.TlistToStrings(model.MonitoringSuiteEndpoints),
			},
		})
	}

	if !model.ContainerRegistryEndpoints.IsNull() {
		settings = append(settings, v1.ModelsSettingsEnabledService{
			Type: v1.ModelsSettingsEnabledServiceTypeContainerRegistry,
			Config: v1.ModelsSettingsServiceConfig{
				Endpoints: common.TlistToStrings(model.ContainerRegistryEndpoints),
			},
		})
	}

	if !model.AIEngineEndpoints.IsNull() {
		settings = append(settings, v1.ModelsSettingsEnabledService{
			Type: v1.ModelsSettingsEnabledServiceTypeAIEngine,
			Config: v1.ModelsSettingsServiceConfig{
				Endpoints: common.TlistToStrings(model.AIEngineEndpoints),
			},
		})
	}

	if !model.SimpleAIEndpoints.IsNull() {
		settings = append(settings, v1.ModelsSettingsEnabledService{
			Type: v1.ModelsSettingsEnabledServiceTypeSimpleAI,
			Config: v1.ModelsSettingsServiceConfig{
				Endpoints: common.TlistToStrings(model.SimpleAIEndpoints),
			},
		})
	}

	if !model.AppRunDedicatedControlEnabled.IsNull() {
		settings = append(settings, v1.ModelsSettingsEnabledService{
			Type: v1.ModelsSettingsEnabledServiceTypeAppRunDedicatedControlPlane,
			Config: v1.ModelsSettingsServiceConfig{
				Mode: v1.NewOptModelsSettingsServiceConfigMode(
					func(enabled types.Bool) v1.ModelsSettingsServiceConfigMode {
						if enabled.ValueBool() {
							return v1.ModelsSettingsServiceConfigModeManaged
						}
						return v1.ModelsSettingsServiceConfigModeEmpty
					}(model.AppRunDedicatedControlEnabled),
				),
			},
		})
	}

	return settings
}

func expandDNSForwardingSettings(d types.Object) v1.OptModelsSettingsDNSForwardingSettings {
	var model segDNSForwardingModel

	if d.IsNull() || d.IsUnknown() {
		return v1.OptModelsSettingsDNSForwardingSettings{
			Set: false,
		}
	}

	diags := d.As(context.Background(), &model, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return v1.OptModelsSettingsDNSForwardingSettings{
			Set: false,
		}
	}
	return v1.NewOptModelsSettingsDNSForwardingSettings(
		v1.ModelsSettingsDNSForwardingSettings{
			Enabled: func(enable types.Bool) v1.ModelsSettingsDNSForwardingSettingsEnabled {
				if enable.ValueBool() {
					return v1.ModelsSettingsDNSForwardingSettingsEnabledTrue
				}
				return v1.ModelsSettingsDNSForwardingSettingsEnabledFalse
			}(model.Enabled),
			PrivateHostedZone: fromStringType(model.PrivateHostedZone),
			UpstreamDNS1:      fromStringList(model.DNSServers, 0),
			UpstreamDNS2:      fromStringList(model.DNSServers, 1),
		},
	)
}

func waitForInstanceStatus(ctx context.Context, api seg.ServiceEndpointGatewayAPI, id string, status v1.ModelsInstanceInstanceStatus) error {
	// Polling every 5 seconds until the instance reaches the desired status or context timeout occurs
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		ok, err := checkInstanceStatus(ctx, api, id, status)
		if err != nil {
			return err
		}
		if ok {
			return nil // desired status reached
		}
		select {
		case <-ctx.Done():
			return errors.New("timeout waiting for condition")
		case <-ticker.C:
			// retry
		}
	}
}

func checkInstanceStatus(ctx context.Context, api seg.ServiceEndpointGatewayAPI, id string,
	requestStatus v1.ModelsInstanceInstanceStatus) (bool, error) {
	resp, err := api.Read(ctx, id)
	if err != nil {
		return false, err
	}
	// nil check for status check
	if resp == nil {
		return false, errors.New("read response is nil")
	}

	currentStatus, set := resp.Appliance.Instance.Status.Get()
	if !set {
		return false, nil
	}
	return currentStatus == requestStatus, nil
}

var zeroString v1.OptString

func fromStringType(s types.String) v1.OptString {
	if s.IsNull() || s.IsUnknown() {
		return zeroString
	}

	return v1.NewOptString(s.ValueString())
}

func fromStringList(l types.List, i int) v1.OptString {
	if l.IsNull() || l.IsUnknown() {
		return zeroString
	}

	a := l.Elements()
	if len(a) <= i {
		return zeroString
	}

	if v, ok := a[i].(types.String); ok {
		return fromStringType(v)
	}

	return zeroString
}

func intoStringType(o v1.OptString) types.String {
	if s, ok := o.Get(); ok {
		return types.StringValue(s)
	}

	return types.StringNull()
}
