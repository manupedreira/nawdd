package policy

import "testing"

func TestAllowed(t *testing.T) {
	tests := []struct {
		name   string
		allow  []Caller
		caller Caller
		want   bool
	}{
		{
			name:   "not allowed - empty allow list",
			allow:  []Caller{},
			caller: Caller{Kind: KindUser, ID: "alice@domain.com"},
			want:   false,
		},
		{
			name:   "allowed - caller is the only allowed",
			allow:  []Caller{{Kind: KindTag, ID: "tag:server"}},
			caller: Caller{Kind: KindTag, ID: "tag:server"},
			want:   true,
		},
		{
			name: "allowed - caller is in the allow list",
			allow: []Caller{
				{Kind: KindDevice, ID: "my-laptop"},
				{Kind: KindDevice, ID: "mobile-phone-1"},
			},
			caller: Caller{Kind: KindDevice, ID: "mobile-phone-1"},
			want:   true,
		},
		{
			name:   "not allowed - same ID, different Kind",
			allow:  []Caller{{Kind: KindUser, ID: "alice@domain.com"}},
			caller: Caller{Kind: KindTag, ID: "alice@domain.com"},
			want:   false,
		},
		{
			name:   "not allowed - same Kind, different ID",
			allow:  []Caller{{Kind: KindTag, ID: "tag:server"}},
			caller: Caller{Kind: KindTag, ID: "tag:client"},
			want:   false,
		},
		{
			name:   "not allowed - empty caller",
			allow:  []Caller{{Kind: KindUser, ID: "alice@domain.com"}},
			caller: Caller{},
			want:   false,
		},
		{
			name:   "not allowed - empty caller and empty caller in allow list",
			allow:  []Caller{{}},
			caller: Caller{},
			want:   false,
		},
		{
			name:   "not allowed - caller with no id",
			allow:  []Caller{{Kind: KindDevice}},
			caller: Caller{Kind: KindDevice},
			want:   false,
		},
		{
			name:   "not allowed - caller with no kind",
			allow:  []Caller{{ID: "my-laptop"}},
			caller: Caller{ID: "my-laptop"},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed := Allowed(tt.allow, tt.caller)
			if allowed != tt.want {
				t.Errorf("Allowed() = %v, want %v", allowed, tt.want)
			}
		})
	}
}
