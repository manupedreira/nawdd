package main

import (
	"fmt"
	"log"

	"github.com/manupedreira/nawdd/internal/manifest"
)

func main() {
	manifests, err := manifest.LoadDir("examples/manifests")
	if err != nil {
		log.Print(err)
	}

	for _, m := range manifests {
		fmt.Printf("%+v\n", m)
	}
}
