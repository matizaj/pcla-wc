package main

import (
	"bytes"
	"testing"
)

func TestCountWords(t *testing.T) {
	b:=bytes.NewBufferString("word1 word2 word3 word4\n")
	expected :=4

	res := count(b, false, false)

	if res != expected {
		t.Errorf("Expected %d but got %d\n", expected, res)
	}
}

func TestCountlines(t *testing.T) {
	b:=bytes.NewBufferString("word1 word2 word3 word4\n")
	expected :=1

	res := count(b, true, false)

	if res != expected {
		t.Errorf("Expected %d but got %d\n", expected, res)
	}
}

func TestCountBytes(t *testing.T) {
	b:=bytes.NewBufferString("test")
	expected :=4

	res := count(b, false, true)

	if res != expected {
		t.Errorf("Expected %d but got %d\n", expected, res)
	}
}