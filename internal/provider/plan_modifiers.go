// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

// int64RequiresReplaceLocal forces destroy/recreate when an Int64 attribute
// changes in the plan vs state. Implemented locally to avoid pulling in the
// `int64planmodifier` sub-package and to keep the dependency surface narrow.
type int64RequiresReplaceLocal struct{}

func (int64RequiresReplaceLocal) Description(context.Context) string {
	return "Changing this attribute requires the resource to be destroyed and re-created."
}

func (int64RequiresReplaceLocal) MarkdownDescription(ctx context.Context) string {
	return "Changing this attribute requires the resource to be destroyed and re-created."
}

func (int64RequiresReplaceLocal) PlanModifyInt64(_ context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	// On create (state null) or destroy (plan null), do nothing.
	if req.StateValue.IsNull() || req.PlanValue.IsNull() {
		return
	}
	if !req.PlanValue.Equal(req.StateValue) {
		resp.RequiresReplace = true
	}
}

// listRequiresReplaceLocal forces destroy/recreate when a List attribute
// changes. Same rationale as int64RequiresReplaceLocal — keeps deps minimal.
type listRequiresReplaceLocal struct{}

func (listRequiresReplaceLocal) Description(context.Context) string {
	return "Changing this attribute requires the resource to be destroyed and re-created."
}

func (listRequiresReplaceLocal) MarkdownDescription(ctx context.Context) string {
	return "Changing this attribute requires the resource to be destroyed and re-created."
}

func (listRequiresReplaceLocal) PlanModifyList(_ context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if req.StateValue.IsNull() || req.PlanValue.IsNull() {
		return
	}
	if !req.PlanValue.Equal(req.StateValue) {
		resp.RequiresReplace = true
	}
}
