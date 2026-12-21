package manifest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestManifestValidate(t *testing.T) {
	tests := []struct {
		name     string
		manifest Manifest
		wantErr  bool
	}{
		{
			name: "valid manifest",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: false,
		},
		{
			name: "invalid name - empty name",
			manifest: Manifest{
				Name:        "",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid name - uppercase letters",
			manifest: Manifest{
				Name:        "InvalidName",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid name - special characters",
			manifest: Manifest{
				Name:        "invalid_name!",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid name - starts with hyphen",
			manifest: Manifest{
				Name:        "-invalidname",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid name - ends with hyphen",
			manifest: Manifest{
				Name:        "invalidname-",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "valid name - minimum length",
			manifest: Manifest{
				Name:        "a",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: false,
		},
		{
			name: "valid name - maximum length",
			manifest: Manifest{
				Name:        strings.Repeat("a", 63),
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: false,
		},
		{
			name: "invalid name - exceeds maximum length",
			manifest: Manifest{
				Name:        strings.Repeat("a", 64),
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid kind - not recognized",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        "invalid-kind",
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid kind - empty kind",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        "",
				Port:        8080,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid port - below minimum",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        KindProcess,
				Port:        0,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "invalid port - above maximum",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        KindProcess,
				Port:        65536,
				HealthCheck: "/health",
			},
			wantErr: true,
		},
		{
			name: "valid port - minimum value",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        KindProcess,
				Port:        1,
				HealthCheck: "/health",
			},
			wantErr: false,
		},
		{
			name: "valid port - maximum value",
			manifest: Manifest{
				Name:        "my-service",
				Kind:        KindProcess,
				Port:        65535,
				HealthCheck: "/health",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.manifest.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Manifest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}

}

func TestManifestValidateHealthCheck(t *testing.T) {
	tests := []struct {
		name        string
		healthCheck string
		wantErr     bool
	}{
		{
			name:        "valid health check - empty",
			healthCheck: "",
			wantErr:     false,
		},
		{
			name:        "valid health check - just slash",
			healthCheck: "/",
			wantErr:     false,
		},
		{
			name:        "valid health check - starting with slash",
			healthCheck: "/health",
			wantErr:     false,
		},
		{
			name:        "valid health check - full http URL with localhost",
			healthCheck: "http://localhost:8080/health",
			wantErr:     false,
		}, {
			name:        "valid health check - full https URL with local machine",
			healthCheck: "https://127.0.0.1:8443/health",
			wantErr:     false,
		},
		{
			name:        "valid health check - full https URL with IPv6 localhost",
			healthCheck: "https://[::1]:10001/health",
			wantErr:     false,
		},
		{
			name:        "invalid health check - missing slash",
			healthCheck: "health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - URL without http/https scheme",
			healthCheck: "localhost:8080/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - full URL without port",
			healthCheck: "https://localhost/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - URL with port but without machine",
			healthCheck: "https://:8443/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - full URL with wrong protocol",
			healthCheck: "ftp://localhost:21/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - full URL with non-localhost domain",
			healthCheck: "https://example.com:10001/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - full URL with non-localhost IP",
			healthCheck: "http://192.168.1.1:8080/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - full URL with local IP address but subdomain",
			healthCheck: "https://127.0.0.1.example.com:8443/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - loopback address as username of another machine",
			healthCheck: "https://127.0.0.1@example.com:8443/health",
			wantErr:     true,
		},
		{
			name:        "invalid health check - full URL with non-localhost IPv6",
			healthCheck: "https://[2001:db8::1]:8080/health",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Manifest{
				Name:        "my-service",
				Kind:        KindProcess,
				Port:        8080,
				HealthCheck: tt.healthCheck,
			}
			err := m.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Manifest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// writeFiles creates the given files inside dir. Keys are paths
// relative to dir and values are the file contents.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		path := filepath.Join(dir, name)

		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadDir(t *testing.T) {
	tests := []struct {
		name      string
		files     map[string]string // ruta relativa -> contenido
		wantNames []string
		wantErr   bool
	}{
		{
			name: "valid dir - manifest in a subdirectory",
			files: map[string]string{
				"media/alpha.json": `{"name": "alpha", "kind": "process", "port": 8080}`,
			},
			wantNames: []string{"alpha"},
		},
		{
			name: "valid dir - multiple manifests in subdirectories",
			files: map[string]string{
				"media/alpha.json": `{"name": "alpha", "kind": "process", "port": 8080}`,
				"beta.json":        `{"name": "beta", "kind": "process", "port": 8081}`,
			},
			wantNames: []string{"beta", "alpha"},
		},
		{
			name: "valid dir - non-manifest files in subdirectory",
			files: map[string]string{
				"media/alpha.json":       `{"name": "alpha", "kind": "process", "port": 8080}`,
				"media/beta.json":        `{"name": "beta", "kind": "process", "port": 8081}`,
				"media/subdir/README.md": `# Media Directory`,
			},
			wantNames: []string{"alpha", "beta"},
		},
		{
			name: "valid dir - empty",
		},
		{
			name: "invalid dir - repeat names in different subdirectories",
			files: map[string]string{
				"media/alpha.json":        `{"name": "alpha", "kind": "process", "port": 8080}`,
				"media/beta.json":         `{"name": "beta", "kind": "process", "port": 8081}`,
				"media/subdir/alpha.json": `{"name": "alpha", "kind": "process", "port": 8082}`,
			},
			wantNames: []string{"alpha", "beta"},
			wantErr:   true,
		},
		{
			name: "invalid dir - invalid manifest in subdirectory",
			files: map[string]string{
				"media/alpha.json": `{"name": "alpha", "kind": "invalid-kind", "port": 8080}`,
				"media/beta.json":  `{"name": "beta", "kind": "process", "port": 8081}`,
			},
			wantNames: []string{"beta"},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, tt.files)

			manifests, err := LoadDir(dir)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadDir() error = %v, wantErr %v", err, tt.wantErr)
			}

			var names []string
			for _, m := range manifests {
				names = append(names, m.Name)
			}
			if !slices.Equal(names, tt.wantNames) {
				t.Errorf("LoadDir() = %v, want %v", names, tt.wantNames)
			}
		})
	}
}

func TestLoadDirMissing(t *testing.T) {
	_, err := LoadDir(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Error("LoadDir() error = nil, wantErr true")
	}
}
