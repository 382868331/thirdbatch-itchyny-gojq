package cli

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq007SourceContract(t *testing.T) {
    source, err := os.ReadFile("error.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if line += err.line; line > 1 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if line += err.line; line >= 1 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
