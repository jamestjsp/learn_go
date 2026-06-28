package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	linesOnly := flag.Bool("l", false, "print line count")
	// wordsOnly := flag.Bool("w", false, "print word count")
	// bytsOnly := flag.Bool("c", false, "print byte count")

	flag.Parse()

	var tlc, twc, tcc int
	files := flag.Args()
	for _, fname := range files {

		lc, wc, cc, err := countFile(fname)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		twc += wc
		tcc += cc
		tlc += lc
		if *linesOnly {
			fmt.Printf(" %7d %s\n", lc, fname)
		} else {
			fmt.Printf(" %7d %7d %7d %s\n", lc, wc, cc, fname)
		}
	}

	if len(files) > 1 {
		if *linesOnly {
			fmt.Printf(" %7d %s\n", tlc, "total")
		} else {
			fmt.Printf(" %7d %7d %7d %s\n", tlc, twc, tcc, "total")
		}
	}
}

func countFile(fname string) (lc, wc, cc int, err error) {

	file, err := os.Open(fname)

	if err != nil {
		return 0, 0, 0, err
	}

	defer func() {
		if closeErr := file.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()

	scan := bufio.NewScanner(file)

	for scan.Scan() {
		s := scan.Text()
		wc += len(strings.Fields(s))
		cc += len(s) + 1
		lc++
	}
	if err := scan.Err(); err != nil {
		return 0, 0, 0, err
	}
	return lc, wc, cc, nil
}
