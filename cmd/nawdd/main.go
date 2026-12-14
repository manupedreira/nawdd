package main

import (
	"fmt"

	"github.com/manupedreira/nawdd/internal/manifest"
)

func main() {
	m, err := manifest.Load("examples/manifests/my-service.json")

	if err != nil {
		fmt.Printf("Error loading manifest: %v\n", err)
		return
	}

	fmt.Printf("%+v\n", m)
}
