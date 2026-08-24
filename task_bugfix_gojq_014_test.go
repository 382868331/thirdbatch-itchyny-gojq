package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq014SourceContract(t *testing.T) {
    source, err := os.ReadFile("type.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "panic(fmt.Sprintf(\"invalid type: %[1]T (%[1]v)\", v))") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "panic(fmt.Sprintf(\"invalid type: %[0]T (%[1]v)\", v))") {
        t.Fatalf("mutated source contract is still present")
    }
}
