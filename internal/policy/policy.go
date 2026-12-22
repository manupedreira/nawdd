// Package policy decides who may reach a given service.
package policy

type Kind string

const (
	KindUser   Kind = "user"
	KindDevice Kind = "device"
	KindTag    Kind = "tag"
)

// Caller identifies who is making a request.
type Caller struct {
	Kind Kind
	ID   string
}

// Allowed reports whether the caller is in the allow list.
func Allowed(allow []Caller, c Caller) bool {
	if c.ID == "" || c.Kind == "" {
		return false
	}

	for _, entry := range allow {
		if entry == c {
			return true
		}
	}

	return false
}
