// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package networking_suite_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	networkingsuite "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraNetworkingSuiteAddress_basic(t *testing.T) {
	region, zone := getRegionAndZone(t, os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE"))
	config := test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteAddress, test.RandomName(), region, zone)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraNetworkingSuiteAddressDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("sakura_networking_suite_address.auto", "srn"),
					resource.TestCheckResourceAttrSet("sakura_networking_suite_address.auto", "ip_address"),
					resource.TestCheckResourceAttr("sakura_networking_suite_address.auto", "address_type", "SERVICE_ENDPOINT_GATEWAY_ADDRESS"),
					resource.TestCheckResourceAttr("sakura_networking_suite_address.auto", "ip_version", "IPv4"),
					resource.TestCheckResourceAttrPair("sakura_networking_suite_address.auto", "subnet_srn", "sakura_networking_suite_subnet.test", "srn"),
					resource.TestCheckResourceAttrSet("sakura_networking_suite_address.specified", "srn"),
					resource.TestCheckResourceAttr("sakura_networking_suite_address.specified", "ip_address", "192.168.10.12"),
					resource.TestCheckResourceAttr("sakura_networking_suite_address.specified", "address_type", "SERVICE_ENDPOINT_GATEWAY_ADDRESS"),
					resource.TestCheckResourceAttr("sakura_networking_suite_address.specified", "ip_version", "IPv4"),
					resource.TestCheckResourceAttrPair("sakura_networking_suite_address.specified", "subnet_srn", "sakura_networking_suite_subnet.test", "srn"),
				),
			},
		},
	})
}

func TestAccImportSakuraNetworkingSuiteAddress_basic(t *testing.T) {
	rand := test.RandomName()
	region, zone := getRegionAndZone(t, os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE"))
	resourceName := "sakura_networking_suite_address.test"

	checkFn := func(s []*terraform.InstanceState) error {
		if len(s) != 1 {
			return fmt.Errorf("expected 1 state: %#v", s)
		}
		expects := map[string]string{
			"ip_address":   "192.168.10.12",
			"address_type": "SERVICE_ENDPOINT_GATEWAY_ADDRESS",
			"ip_version":   "IPv4",
		}
		if err := test.CompareStateMulti(s[0], expects); err != nil {
			return err
		}
		return test.StateNotEmptyMulti(s[0], "srn", "subnet_srn")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraNetworkingSuiteAddressDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteAddressImport, rand, region, zone),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateCheck:                     checkFn,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "srn",
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("resource not found: %s", resourceName)
					}
					return rs.Primary.Attributes["srn"], nil
				},
			},
		},
	})
}

func testCheckSakuraNetworkingSuiteAddressDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sakura_networking_suite_address" || rs.Primary.Attributes["srn"] == "" {
			continue
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse address SRN: %w", err)
		}
		saClient, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(common.GetZoneFromSRN(id)))
		if err != nil {
			return fmt.Errorf("failed toconfigure client zone: %w", err)
		}
		client, err := networkingsuite.NewClient(saClient)
		if err != nil {
			return fmt.Errorf("failed to create networking suite client: %w", err)
		}
		op := networkingsuite.NewAddressesOp(client)
		_, err = op.Read(context.Background(), id)
		if err == nil {
			return fmt.Errorf("address still exists: %s", id)
		}
		if !saclient.IsNotFoundError(err) {
			return fmt.Errorf("failed to read address %s: %w", id, err)
		}
	}
	return nil
}

const testAccSakuraNetworkingSuiteAddress = `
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

resource "sakura_networking_suite_address" "specified" {
  subnet_srn = sakura_networking_suite_subnet.test.srn
  ip_address = "192.168.10.12"
}

resource "sakura_networking_suite_address" "auto" {
  subnet_srn = sakura_networking_suite_subnet.test.srn
  # specifiedと指定のアドレスが重複しないように依存関係を設定。depends_onがないとConflict errorになる可能性がある
  depends_on = [sakura_networking_suite_address.specified]
}
`

const testAccSakuraNetworkingSuiteAddressImport = `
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
`
