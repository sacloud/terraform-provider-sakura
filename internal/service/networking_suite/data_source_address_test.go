// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraDataSourceNetworkingSuiteAddress_basic(t *testing.T) {
	region, zone := getRegionAndZone(t, os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraNetworkingSuiteAddressDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDataSourceNetworkingSuiteAddress, test.RandomName(), region, zone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_address.by_srn", "srn", "sakura_networking_suite_address.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_address.by_srn", "subnet_srn", "sakura_networking_suite_subnet.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_address.by_srn", "ip_address", "sakura_networking_suite_address.test", "ip_address"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_address.by_srn", "address_type", "SERVICE_ENDPOINT_GATEWAY_ADDRESS"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_address.by_srn", "ip_version", "IPv4"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_address.by_ip", "srn", "sakura_networking_suite_address.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_address.by_ip", "subnet_srn", "sakura_networking_suite_subnet.test", "srn"),
					resource.TestCheckResourceAttrPair("data.sakura_networking_suite_address.by_ip", "ip_address", "sakura_networking_suite_address.test", "ip_address"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_address.by_ip", "address_type", "SERVICE_ENDPOINT_GATEWAY_ADDRESS"),
					resource.TestCheckResourceAttr("data.sakura_networking_suite_address.by_ip", "ip_version", "IPv4"),
				),
			},
		},
	})
}

const testAccSakuraDataSourceNetworkingSuiteAddress = `
resource "sakura_networking_suite_subnet_group" "test" {
  name = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region = "{{ .arg1 }}"
}

resource "sakura_networking_suite_subnet" "test" {
  name = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/28"
  zone = "{{ .arg2 }}"
  subnet_group_srn = sakura_networking_suite_subnet_group.test.srn
}

resource "sakura_networking_suite_address" "test" {
  subnet_srn = sakura_networking_suite_subnet.test.srn
  ip_address = "192.168.10.12"
}

data "sakura_networking_suite_address" "by_srn" {
  srn = sakura_networking_suite_address.test.srn
}

data "sakura_networking_suite_address" "by_ip" {
  subnet_srn = sakura_networking_suite_subnet.test.srn
  ip_address = sakura_networking_suite_address.test.ip_address
  depends_on = [sakura_networking_suite_address.test]
}
`
