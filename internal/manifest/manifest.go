package manifest

import (
	"encoding/json"
	"fmt"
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

// Manifest describes a service that Nawdd expects to find on the server.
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

// Load reads the manifest in the JSON file at path. Unknown fields are
// rejected, so a misspelled key is reported instead of being silently
// ignored.
func Load(path string) (Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("load manifest: %w", err)
	}

	defer f.Close()

	var m Manifest
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("load manifest %s: %w", path, err)
	}

	return m, nil
}
