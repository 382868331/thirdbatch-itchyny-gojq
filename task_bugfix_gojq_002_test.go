package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq002SourceContract(t *testing.T) {
    source, err := os.ReadFile("execute.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if v := env.pop(); v == nil || v == false {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if v := env.pop(); v != nil || v == false {") {
        t.Fatalf("mutated source contract is still present")
    }
}
