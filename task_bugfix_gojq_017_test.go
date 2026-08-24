package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq017SourceContract(t *testing.T) {
    source, err := os.ReadFile("iter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(*iter) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(*iter) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
