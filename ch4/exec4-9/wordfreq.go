// Wordfreq reports the frequency of each word in an input text file.
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	counts := make(map[string]int)
	if len(os.Args) < 2 {
		countWords(os.Stdin, counts)
	} else {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		countWords(f, counts)
		f.Close()
	}
	for word, n := range counts {
		fmt.Printf("%s\t%d\n", word, n)
	}
}

func countWords(f *os.File, counts map[string]int) {
	input := bufio.NewScanner(f)
	input.Split(bufio.ScanWords)
	for input.Scan() {
		counts[input.Text()]++
	}
}
