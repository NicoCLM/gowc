package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

type Options struct {
	lines    int
	words    int
	chars    int
	numBytes int
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

// -m : number of chars
// -c : number of bytes
// -l : number of lines
// -w : number of words

func count(r io.Reader) Options {
	options := Options{}
	isWord := false
	reader := bufio.NewReader(r)

	for {
		l, size, err := reader.ReadRune()
		if err != nil {
			break
		}

		options.numBytes += size
		options.chars++

		switch l {
		case '\n':
			options.lines++
			isWord = false
		case ' ', '\t', '\v', '\f', '\r':
			isWord = false
		default:
			if !isWord {
				options.words++
				isWord = true
			}
		}
	}

	return options

}

func main() {
	lines := flag.Bool("l", false, "number of lines")
	words := flag.Bool("w", false, "number of words")
	chars := flag.Bool("m", false, "number of characters")
	num_bytes := flag.Bool("c", false, "number of bytes")
	flag.Parse()

	var reader io.Reader
	var filename string

	if flag.NArg() == 0 {
		reader = os.Stdin
	} else {
		filename = flag.Arg(0)
		f, err := os.Open(filename)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		reader = f
	}

	options := count(reader)
	switch {
	case *lines:
		fmt.Println(options.lines, filename)
	case *words:
		fmt.Println(options.words, filename)
	case *chars:
		fmt.Println(options.chars, filename)
	case *num_bytes:
		fmt.Println(options.numBytes, filename)
	default:
		fmt.Println(options.lines, options.words, options.numBytes, filename)
	}
}
