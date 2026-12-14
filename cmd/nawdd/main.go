package main

import (
	"fmt"

	"github.com/manupedreira/nawdd/internal/manifest"
)

func main() {
	m := manifest.Manifest{
		Name:        "my-service",
		Kind:        manifest.KindProcess,
		Port:        8080,
		HealthCheck: "/health",
	}
	fmt.Printf("%+v\n", m)
}
