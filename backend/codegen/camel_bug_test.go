package codegen

import "testing"

func TestTypeScriptGeneratorToCamelCase_UnderscoreNames(t *testing.T) {
	g := NewTypeScript()
	got := g.toCamelCase("user_id")
	if got != "userId" {
		t.Fatalf("toCamelCase(user_id)=%q, want userId", got)
	}
}
