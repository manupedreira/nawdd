package policy

import "testing"

func TestAllowed(t *testing.T) {
	tests := []struct {
		name    string
		allow   []Rule
		callers []Caller
		want    bool
	}{
		{
			name:    "not allowed - empty allow list",
			allow:   []Rule{},
			callers: []Caller{{Kind: KindUser, ID: "alice@example.com"}},
			want:    false,
		},
		{
			name:    "allowed - caller is the only allowed",
			allow:   []Rule{{All: []Caller{{Kind: KindTag, ID: "tag:server"}}}},
			callers: []Caller{{Kind: KindTag, ID: "tag:server"}},
			want:    true,
		},
		{
			name: "allowed - second rule matches",
			allow: []Rule{
				{All: []Caller{
					{Kind: KindDevice, ID: "my-laptop"},
				}},
				{All: []Caller{
					{Kind: KindDevice, ID: "mobile-phone-1"},
				}},
			},
			callers: []Caller{{Kind: KindDevice, ID: "mobile-phone-1"}},
			want:    true,
		},
		{
			name: "allowed - extra callers do not matter",
			allow: []Rule{{All: []Caller{
				{Kind: KindUser, ID: "alice@example.com"},
				{Kind: KindDevice, ID: "my-laptop"},
			}}},
			callers: []Caller{
				{Kind: KindUser, ID: "alice@example.com"},
				{Kind: KindDevice, ID: "my-laptop"},
				{Kind: KindTag, ID: "tag:server"},
			},
			want: true,
		},
		{
			name: "not allowed - caller don't match all the conditions of a rule",
			allow: []Rule{
				{All: []Caller{
					{Kind: KindUser, ID: "alice@example.com"},
					{Kind: KindDevice, ID: "my-laptop"},
				}},
			},
			callers: []Caller{{Kind: KindUser, ID: "alice@example.com"}},
			want:    false,
		},
		{
			name:    "not allowed - same ID, different Kind",
			allow:   []Rule{{All: []Caller{{Kind: KindUser, ID: "alice@example.com"}}}},
			callers: []Caller{{Kind: KindTag, ID: "alice@example.com"}},
			want:    false,
		},
		{
			name:    "not allowed - same Kind, different ID",
			allow:   []Rule{{All: []Caller{{Kind: KindUser, ID: "alice@example.com"}}}},
			callers: []Caller{{Kind: KindUser, ID: "bob@example.com"}},
			want:    false,
		},
		{
			name:    "not allowed - no callers",
			allow:   []Rule{{All: []Caller{{Kind: KindUser, ID: "alice@example.com"}}}},
			callers: []Caller{},
			want:    false,
		},
		{
			name:    "not allowed - empty rule",
			allow:   []Rule{{All: []Caller{}}},
			callers: []Caller{{Kind: KindUser, ID: "alice@example.com"}},
			want:    false,
		},
		{
			name: "allowed - empty rule does not stop the next one",
			allow: []Rule{
				{All: []Caller{}},
				{All: []Caller{{Kind: KindUser, ID: "alice@example.com"}}},
			},
			callers: []Caller{{Kind: KindUser, ID: "alice@example.com"}},
			want:    true,
		},
		{
			name:    "not allowed - empty entry in a rule",
			allow:   []Rule{{All: []Caller{{}}}},
			callers: []Caller{{}},
			want:    false,
		},
		{
			name:    "not allowed - entry with no id",
			allow:   []Rule{{All: []Caller{{Kind: KindDevice}}}},
			callers: []Caller{{Kind: KindDevice}},
			want:    false,
		},
		{
			name:    "not allowed - entry with no kind",
			allow:   []Rule{{All: []Caller{{ID: "my-laptop"}}}},
			callers: []Caller{{ID: "my-laptop"}},
			want:    false,
		},
		{
			name:    "not allowed - incomplete caller blocks the request",
			allow:   []Rule{{All: []Caller{{Kind: KindUser, ID: "alice@example.com"}}}},
			callers: []Caller{{Kind: KindUser, ID: "alice@example.com"}, {Kind: KindDevice}},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed := Allowed(tt.allow, tt.callers)
			if allowed != tt.want {
				t.Errorf("Allowed() = %v, want %v", allowed, tt.want)
			}
		})
	}
}
