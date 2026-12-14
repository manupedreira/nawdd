package manifest

// Kind represents the way to talk with the service.
type Kind string

const (
	// Nawdd runs the service as a child process.
	KindProcess Kind = "process"
	// KindWindowsService runs the service as a Windows service.
	KindWindowsService Kind = "windows-service"
	// KindSystemd runs the service as a systemd service.
	KindSystemd Kind = "systemd"
	// KindDocker runs the service as a Docker container.
	KindDocker Kind = "docker"
)

// Manifest represents a manifest file for a service.
type Manifest struct {
	Name string
	Kind Kind
	Port int
	// HealthCheck tells Nawdd how to check that the service is alive.
	// It is either a path ("/health"), resolved against
	// http://127.0.0.1:<Port>, or a full URL, for services that use
	// HTTPS or a different port. If empty, Nawdd only checks that Port
	// accepts connections.
	HealthCheck string
}
