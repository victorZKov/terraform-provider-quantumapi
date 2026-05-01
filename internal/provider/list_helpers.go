// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// stringListToSlice converts a types.List of strings into []string.
// Returns nil (not empty slice) when the list is null/unknown so that downstream
// JSON marshaling emits no field rather than an empty array.
func stringListToSlice(ctx context.Context, l types.List) ([]string, diag.Diagnostics) {
	if l.IsNull() || l.IsUnknown() {
		return nil, nil
	}
	out := make([]string, 0, len(l.Elements()))
	d := l.ElementsAs(ctx, &out, false)
	return out, d
}

// sliceToStringList converts []string back into a types.List for state writes.
func sliceToStringList(ctx context.Context, in []string) (types.List, diag.Diagnostics) {
	if in == nil {
		return types.ListNull(types.StringType), nil
	}
	return types.ListValueFrom(ctx, types.StringType, in)
}
