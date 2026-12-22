// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package database_suite

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type mysqlMaintenanceModel struct {
	DayOfWeek types.String `tfsdk:"day_of_week"`
	StartTime types.String `tfsdk:"start_time"`
}

type mysqlEnabledModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

func (mysqlEnabledModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
	}
}

func mysqlEnabledObject(enabled bool) types.Object {
	return types.ObjectValueMust(
		mysqlEnabledModel{}.AttributeTypes(),
		map[string]attr.Value{
			"enabled": types.BoolValue(enabled),
		},
	)
}

func mysqlEnabledValue(value types.Object) (bool, error) {
	if value.IsUnknown() {
		return false, fmt.Errorf("value is unknown")
	}
	if value.IsNull() {
		return false, nil
	}

	enabled, ok := value.Attributes()["enabled"].(types.Bool)
	if !ok {
		return false, fmt.Errorf("enabled has an unexpected type")
	}
	if enabled.IsUnknown() {
		return false, fmt.Errorf("enabled is unknown")
	}
	return enabled.ValueBool(), nil
}
