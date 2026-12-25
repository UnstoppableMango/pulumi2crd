package main

import (
	"flag"
	"fmt"
	"os"

	pulumi2crd "github.com/unstoppablemango/pulumi2crd/pkg"
)

func main() {
	out := flag.String("o", ".", "directory to write CRDs to")
	var c pulumi2crd.Converter
	flag.StringVar(&c.GroupName, "group", "", "API group, prefixed to the domain (required)")
	flag.StringVar(&c.Domain, "domain", "", "API domain, such as example.com (required)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pulumi2crd -group group -domain domain [-o dir] schema...")
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := c.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, path := range flag.Args() {
		if err := c.Generate(path, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
