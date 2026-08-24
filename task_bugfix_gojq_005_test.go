package gojq

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGojq005SourceContract(t *testing.T) {
    source, err := os.ReadFile("lexer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if l.tokenType != eof && l.tokenType < utf8.RuneSelf {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if l.tokenType == eof && l.tokenType < utf8.RuneSelf {") {
        t.Fatalf("mutated source contract is still present")
    }
}
