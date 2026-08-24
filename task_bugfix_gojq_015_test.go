package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq015SourceContract(t *testing.T) {
    source, err := os.ReadFile("func.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if Compare(iter.step, 0)*Compare(iter.value, iter.end) >= 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if Compare(iter.step, 0)*Compare(iter.value, iter.end) > 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
