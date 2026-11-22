// Count letters, digits, and so on in their Unicode categories.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"unicode"
)

const (
	Control = "Control"
	Letter  = "Letter"
	Mark    = "Mark"
	Number  = "Number"
	Punct   = "Punct"
	Space   = "Space"
	Symbol  = "Symbol"
	Other   = "Other"
)

func main() {
	counts := make(map[string]int)
	in := bufio.NewReader(os.Stdin)
	for {
		r, _, err := in.ReadRune()
		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		counts[runeType(r)]++
	}
	fmt.Print("type\tcount\n")
	for t, n := range counts {
		fmt.Printf("%s\t%d\n", t, n)
	}
}

func runeType(r rune) string {
	switch {
	case unicode.IsControl(r):
		return Control
	case unicode.IsLetter(r):
		return Letter
	case unicode.IsMark(r):
		return Mark
	case unicode.IsNumber(r):
		return Number
	case unicode.IsPunct(r):
		return Punct
	case unicode.IsSpace(r):
		return Space
	case unicode.IsSymbol(r):
		return Symbol
	default:
		return Other
	}
}
