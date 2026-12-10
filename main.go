package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	leftPath := fs.String("left", "", "left env file")
	rightPath := fs.String("right", "", "right env file")
	format := fs.String("format", "text", "output format: text or json")
	showSame := fs.Bool("show-same", false, "include unchanged keys")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *leftPath == "" || *rightPath == "" {
		fmt.Fprintln(stderr, "envdiff: --left and --right are required")
		fs.Usage()
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "envdiff: unsupported format %q\n", *format)
		return 2
	}
	left, err := readEnv(*leftPath)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	right, err := readEnv(*rightPath)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	diff := DiffEnvs(left, right)
	if *format == "json" {
		payload, err := FormatJSON(*leftPath, *rightPath, diff)
		if err != nil {
			fmt.Fprintf(stderr, "envdiff: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(payload))
	} else if err := FormatText(stdout, diff, *showSame); err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	if len(diff.Added)+len(diff.Removed)+len(diff.Changed) > 0 {
		return 1
	}
	return 0
}

func readEnv(path string) (EnvMap, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return ParseEnv(file)
}
