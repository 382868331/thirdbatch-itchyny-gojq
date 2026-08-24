package cli

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq001SourceContract(t *testing.T) {
    source, err := os.ReadFile("inputs.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i.iter != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i.iter == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
