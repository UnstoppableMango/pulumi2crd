package main

import (
	"flag"
	"fmt"
	"os"

	pulumi2crd "github.com/unstoppablemango/pulumi2crd/pkg"
)

func main() {
	// A set of its own, because Pulumi's glog registers flags on the default one.
	flags := flag.NewFlagSet("pulumi2crd", flag.ExitOnError)
	out := flags.String("o", ".", "directory to write CRDs to")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pulumi2crd [-o dir] schema...")
		flags.PrintDefaults()
	}
	_ = flags.Parse(os.Args[1:])
	if flags.NArg() == 0 {
		flags.Usage()
		os.Exit(2)
	}

	for _, path := range flags.Args() {
		if err := pulumi2crd.Generate(path, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
