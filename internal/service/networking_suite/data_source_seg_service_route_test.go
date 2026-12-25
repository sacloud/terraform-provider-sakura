// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	networkingsuiteseg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraDataSourceNetworkingSuiteSEGServiceRoute_basic(t *testing.T) {
	// The profile must support the gateway's P2P class and the selected region and zone.
	test.SkipIfEnvIsNotSet(t, "SAKURA_NETWORKING_SUITE_SEG_SERVICE_ACCESS_PROFILE_SRN")

	endpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE_SEG")
	if endpoint == "" {
		endpoint = networkingsuiteseg.DefaultAPIRootURL
	}
	region, zone := getRegionAndZone(t, endpoint)
	profileSRN := os.Getenv("SAKURA_NETWORKING_SUITE_SEG_SERVICE_ACCESS_PROFILE_SRN")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testCheckSakuraNetworkingSuiteSEGServiceRouteDestroy,
			testCheckSakuraNetworkingSuiteSEGGatewayDestroy,
			testCheckSakuraNetworkingSuiteSubnetGroupDestroy,
		),
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDataSourceNetworkingSuiteSEGServiceRoute, test.RandomName(), region, zone, profileSRN),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_srn", "srn", "sakura_networking_suite_seg_service_route.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_srn", "name", "sakura_networking_suite_seg_service_route.test", "name"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_srn", "gateway_srn", "sakura_networking_suite_seg_service_route.test", "gateway_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_srn", "region", "sakura_networking_suite_seg_service_route.test", "region"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_srn", "rule.backend.service_access_profile_srn", "sakura_networking_suite_seg_service_route.test", "rule.backend.service_access_profile_srn"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_service_route.by_srn", "zone", zone),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_name", "srn", "sakura_networking_suite_seg_service_route.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_name", "name", "sakura_networking_suite_seg_service_route.test", "name"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_name", "gateway_srn", "sakura_networking_suite_seg_service_route.test", "gateway_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_name", "region", "sakura_networking_suite_seg_service_route.test", "region"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_service_route.by_name", "rule.backend.service_access_profile_srn", "sakura_networking_suite_seg_service_route.test", "rule.backend.service_access_profile_srn"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_service_route.by_name", "zone", zone),
				),
			},
		},
	})
}

const testAccSakuraDataSourceNetworkingSuiteSEGServiceRoute = `
resource "sakura_networking_suite_subnet_group" "test" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_seg_gateway" "test" {
  name             = "{{ .arg0 }}"
  description      = "test gateway"
  region           = "{{ .arg1 }}"
  zone             = "{{ .arg2 }}"
  subnet_group_srn = sakura_networking_suite_subnet_group.test.srn
  gateway_class    = "private_access_p2p"
}

resource "sakura_networking_suite_seg_service_route" "test" {
  name        = "{{ .arg0 }}"
  gateway_srn = sakura_networking_suite_seg_gateway.test.srn
  region      = "{{ .arg1 }}"
  zone        = "{{ .arg2 }}"

  rule = {
    backend = {
      service_access_profile_srn = "{{ .arg3 }}"
    }
  }
}

data "sakura_networking_suite_seg_service_route" "by_srn" {
  srn  = sakura_networking_suite_seg_service_route.test.srn
  zone = "{{ .arg2 }}"
}

data "sakura_networking_suite_seg_service_route" "by_name" {
  name       = sakura_networking_suite_seg_service_route.test.name
  zone       = "{{ .arg2 }}"
  depends_on = [sakura_networking_suite_seg_service_route.test]
}
`
