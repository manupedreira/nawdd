package manifest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/manupedreira/nawdd/internal/policy"
)

// namePattern is a regular expression that matches valid service names.
// A valid name consists of lowercase letters, digits, and hyphens, and
// must start and end with a letter or digit. The maximum length is 63
// characters.
var namePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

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
	// http://127.0.0.1:<Port>, or a full URL that points to this same
	// machine and includes the port. If empty, Nawdd only checks that
	// Port accepts connections.
	HealthCheck string          `json:"healthCheck"`
	Allow       []policy.Caller `json:"allow"`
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
	if err := m.Validate(); err != nil {
		return Manifest{}, fmt.Errorf("load manifest %s: %w", path, err)
	}

	return m, nil
}

// Validate reports every problem with m at once, or returns nil if m is valid.
func (m Manifest) Validate() error {
	var errs []error

	if m.Name == "" {
		errs = append(errs, errors.New("name is required"))
	} else if !namePattern.MatchString(m.Name) {
		errs = append(errs, fmt.Errorf(
			"name must be 1 to 63 lowercase letters, digits or hyphens, and cannot start or end with a hyphen; got %q",
			m.Name))
	}

	switch m.Kind {
	case KindProcess, KindWindowsService, KindSystemd, KindDocker:
		// valid
	default:
		errs = append(errs, fmt.Errorf("kind must be one of %q, %q, %q, or %q, got %q",
			KindProcess,
			KindWindowsService,
			KindSystemd,
			KindDocker,
			m.Kind))
	}

	if m.Port <= 0 || m.Port > 65535 {
		errs = append(errs, fmt.Errorf("port must be between 1 and 65535, got %d", m.Port))
	}

	if err := m.validateHealthCheck(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// validateHealthCheck returns the first problem found in m.HealthCheck,
// or nil if it is valid.
func (m Manifest) validateHealthCheck() error {
	if m.HealthCheck == "" || strings.HasPrefix(m.HealthCheck, "/") {
		return nil
	}

	u, err := url.Parse(m.HealthCheck)
	if err != nil {
		return fmt.Errorf("healthCheck is not a valid URL: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("healthCheck must be a path starting with '/' or an http(s) URL, got %q", m.HealthCheck)
	}

	if !net.ParseIP(u.Hostname()).IsLoopback() && u.Hostname() != "localhost" {
		return fmt.Errorf("healthCheck must be a full URL with a localhost address, got %q", m.HealthCheck)
	}

	if u.Port() == "" {
		return fmt.Errorf("healthCheck must be a full URL with a port, got %q", m.HealthCheck)
	}

	return nil
}

// LoadDir reads every manifest in dir and its subdirectories. Two
// manifests cannot share the same service name. Invalid manifests do
// not stop the rest from loading: LoadDir returns the valid ones
// together with an error that describes every problem found.
func LoadDir(dir string) ([]Manifest, error) {
	var manifests []Manifest
	seen := map[string]string{}
	var errs []error

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || filepath.Ext(d.Name()) != ".json" {
			return nil
		}

		m, eErr := Load(path)
		if eErr != nil {
			errs = append(errs, eErr)
			return nil
		}

		if other, ok := seen[m.Name]; ok {
			errs = append(errs, fmt.Errorf("duplicate service name %q in %s and %s", m.Name, other, path))
			return nil
		}

		manifests = append(manifests, m)
		seen[m.Name] = path

		return nil
	})
	if err != nil {
		errs = append(errs, fmt.Errorf("load manifests: %w", err))
		return nil, errors.Join(errs...)
	}

	return manifests, errors.Join(errs...)
}
