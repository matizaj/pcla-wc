package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"flag"
)

func main() {
	var lines bool
	flag.BoolVar(&lines, "l", false, "count lines")
	flag.Parse()
	fmt.Println(count(os.Stdin, lines))
}

func count(reader io.Reader, lines bool) int {
	fmt.Printf("lines: %v\n", lines)
	scanner := bufio.NewScanner(reader)
	if !lines {
		scanner.Split(bufio.ScanWords)
	}
	wc:=0
	for scanner.Scan() {
		wc++
	}

	return wc
}