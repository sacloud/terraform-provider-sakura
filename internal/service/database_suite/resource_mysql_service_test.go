// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package database_suite_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	databasesuite "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraDatabaseSuiteMySQLService_basic(t *testing.T) {
	resourceName := "sakura_database_suite_mysql_service.test"
	name := test.RandomName()
	zone := os.Getenv("SAKURA_ZONE")
	if zone == "" {
		zone = "is1a"
	}
	var createdSRN string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraDatabaseSuiteMySQLServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDatabaseSuiteMySQLService_basic, name, zone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "srn"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "engine_version", "9.7.4"),
					resource.TestCheckResourceAttrSet(resourceName, "engine_version_actual"),
					resource.TestCheckResourceAttr(resourceName, "instance_type", "4core_8gb_100gb"),
					resource.TestCheckResourceAttr(resourceName, "user", "db_admin"),
					resource.TestCheckResourceAttr(resourceName, "topology", "single"),
					resource.TestCheckResourceAttr(resourceName, "deletion_protection", "false"),
					resource.TestCheckResourceAttr(resourceName, "maintenance.day_of_week", "mon"),
					resource.TestCheckResourceAttr(resourceName, "maintenance.start_time", "02:00"),
					resource.TestCheckResourceAttr(resourceName, "monitoring_suite.enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "backup.enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "zone", zone),
					resource.TestCheckNoResourceAttr(resourceName, "password_wo"),
					resource.TestCheckResourceAttr(resourceName, "password_wo_version", "1"),
					func(state *terraform.State) error {
						rs, ok := state.RootModule().Resources[resourceName]
						if !ok {
							return fmt.Errorf("resource not found: %s", resourceName)
						}
						createdSRN = rs.Primary.Attributes["srn"]
						return nil
					},
				),
			},
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDatabaseSuiteMySQLService_update, name+"-updated", zone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", name+"-updated"),
					resource.TestCheckResourceAttr(resourceName, "maintenance.day_of_week", "tue"),
					resource.TestCheckResourceAttr(resourceName, "maintenance.start_time", "03:30"),
					resource.TestCheckNoResourceAttr(resourceName, "password_wo"),
					resource.TestCheckResourceAttr(resourceName, "password_wo_version", "2"),
					func(state *terraform.State) error {
						rs, ok := state.RootModule().Resources[resourceName]
						if !ok {
							return fmt.Errorf("resource not found: %s", resourceName)
						}
						if rs.Primary.Attributes["srn"] != createdSRN {
							return fmt.Errorf("MySQL service was replaced during update: %s -> %s", createdSRN, rs.Primary.Attributes["srn"])
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccImportSakuraDatabaseSuiteMySQLService_basic(t *testing.T) {
	resourceName := "sakura_database_suite_mysql_service.test"
	name := test.RandomName()
	zone := os.Getenv("SAKURA_ZONE")
	if zone == "" {
		zone = "is1a"
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraDatabaseSuiteMySQLServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDatabaseSuiteMySQLService_basic, name, zone),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "srn",
				ImportStateVerifyIgnore:              []string{"user", "password_wo", "password_wo_version"},
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					rs, ok := state.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("resource not found: %s", resourceName)
					}
					srn := rs.Primary.Attributes["srn"]
					if srn == "" {
						return "", fmt.Errorf("resource has no SRN: %s", resourceName)
					}
					return zone + "/" + srn, nil
				},
			},
		},
	})
}

func TestAccSakuraDatabaseSuiteMySQLService_validation_settings(t *testing.T) {
	rand := test.RandomName()
	zone := os.Getenv("SAKURA_ZONE")
	if zone == "" {
		zone = "is1a"
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraDatabaseSuiteMySQLServiceDestroy,
		Steps: []resource.TestStep{
			{
				Config:      test.BuildConfigWithArgs(testAccSakuraDatabaseSuiteMySQLService_unknownSetting, rand, zone, "0.1.2", "4core_8gb_100gb"),
				ExpectError: regexp.MustCompile(`engine_version\[0.1.2\] not found. Available versions`),
			},
			{
				Config:      test.BuildConfigWithArgs(testAccSakuraDatabaseSuiteMySQLService_unknownSetting, rand, zone, "9.7.4", "100core_100gb_100gb"),
				ExpectError: regexp.MustCompile(`instance_type\[100core_100gb_100gb\] not found. Available instance types`),
			},
		},
	})
}

func testCheckSakuraDatabaseSuiteMySQLServiceDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "sakura_database_suite_mysql_service" || rs.Primary.Attributes["srn"] == "" {
			continue
		}

		id, err := srn.Parse(rs.Primary.Attributes["srn"])
		if err != nil {
			return fmt.Errorf("failed to parse MySQL service SRN: %w", err)
		}
		client, err := test.AccClientGetter().SaClient.DupWith(saclient.WithZone(rs.Primary.Attributes["zone"]))
		if err != nil {
			return fmt.Errorf("failed to configure MySQL service client zone: %w", err)
		}
		dbClient, err := databasesuite.NewClient(client)
		if err != nil {
			return fmt.Errorf("failed to create Database Suite API client: %w", err)
		}
		service, err := databasesuite.NewDatabaseServiceOp(dbClient).Read(context.Background(), id)
		if err == nil && service.State != v1.DbServiceStateDeleted {
			return fmt.Errorf("MySQL service still exists: %s", id)
		}
		if err != nil && !saclient.IsNotFoundError(err) {
			return fmt.Errorf("failed to read MySQL service %s: %w", id, err)
		}
	}
	return nil
}

const testAccSakuraDatabaseSuiteMySQLService_basic = `
resource "sakura_database_suite_mysql_service" "test" {
  name                = "{{ .arg0 }}"
  engine_version      = "9.7.4"
  instance_type       = "4core_8gb_100gb"
  user                = "db_admin"
  password_wo         = "Example-password-123!"
  password_wo_version = 1
  zone                = "{{ .arg1 }}"

  maintenance = {
    day_of_week = "mon"
    start_time  = "02:00"
  }

  monitoring_suite = {
    enabled = false
  }

  backup = {
    enabled = false
  }
}
`

const testAccSakuraDatabaseSuiteMySQLService_update = `
resource "sakura_database_suite_mysql_service" "test" {
  name                = "{{ .arg0 }}"
  engine_version      = "9.7.4"
  instance_type       = "4core_8gb_100gb"
  user                = "db_admin"
  password_wo         = "Example-password-updated-123!"
  password_wo_version = 2
  zone                = "{{ .arg1 }}"

  maintenance = {
    day_of_week = "tue"
    start_time  = "03:30"
  }

  monitoring_suite = {
    enabled = false
  }

  backup = {
    enabled = false
  }
}
`

const testAccSakuraDatabaseSuiteMySQLService_unknownSetting = `
resource "sakura_database_suite_mysql_service" "test" {
  name                = "{{ .arg0 }}"
  engine_version      = "{{ .arg2 }}"
  instance_type       = "{{ .arg3 }}"
  user                = "db_admin"
  password_wo         = "Example-password-123!"
  password_wo_version = 1
  zone                = "{{ .arg1 }}"

  maintenance = {
    day_of_week = "mon"
    start_time  = "02:00"
  }
}
`
