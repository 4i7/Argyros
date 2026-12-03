package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/4i7/Argyros/internal/site"
)

func main() {
	root := flag.String("root", ".", "repository root")
	out := flag.String("out", "_site", "static output directory")
	ref := flag.String("ref", "", "source commit SHA")
	flag.Parse()
	if err := site.Build(*root,*out,*ref); err != nil {
		fmt.Fprintln(os.Stderr,err)
		os.Exit(1)
	}
}
