package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq019SourceContract(t *testing.T) {
    source, err := os.ReadFile("scope_stack.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return s.index < 0") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return s.index <= 0") {
        t.Fatalf("mutated source contract is still present")
    }
}
