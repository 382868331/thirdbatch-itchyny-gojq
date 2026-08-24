package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq003SourceContract(t *testing.T) {
    source, err := os.ReadFile("func.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if s != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if s == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
