// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package simple_ai_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraDataSourceSimpleAIWorkspace_basic(t *testing.T) {
	rand := test.RandomName()
	var workspace v1.Workspace

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraSimpleAIWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraDataSourceSimpleAIWorkspace_byName, rand),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraSimpleAIWorkspaceExists("sakura_simple_ai_workspace.foobar", &workspace),
					test.CheckSakuraDataSourceExists("data.sakura_simple_ai_workspace.by_name"),
					test.CheckSakuraDataSourceExists("data.sakura_simple_ai_workspace.by_id"),
					resource.TestCheckResourceAttr("data.sakura_simple_ai_workspace.by_name", "name", rand),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_name", "id", "sakura_simple_ai_workspace.foobar", "id"),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_name", "plan_id", "sakura_simple_ai_workspace.foobar", "plan_id"),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_name", "plan_applied_at", "sakura_simple_ai_workspace.foobar", "plan_applied_at"),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_name", "created_at", "sakura_simple_ai_workspace.foobar", "created_at"),
					resource.TestCheckResourceAttr("data.sakura_simple_ai_workspace.by_id", "name", rand),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_id", "id", "sakura_simple_ai_workspace.foobar", "id"),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_id", "plan_id", "sakura_simple_ai_workspace.foobar", "plan_id"),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_id", "plan_applied_at", "sakura_simple_ai_workspace.foobar", "plan_applied_at"),
					resource.TestCheckResourceAttrPair("data.sakura_simple_ai_workspace.by_id", "created_at", "sakura_simple_ai_workspace.foobar", "created_at"),
				),
			},
		},
	})
}

const testAccSakuraDataSourceSimpleAIWorkspace_byName = `
data "sakura_simple_ai_plan" "foobar" {
  name = "ライト"
}

resource "sakura_simple_ai_workspace" "foobar" {
  name    = "{{ .arg0 }}"
  plan_id = data.sakura_simple_ai_plan.foobar.id
}

data "sakura_simple_ai_workspace" "by_name" {
  name = sakura_simple_ai_workspace.foobar.name
}

data "sakura_simple_ai_workspace" "by_id" {
  id = sakura_simple_ai_workspace.foobar.id
}`
