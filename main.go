package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"flag"
)

func main() {
	var lines, bytes bool
	flag.BoolVar(&lines, "l", false, "count lines")
	flag.BoolVar(&bytes, "b", false, "count bytes")
	flag.Parse()
	fmt.Println(count(os.Stdin, lines, bytes))
}

func count(reader io.Reader, lines, bytes bool) int {
	scanner := bufio.NewScanner(reader)
	if !lines {
		scanner.Split(bufio.ScanWords)
	}

	if bytes {
		fmt.Println("count bytes")
		scanner.Split(bufio.ScanBytes)
	}
	wc:=0
	for scanner.Scan() {
		wc++
	}

	return wc
}