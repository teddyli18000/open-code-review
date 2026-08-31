// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package rules

import "testing"

func TestResolve_JavaScriptModuleExtensions(t *testing.T) {
	rule, err := LoadDefault()
	if err != nil {
		t.Fatalf("LoadDefault: %v", err)
	}

	const wantPattern = "**/*.{ts,js,tsx,jsx,mjs,cjs}"
	for _, path := range []string{
		"scripts/config.mjs",
		"server/bootstrap.cjs",
	} {
		t.Run(path, func(t *testing.T) {
			detail := rule.resolveDetail(path)
			if detail.Pattern != wantPattern {
				t.Fatalf("resolveDetail(%q).Pattern = %q, want %q", path, detail.Pattern, wantPattern)
			}
		})
	}
}
