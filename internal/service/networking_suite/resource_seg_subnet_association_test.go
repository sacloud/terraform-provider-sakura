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

func TestAccSakuraNetworkingSuiteSEGSubnetAssociation_basic(t *testing.T) {
	const resourceName = "sakura_networking_suite_seg_subnet_association.foobar"
	name := test.RandomName()
	endpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE_SEG")
	if endpoint == "" {
		endpoint = networkingsuiteseg.DefaultAPIRootURL
	}
	region, zone := getRegionAndZone(t, endpoint)

	var association v1.ReadSubnetAssociation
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
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGSubnetAssociation_basic, name, region, zone),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraNetworkingSuiteSEGSubnetAssociationExists(resourceName, &association),
					resource.TestCheckResourceAttrSet(resourceName, "srn"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "zone", zone),
					resource.TestCheckResourceAttrPair(resourceName, "gateway_srn", "sakura_networking_suite_seg_gateway.foobar", "srn"),
					resource.TestCheckResourceAttrPair(resourceName, "subnet_srn", "sakura_networking_suite_subnet.foobar", "srn"),
					resource.TestCheckResourceAttrPair(resourceName, "address_srn", "sakura_networking_suite_address.foobar", "srn"),
					resource.TestCheckResourceAttrSet(resourceName, "status"),
					resource.TestCheckResourceAttr(resourceName, "active_service_route_srns.#", "0"),
				),
			},
		},
	})
}

func TestAccImportSakuraNetworkingSuiteSEGSubnetAssociation_basic(t *testing.T) {
	const resourceName = "sakura_networking_suite_seg_subnet_association.foobar"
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
			testCheckSakuraNetworkingSuiteSEGSubnetAssociationDestroy,
			testCheckSakuraNetworkingSuiteSEGGatewayDestroy,
			testCheckSakuraNetworkingSuiteAddressDestroy,
			testCheckSakuraNetworkingSuiteSubnetDestroy,
			testCheckSakuraNetworkingSuiteSubnetGroupDestroy,
		),
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGSubnetAssociation_basic, name, region, zone),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore:              []string{"status"}, // Status can change between creation and import.
				ImportStateVerifyIdentifierAttribute: "srn",
				ImportStateIdFunc:                    testSEGImportID(resourceName, false),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore:              []string{"status"},
				ImportStateVerifyIdentifierAttribute: "srn",
				ImportStateIdFunc:                    testSEGImportID(resourceName, true),
			},
		},
	})
}

func testCheckSakuraNetworkingSuiteSEGSubnetAssociationExists(name string, association *v1.ReadSubnetAssociation) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource not found: %s", name)
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse subnet association SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure subnet association client zone: %w", err)
		}
		segClient, err := networkingsuiteseg.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create networking suite SEG client: %w", err)
		}
		found, err := networkingsuiteseg.NewSubnetAssociationOp(segClient).Read(context.Background(), id)
		if err != nil {
			return fmt.Errorf("failed to read subnet association %s: %w", id, err)
		}
		if found.Srn != rs.Primary.Attributes["srn"] {
			return fmt.Errorf("subnet association SRN mismatch: got %s, expected %s", found.Srn, rs.Primary.Attributes["srn"])
		}
		*association = *found
		return nil
	}
}

func testCheckSakuraNetworkingSuiteSEGSubnetAssociationDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sakura_networking_suite_seg_subnet_association" || rs.Primary.Attributes["srn"] == "" {
			continue
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse subnet association SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure subnet association client zone: %w", err)
		}
		segClient, err := networkingsuiteseg.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create networking suite SEG client: %w", err)
		}
		_, err = networkingsuiteseg.NewSubnetAssociationOp(segClient).Read(context.Background(), id)
		if err == nil {
			return fmt.Errorf("subnet association still exists: %s", id)
		}
		if !saclient.IsNotFoundError(err) {
			return fmt.Errorf("failed to verify subnet association %s was deleted: %w", id, err)
		}
	}
	return nil
}

const testAccSakuraNetworkingSuiteSEGSubnetAssociation_basic = `
resource "sakura_networking_suite_subnet_group" "foobar" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_subnet" "foobar" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/28"
  zone               = "{{ .arg2 }}"
  subnet_group_srn   = sakura_networking_suite_subnet_group.foobar.srn
}

resource "sakura_networking_suite_seg_gateway" "foobar" {
  name             = "{{ .arg0 }}"
  description      = "description"
  region           = "{{ .arg1 }}"
  zone             = "{{ .arg2 }}"
  subnet_group_srn = sakura_networking_suite_subnet_group.foobar.srn
  gateway_class    = "private_access_p2p"
}

resource "sakura_networking_suite_address" "foobar" {
  subnet_srn = sakura_networking_suite_subnet.foobar.srn
}

resource "sakura_networking_suite_seg_subnet_association" "foobar" {
  name        = "{{ .arg0 }}"
  gateway_srn = sakura_networking_suite_seg_gateway.foobar.srn
  subnet_srn  = sakura_networking_suite_subnet.foobar.srn
  address_srn = sakura_networking_suite_address.foobar.srn
  zone        = "{{ .arg2 }}"
}
`
