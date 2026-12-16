package manifest

import (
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
