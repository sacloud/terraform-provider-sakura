// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package function_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/sacloud/terraform-provider-sakura/internal/test"
)

func TestSRNParseFunction_basic(t *testing.T) {
	t.Parallel()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: test.AccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: test.BuildConfigWithArgs(testSRNParseFunctionConfig, "srnv1:sakura-is1:sakura.database-suite.mysql.database-service:123456-7890-abcd-efgh"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownOutputValue("test", knownvalue.ObjectExact(map[string]knownvalue.Check{
						"version":  knownvalue.Int32Exact(1),
						"location": knownvalue.StringExact("sakura-is1"),
						"resource": knownvalue.StringExact("sakura.database-suite.mysql.database-service"),
						"id":       knownvalue.StringExact("123456-7890-abcd-efgh"),
					})),
				},
			},
		},
	})
}

var testSRNParseFunctionConfig = `
output "test" {
  value = provider::sakura::srn_parse("{{ .arg0 }}")
}
`
