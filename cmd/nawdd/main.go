package main

import (
	"fmt"
	"log"

	"github.com/manupedreira/nawdd/internal/manifest"
)

func main() {
	m, err := manifest.Load("examples/manifests/my-service.json")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", m)
}
