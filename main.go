package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

type Entry struct {
	word  string
	count int
}

func main() {

	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {

	fs := flag.NewFlagSet("logtop", flag.ContinueOnError)
	fs.SetOutput(stderr)

	n := fs.Int("n", 10, "How many words to show in a file.")

	if err := fs.Parse(args); err != nil {

		if err == flag.ErrHelp {

			return 0
		}

		return 2
	}

	if *n < 0 {

		fmt.Fprintf(stderr, "Logtop: -n must be 0 or greater.\n")
		return 2
	}

	path := fs.Arg(0)

	if path == "" {

		fmt.Fprintln(stderr, "Usage: logtop [-n N] <file/file path>")
		return 2
	}

	info, err := os.Stat(path)

	if err != nil {

		fmt.Fprintf(stderr, "Logtop: %s\n", err)
		return 1
	}

	if info.IsDir() {

		fmt.Fprintf(stderr, "Logtop: %s is a directory.\n", path)
		return 1
	}

	entries, err := readFile(path)

	if err != nil {

		fmt.Fprintf(stderr, "Logtop: %s\n", err)
		return 1

	}

	if len(entries) == 0 {
		fmt.Fprintf(stderr, "Logtop: file is empty.\n")
		return 0
	}

	sort.Slice(entries, func(i, j int) bool {

		if entries[i].count == entries[j].count {

			return entries[i].word < entries[j].word
		}

		return entries[i].count > entries[j].count
	})

	fmt.Print(entries)

	if len(entries) > *n {

		entries = entries[:*n]
	}

	w := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\nCOUNT\tWORD")
	for _, wc := range entries {
		fmt.Fprintf(w, "%v\t%s\n", wc.count, wc.word)
	}
	w.Flush()
	fmt.Fprintln(stdout)

	return 0
}

func readFile(path string) ([]Entry, error) {

	file, err := os.Open(path)

	if err != nil {

		return nil, err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := map[string]int{}
	var entries []Entry

	for scanner.Scan() {

		text := scanner.Text()
		words := strings.Fields(text)

		for _, w := range words {

			count[w]++
		}

	}

	for w, c := range count {

		entries = append(entries, Entry{word: w, count: c})
	}

	if err := scanner.Err(); err != nil {

		return nil, err
	}

	return entries, nil
}
