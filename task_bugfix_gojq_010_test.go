package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq010SourceContract(t *testing.T) {
    source, err := os.ReadFile("compiler.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(values) > len(c.variables) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(values) >= len(c.variables) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
