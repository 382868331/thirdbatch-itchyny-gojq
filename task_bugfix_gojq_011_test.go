package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq011SourceContract(t *testing.T) {
    source, err := os.ReadFile("func.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := range len(vs) - len(xs) + 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := range len(vs) - len(xs) - 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
