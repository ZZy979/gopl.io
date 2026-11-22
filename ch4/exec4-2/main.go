// Prints the SHA256 hash of standard input,
// supports a command-line flag to print the SHA384 or SHA512 hash instead.
// Command-line argument:
//
//	[-s {256|384|512}]
package main

import (
	"crypto/sha256"
	"crypto/sha512"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

var size = flag.Int("s", 256, "size of SHA hash to use")

func main() {
	flag.Parse()
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	switch *size {
	case 256:
		s := sha256.Sum256(input)
		fmt.Printf("%x", s)
	case 384:
		s := sha512.Sum384(input)
		fmt.Printf("%x", s)
	case 512:
		s := sha512.Sum512(input)
		fmt.Printf("%x", s)
	default:
		log.Fatal("size must be 256, 384 or 512")
	}
}
