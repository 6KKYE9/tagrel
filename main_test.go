package main

import "testing"

func TestBump(t *testing.T) {
	cases := []struct {
		v, kind, want string
	}{
		{"v1.2.3", "patch", "v1.2.4"},
		{"1.2.3", "minor", "v1.3.0"},
		{"v1.2.3", "major", "v2.0.0"},
		{"0.0.0", "patch", "v0.0.1"},
		{"x.y.z", "patch", ""},
		{"v1.2.3", "weird", ""},
	}
	for _, c := range cases {
		if got := bump(c.v, c.kind); got != c.want {
			t.Fatalf("bump(%q,%q) = %q, 想要 %q", c.v, c.kind, got, c.want)
		}
	}
}
