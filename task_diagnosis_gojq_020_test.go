package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGojq020SourceContract(t *testing.T) {
    source, err := os.ReadFile("iter.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return &unitIter{value: values[0]}") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return &unitIter{value: values[1]}") {
        t.Fatalf("mutated source contract is still present")
    }
}
