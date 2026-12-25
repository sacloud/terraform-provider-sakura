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

func TestAccSakuraDataSourceNetworkingSuiteSEGGateway_basic(t *testing.T) {
	endpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE_SEG")
	if endpoint == "" {
		endpoint = networkingsuiteseg.DefaultAPIRootURL
	}
	region, zone := getRegionAndZone(t, endpoint)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testCheckSakuraNetworkingSuiteSEGGatewayDestroy,
			testCheckSakuraNetworkingSuiteSubnetGroupDestroy,
		),
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDataSourceNetworkingSuiteSEGGateway, test.RandomName(), region, zone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_srn", "srn", "sakura_networking_suite_seg_gateway.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_srn", "name", "sakura_networking_suite_seg_gateway.test", "name"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_srn", "description", "sakura_networking_suite_seg_gateway.test", "description"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_srn", "region", "sakura_networking_suite_seg_gateway.test", "region"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_srn", "subnet_group_srn", "sakura_networking_suite_seg_gateway.test", "subnet_group_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_srn", "gateway_class", "sakura_networking_suite_seg_gateway.test", "gateway_class"),
					resource.TestCheckResourceAttrSet("data.sakura_networking_suite_seg_gateway.by_srn", "status"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_gateway.by_srn", "zone", zone),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_name", "srn", "sakura_networking_suite_seg_gateway.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_name", "name", "sakura_networking_suite_seg_gateway.test", "name"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_name", "description", "sakura_networking_suite_seg_gateway.test", "description"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_name", "region", "sakura_networking_suite_seg_gateway.test", "region"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_name", "subnet_group_srn", "sakura_networking_suite_seg_gateway.test", "subnet_group_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_gateway.by_name", "gateway_class", "sakura_networking_suite_seg_gateway.test", "gateway_class"),
					resource.TestCheckResourceAttrSet("data.sakura_networking_suite_seg_gateway.by_name", "status"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_gateway.by_name", "zone", zone),
				),
			},
		},
	})
}

const testAccSakuraDataSourceNetworkingSuiteSEGGateway = `
resource "sakura_networking_suite_subnet_group" "test" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_seg_gateway" "test" {
  name               = "{{ .arg0 }}"
  description        = "test gateway"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
  subnet_group_srn   = sakura_networking_suite_subnet_group.test.srn
  gateway_class = "private_access_p2p"
}

data "sakura_networking_suite_seg_gateway" "by_srn" {
  srn  = sakura_networking_suite_seg_gateway.test.srn
  zone = "{{ .arg2 }}"
}

data "sakura_networking_suite_seg_gateway" "by_name" {
  name       = sakura_networking_suite_seg_gateway.test.name
  zone       = "{{ .arg2 }}"
  depends_on = [sakura_networking_suite_seg_gateway.test]
}
`
