package manifest

import (
	"encoding/json"
	"os"
)

// Kind says who manages a service, and therefore how Nawdd talks to it.
type Kind string

const (
	// KindProcess is a service that Nawdd starts as a child process.
	KindProcess Kind = "process"
	// KindWindowsService is a service managed by the Windows Service
	// Control Manager.
	KindWindowsService Kind = "windows-service"
	// KindSystemd is a service managed by systemd, on Linux.
	KindSystemd Kind = "systemd"
	// KindDocker is a service that runs in a Docker container.
	KindDocker Kind = "docker"
)

// Manifest represents a manifest file for a service.
type Manifest struct {
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	Port int    `json:"port"`
	// HealthCheck tells Nawdd how to check that the service is alive.
	// It is either a path ("/health"), resolved against
	// http://127.0.0.1:<Port>, or a full URL, for services that use
	// HTTPS or a different port. If empty, Nawdd only checks that Port
	// accepts connections.
	HealthCheck string `json:"healthCheck"`
}

func Load(path string) (Manifest, error) {
	f, err := os.Open(path)

	var m Manifest
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&m)

	defer f.Close()

	if err != nil {
		return Manifest{}, err
	}

	return m, nil
}
