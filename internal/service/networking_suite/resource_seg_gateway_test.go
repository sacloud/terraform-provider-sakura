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
	networkingsuiteseg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraNetworkingSuiteSEGGateway_basic(t *testing.T) {
	const resourceName = "sakura_networking_suite_seg_gateway.foobar"
	name := test.RandomName()
	endpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE_SEG")
	if endpoint == "" {
		endpoint = networkingsuiteseg.DefaultAPIRootURL
	}
	region, zone := getRegionAndZone(t, endpoint)

	var gateway v1.ReadGateway
	var createdSRN string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testCheckSakuraNetworkingSuiteSEGGatewayDestroy,
			testCheckSakuraNetworkingSuiteSubnetGroupDestroy,
		),
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGGateway_basic, name, region, zone),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraNetworkingSuiteSEGGatewayExists(resourceName, &gateway),
					resource.TestCheckResourceAttrSet(resourceName, "srn"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "description", "description"),
					resource.TestCheckResourceAttr(resourceName, "region", region),
					resource.TestCheckResourceAttr(resourceName, "zone", zone),
					resource.TestCheckResourceAttrPair(resourceName, "subnet_group_srn", "sakura_networking_suite_subnet_group.foobar", "srn"),
					resource.TestCheckResourceAttr(resourceName, "gateway_class", "private_access_p2p"),
					resource.TestCheckResourceAttrSet(resourceName, "status"),
					func(_ *terraform.State) error {
						createdSRN = gateway.Srn
						return nil
					},
				),
			},
			{
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGGateway_update, name, region, zone),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraNetworkingSuiteSEGGatewayExists(resourceName, &gateway),
					resource.TestCheckResourceAttr(resourceName, "name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceName, "description", "description-updated"),
					resource.TestCheckResourceAttr(resourceName, "region", region),
					resource.TestCheckResourceAttr(resourceName, "zone", zone),
					resource.TestCheckResourceAttrPair(resourceName, "subnet_group_srn", "sakura_networking_suite_subnet_group.foobar", "srn"),
					resource.TestCheckResourceAttr(resourceName, "gateway_class", "private_access_p2p"),
					resource.TestCheckResourceAttrSet(resourceName, "status"),
					func(_ *terraform.State) error {
						if gateway.Srn != createdSRN {
							return fmt.Errorf("gateway was replaced during update: %s -> %s", createdSRN, gateway.Srn)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccImportSakuraNetworkingSuiteSEGGateway_basic(t *testing.T) {
	const resourceName = "sakura_networking_suite_seg_gateway.foobar"
	name := test.RandomName()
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
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGGateway_basic, name, region, zone),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "srn",
				ImportStateIdFunc:                    testSEGImportID(resourceName, false),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "srn",
				ImportStateIdFunc:                    testSEGImportID(resourceName, true),
			},
		},
	})
}

func testSEGImportID(name string, withZone bool) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return "", fmt.Errorf("resource not found: %s", name)
		}
		id := rs.Primary.Attributes["srn"]
		if id == "" {
			return "", fmt.Errorf("SRN is not set for %s", name)
		}
		if withZone {
			zone := rs.Primary.Attributes["zone"]
			if zone == "" {
				return "", fmt.Errorf("zone is not set for %s", name)
			}
			return zone + "/" + id, nil
		}
		return id, nil
	}
}

func testCheckSakuraNetworkingSuiteSEGGatewayExists(name string, gateway *v1.ReadGateway) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource not found: %s", name)
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse gateway SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure gateway client zone: %w", err)
		}
		segClient, err := networkingsuiteseg.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create networking suite SEG client: %w", err)
		}
		found, err := networkingsuiteseg.NewGatewayOp(segClient).Read(context.Background(), id)
		if err != nil {
			return fmt.Errorf("failed to read gateway %s: %w", id, err)
		}
		if found.Srn != rs.Primary.Attributes["srn"] {
			return fmt.Errorf("gateway SRN mismatch: got %s, expected %s", found.Srn, rs.Primary.Attributes["srn"])
		}
		*gateway = *found
		return nil
	}
}

func testCheckSakuraNetworkingSuiteSEGGatewayDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sakura_networking_suite_seg_gateway" || rs.Primary.Attributes["srn"] == "" {
			continue
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse gateway SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure gateway client zone: %w", err)
		}
		segClient, err := networkingsuiteseg.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create networking suite SEG client: %w", err)
		}
		_, err = networkingsuiteseg.NewGatewayOp(segClient).Read(context.Background(), id)
		if err == nil {
			return fmt.Errorf("gateway still exists: %s", id)
		}
		if !saclient.IsNotFoundError(err) {
			return fmt.Errorf("failed to verify gateway %s was deleted: %w", id, err)
		}
	}
	return nil
}

const testAccSakuraNetworkingSuiteSEGGateway_basic = `
resource "sakura_networking_suite_subnet_group" "foobar" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_seg_gateway" "foobar" {
  name               = "{{ .arg0 }}"
  description        = "description"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
  subnet_group_srn   = sakura_networking_suite_subnet_group.foobar.srn
  gateway_class = "private_access_p2p"
}
`

const testAccSakuraNetworkingSuiteSEGGateway_update = `
resource "sakura_networking_suite_subnet_group" "foobar" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_seg_gateway" "foobar" {
  name               = "{{ .arg0 }}-updated"
  description        = "description-updated"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
  subnet_group_srn   = sakura_networking_suite_subnet_group.foobar.srn
  gateway_class = "private_access_p2p"
}
`
