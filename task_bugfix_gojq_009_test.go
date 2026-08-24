package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq009SourceContract(t *testing.T) {
    source, err := os.ReadFile("compare.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if cmp := Compare(lk, rk); cmp != 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if cmp := Compare(lk, rk); cmp == 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
