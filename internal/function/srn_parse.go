// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package function

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/sacloud/sacloud-sdk-go/srn"
)

var _ function.Function = srnParseFunction{}

func NewSRNParseFunction() function.Function {
	return &srnParseFunction{}
}

type srnParseFunction struct{}

func (f srnParseFunction) Metadata(ctx context.Context, req function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "srn_parse"
}

var srnParseAttrTypes = map[string]attr.Type{
	"version":  types.Int32Type,
	"location": types.StringType,
	"resource": types.StringType,
	"id":       types.StringType,
}

func (f srnParseFunction) Definition(ctx context.Context, req function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:             "srn_parse Function",
		MarkdownDescription: "Parses an SRN(Sakura Resource Name) string into SRN parts(version as integer, location, resource, id)",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:                "srn",
				MarkdownDescription: "SRN to parse",
			},
		},
		Return: function.ObjectReturn{
			AttributeTypes: srnParseAttrTypes,
		},
	}
}

func (f srnParseFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var arg string
	resp.Error = function.ConcatFuncErrors(req.Arguments.Get(ctx, &arg))
	if resp.Error != nil {
		return
	}
	s, err := srn.Parse(arg)
	if err != nil {
		resp.Error = function.ConcatFuncErrors(resp.Error, function.NewFuncError(err.Error()))
		return
	}

	values := map[string]attr.Value{
		"version":  types.Int32Value(s.Version),
		"location": types.StringValue(s.Location),
		"resource": types.StringValue(s.Resource),
		"id":       types.StringValue(s.ID),
	}
	result, d := types.ObjectValue(srnParseAttrTypes, values)
	if d.HasError() {
		resp.Error = function.ConcatFuncErrors(resp.Error, function.FuncErrorFromDiags(ctx, d))
		return
	}

	resp.Error = function.ConcatFuncErrors(resp.Result.Set(ctx, result))
}
