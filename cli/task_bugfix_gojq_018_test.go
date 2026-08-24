package cli

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq018SourceContract(t *testing.T) {
    source, err := os.ReadFile("error.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "line++") {
        t.Fatalf("expected source contract is missing")
    }
}
