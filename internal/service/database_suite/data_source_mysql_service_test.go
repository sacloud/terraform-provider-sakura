// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package database_suite_test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraDataSourceDatabaseSuiteMySQLService_basic(t *testing.T) {
	const resourceName = "data.sakura_database_suite_mysql_service.test"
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
				Config: test.BuildConfigWithArgs(testAccSakuraDataSourceDatabaseSuiteMySQLService_basic, name, zone),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "srn", "sakura_database_suite_mysql_service.test", "srn"),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttr(resourceName, "engine_version", "9.7.4"),
					resource.TestCheckResourceAttr(resourceName, "instance_type", "4core_8gb_100gb"),
					resource.TestCheckResourceAttr(resourceName, "topology", "single"),
					resource.TestCheckResourceAttr(resourceName, "maintenance.day_of_week", "mon"),
					resource.TestCheckResourceAttr(resourceName, "maintenance.start_time", "02:00"),
					resource.TestCheckResourceAttr(resourceName, "monitoring_suite.enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "deletion_protection", "false"),
					resource.TestCheckResourceAttr(resourceName, "backup.enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "port", "3306"),
					resource.TestCheckResourceAttr(resourceName, "state", "running"),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
					resource.TestCheckResourceAttr(resourceName, "zone", zone),
				),
			},
		},
	})
}

const testAccSakuraDataSourceDatabaseSuiteMySQLService_basic = `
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
}

data "sakura_database_suite_mysql_service" "test" {
  srn  = sakura_database_suite_mysql_service.test.srn
  zone = "{{ .arg1 }}"
}
`
