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

func TestAccSakuraDataSourceNetworkingSuiteSEGSubnetAssociation_basic(t *testing.T) {
	endpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE_SEG")
	if endpoint == "" {
		endpoint = networkingsuiteseg.DefaultAPIRootURL
	}
	region, zone := getRegionAndZone(t, endpoint)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testCheckSakuraNetworkingSuiteSEGSubnetAssociationDestroy,
			testCheckSakuraNetworkingSuiteSEGGatewayDestroy,
			testCheckSakuraNetworkingSuiteAddressDestroy,
			testCheckSakuraNetworkingSuiteSubnetDestroy,
			testCheckSakuraNetworkingSuiteSubnetGroupDestroy,
		),
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDataSourceNetworkingSuiteSEGSubnetAssociation, test.RandomName(), region, zone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_srn", "srn", "sakura_networking_suite_seg_subnet_association.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_srn", "name", "sakura_networking_suite_seg_subnet_association.test", "name"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_srn", "gateway_srn", "sakura_networking_suite_seg_subnet_association.test", "gateway_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_srn", "subnet_srn", "sakura_networking_suite_seg_subnet_association.test", "subnet_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_srn", "address_srn", "sakura_networking_suite_seg_subnet_association.test", "address_srn"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_subnet_association.by_srn", "zone", zone),
					resource.TestCheckResourceAttrSet("data.sakura_networking_suite_seg_subnet_association.by_srn", "status"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_subnet_association.by_srn", "active_service_route_srns.#", "0"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_name", "srn", "sakura_networking_suite_seg_subnet_association.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_name", "name", "sakura_networking_suite_seg_subnet_association.test", "name"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_name", "gateway_srn", "sakura_networking_suite_seg_subnet_association.test", "gateway_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_name", "subnet_srn", "sakura_networking_suite_seg_subnet_association.test", "subnet_srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_seg_subnet_association.by_name", "address_srn", "sakura_networking_suite_seg_subnet_association.test", "address_srn"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_subnet_association.by_name", "zone", zone),
					resource.TestCheckResourceAttrSet("data.sakura_networking_suite_seg_subnet_association.by_name", "status"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_seg_subnet_association.by_name", "active_service_route_srns.#", "0"),
				),
			},
		},
	})
}

const testAccSakuraDataSourceNetworkingSuiteSEGSubnetAssociation = `
resource "sakura_networking_suite_subnet_group" "test" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_subnet" "test" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/28"
  zone               = "{{ .arg2 }}"
  subnet_group_srn   = sakura_networking_suite_subnet_group.test.srn
}

resource "sakura_networking_suite_seg_gateway" "test" {
  name               = "{{ .arg0 }}"
  description        = "test gateway"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
  subnet_group_srn   = sakura_networking_suite_subnet_group.test.srn
  gateway_class = "private_access_p2p"
}

resource "sakura_networking_suite_address" "test" {
  subnet_srn = sakura_networking_suite_subnet.test.srn
}

resource "sakura_networking_suite_seg_subnet_association" "test" {
  name        = "{{ .arg0 }}"
  gateway_srn = sakura_networking_suite_seg_gateway.test.srn
  subnet_srn  = sakura_networking_suite_subnet.test.srn
  address_srn = sakura_networking_suite_address.test.srn
  zone        = "{{ .arg2 }}"
}

data "sakura_networking_suite_seg_subnet_association" "by_srn" {
  srn  = sakura_networking_suite_seg_subnet_association.test.srn
  zone = "{{ .arg2 }}"
}

data "sakura_networking_suite_seg_subnet_association" "by_name" {
  name       = sakura_networking_suite_seg_subnet_association.test.name
  zone       = "{{ .arg2 }}"
  depends_on = [sakura_networking_suite_seg_subnet_association.test]
}
`
