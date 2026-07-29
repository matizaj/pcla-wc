package main

import (
	"bytes"
	"testing"
)

func TestCountWords(t *testing.T) {
	b:=bytes.NewBufferString("word1 word2 word3 word4\n")
	expected :=4

	res := count(b)

	if res != expected {
		t.Errorf("Expected %d but got %d\n", expected, res)
	}
}