// Copyright 2016-2025 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package validator

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type stringCustomFuncValidator struct {
	fun       func(value string) error
	desc      string
	omitValue bool
}

var _ validator.String = stringCustomFuncValidator{}

func (v stringCustomFuncValidator) Description(_ context.Context) string {
	if v.desc != "" {
		return v.desc
	}
	return "Validates a string attribute using a custom function"
}

func (v stringCustomFuncValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v stringCustomFuncValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsUnknown() || req.ConfigValue.IsNull() {
		return
	}

	value := req.ConfigValue.ValueString()
	if err := v.fun(value); err != nil {
		summary := "invalid value"
		if !v.omitValue {
			summary = fmt.Sprintf("invalid value: %s", value)
		}
		resp.Diagnostics.AddAttributeError(req.Path, summary, err.Error())
		return
	}
}

// WithoutValue omits the input from the diagnostic summary. The function's error must also avoid exposing it.
func (v stringCustomFuncValidator) WithoutValue() stringCustomFuncValidator {
	v.omitValue = true
	return v
}

func StringFuncValidator(fun func(value string) error) stringCustomFuncValidator {
	return stringCustomFuncValidator{fun: fun}
}

var UUIDValidator = stringCustomFuncValidator{
	fun:  uuid.Validate,
	desc: "must be a UUID",
}
