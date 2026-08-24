package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq013SourceContract(t *testing.T) {
    source, err := os.ReadFile("query.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if yyParse(l) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if yyParse(l) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
