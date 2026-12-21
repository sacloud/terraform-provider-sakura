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

func TestAccSakuraNetworkingSuiteSEGServiceRoute_basic(t *testing.T) {
	// The profile must support the gateway's P2P class and the selected region and zone.
	test.SkipIfEnvIsNotSet(t, "SAKURA_NETWORKING_SUITE_SEG_SERVICE_ACCESS_PROFILE_SRN")

	const resourceName = "sakura_networking_suite_seg_service_route.foobar"
	name := test.RandomName()
	endpoint := os.Getenv("SAKURA_ENDPOINTS_NETWORKING_SUITE_SEG")
	if endpoint == "" {
		endpoint = networkingsuiteseg.DefaultAPIRootURL
	}
	region, zone := getRegionAndZone(t, endpoint)
	profileSRN := os.Getenv("SAKURA_NETWORKING_SUITE_SEG_SERVICE_ACCESS_PROFILE_SRN")

	var route v1.ReadServiceRoute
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
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGServiceRoute_basic, name, region, zone, profileSRN),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraNetworkingSuiteSEGServiceRouteExists(resourceName, &route),
					resource.TestCheckResourceAttrSet(resourceName, "srn"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "region", region),
					resource.TestCheckResourceAttr(resourceName, "zone", zone),
					resource.TestCheckResourceAttrPair(resourceName, "gateway_srn", "sakura_networking_suite_seg_gateway.foobar", "srn"),
					resource.TestCheckResourceAttr(resourceName, "rule.backend.service_access_profile_srn", profileSRN),
				),
			},
		},
	})
}

func TestAccImportSakuraNetworkingSuiteSEGServiceRoute_basic(t *testing.T) {
	test.SkipIfEnvIsNotSet(t, "SAKURA_NETWORKING_SUITE_SEG_SERVICE_ACCESS_PROFILE_SRN")

	const resourceName = "sakura_networking_suite_seg_service_route.foobar"
	name := test.RandomName()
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
				Config: test.BuildConfigWithArgs(testAccSakuraNetworkingSuiteSEGServiceRoute_basic, name, region, zone, profileSRN),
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

func testCheckSakuraNetworkingSuiteSEGServiceRouteExists(name string, route *v1.ReadServiceRoute) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource not found: %s", name)
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse service route SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure service route client zone: %w", err)
		}
		segClient, err := networkingsuiteseg.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create networking suite SEG client: %w", err)
		}
		found, err := networkingsuiteseg.NewServiceRouteOp(segClient).Read(context.Background(), id)
		if err != nil {
			return fmt.Errorf("failed to read service route %s: %w", id, err)
		}
		if found.Srn != rs.Primary.Attributes["srn"] {
			return fmt.Errorf("service route SRN mismatch: got %s, expected %s", found.Srn, rs.Primary.Attributes["srn"])
		}
		*route = *found
		return nil
	}
}

func testCheckSakuraNetworkingSuiteSEGServiceRouteDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sakura_networking_suite_seg_service_route" || rs.Primary.Attributes["srn"] == "" {
			continue
		}
		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse service route SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure service route client zone: %w", err)
		}
		segClient, err := networkingsuiteseg.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create networking suite SEG client: %w", err)
		}
		_, err = networkingsuiteseg.NewServiceRouteOp(segClient).Read(context.Background(), id)
		if err == nil {
			return fmt.Errorf("service route still exists: %s", id)
		}
		if !saclient.IsNotFoundError(err) {
			return fmt.Errorf("failed to verify service route %s was deleted: %w", id, err)
		}
	}
	return nil
}

const testAccSakuraNetworkingSuiteSEGServiceRoute_basic = `
resource "sakura_networking_suite_subnet_group" "foobar" {
  name               = "{{ .arg0 }}"
  ipv4_address_range = "192.168.10.0/24"
  region             = "{{ .arg1 }}"
  zone               = "{{ .arg2 }}"
}

resource "sakura_networking_suite_seg_gateway" "foobar" {
  name             = "{{ .arg0 }}"
  description      = "description"
  region           = "{{ .arg1 }}"
  zone             = "{{ .arg2 }}"
  subnet_group_srn = sakura_networking_suite_subnet_group.foobar.srn
  gateway_class    = "private_access_p2p"
}

resource "sakura_networking_suite_seg_service_route" "foobar" {
  name        = "{{ .arg0 }}"
  gateway_srn = sakura_networking_suite_seg_gateway.foobar.srn
  region      = "{{ .arg1 }}"
  zone        = "{{ .arg2 }}"

  rule = {
    backend = {
      service_access_profile_srn = "{{ .arg3 }}"
    }
  }
}
`
