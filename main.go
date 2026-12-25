package main

import (
	"flag"
	"fmt"
	"os"

	pulumi2crd "github.com/unstoppablemango/pulumi2crd/pkg"
)

func main() {
	out := flag.String("o", ".", "directory to write CRDs to")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pulumi2crd [-o dir] schema...")
		flag.PrintDefaults()
	}
	flag.Parse()

	for _, path := range flag.Args() {
		if err := pulumi2crd.Generate(path, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
