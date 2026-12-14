// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package simple_ai_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	simpleai "github.com/sacloud/sacloud-sdk-go/api/simple-ai"
	v1 "github.com/sacloud/sacloud-sdk-go/api/simple-ai/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestAccSakuraSimpleAIWorkspace_basic(t *testing.T) {
	resourceName := "sakura_simple_ai_workspace.foobar"
	rand := test.RandomName()
	var workspace v1.Workspace

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraSimpleAIWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraSimpleAIWorkspace_basic, rand),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraSimpleAIWorkspaceExists(resourceName, &workspace),
					resource.TestCheckResourceAttr(resourceName, "name", rand),
					resource.TestCheckResourceAttrPair(resourceName, "plan_id", "data.sakura_simple_ai_plan.foobar", "id"),
					resource.TestCheckResourceAttrSet(resourceName, "plan_applied_at"),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
				),
			},
			{
				Config: test.BuildConfigWithArgs(testAccSakuraSimpleAIWorkspace_basic, rand+"-updated"),
				Check: resource.ComposeTestCheckFunc(
					testCheckSakuraSimpleAIWorkspaceExists(resourceName, &workspace),
					resource.TestCheckResourceAttr(resourceName, "name", rand+"-updated"),
					resource.TestCheckResourceAttrPair(resourceName, "plan_id", "data.sakura_simple_ai_plan.foobar", "id"),
					resource.TestCheckResourceAttrSet(resourceName, "plan_applied_at"),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
				),
			},
		},
	})
}

func TestAccImportSakuraSimpleAIWorkspace_basic(t *testing.T) {
	resourceName := "sakura_simple_ai_workspace.foobar"
	rand := test.RandomName()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { test.AccPreCheck(t) },
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		CheckDestroy:             testCheckSakuraSimpleAIWorkspaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testAccSakuraSimpleAIWorkspace_basic, rand),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testCheckSakuraSimpleAIWorkspaceDestroy(s *terraform.State) error {
	workspaceOp := simpleai.NewWorkspaceOp(test.AccClientGetter().SimpleAiClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sakura_simple_ai_workspace" || rs.Primary.ID == "" {
			continue
		}

		id, err := uuid.Parse(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("invalid Simple AI workspace ID[%s]: %w", rs.Primary.ID, err)
		}
		_, err = workspaceOp.Read(context.Background(), id)
		if err == nil {
			return fmt.Errorf("still exists Simple AI workspace: %s", id)
		}
		if !saclient.IsNotFoundError(err) {
			return fmt.Errorf("failed to check Simple AI workspace[%s] destruction: %w", id, err)
		}
	}
	return nil
}

func testCheckSakuraSimpleAIWorkspaceExists(n string, workspace *v1.Workspace) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}
		if rs.Primary.ID == "" {
			return errors.New("no Simple AI workspace ID is set")
		}

		id, err := uuid.Parse(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("invalid Simple AI workspace ID[%s]: %w", rs.Primary.ID, err)
		}
		workspaceOp := simpleai.NewWorkspaceOp(test.AccClientGetter().SimpleAiClient)
		foundWorkspace, err := workspaceOp.Read(context.Background(), id)
		if err != nil {
			return fmt.Errorf("failed to read Simple AI workspace[%s]: %w", id, err)
		}
		if foundWorkspace.ID != id {
			return fmt.Errorf("not found Simple AI workspace: %s", id)
		}

		*workspace = *foundWorkspace
		return nil
	}
}

const testAccSakuraSimpleAIWorkspace_basic = `
data "sakura_simple_ai_plan" "foobar" {
  name = "ライト"
}

resource "sakura_simple_ai_workspace" "foobar" {
  name    = "{{ .arg0 }}"
  plan_id = data.sakura_simple_ai_plan.foobar.id
}`
