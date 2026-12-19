package config_test

import (
	"testing"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/config"
)

func TestEnvReaders(t *testing.T) {
	env := config.FromMap(map[string]string{
		"S":     "value",
		"B":     "true",
		"I":     "42",
		"D":     "5s",
		"BASE":  "https://api.example.com/",
		"EMPTY": "",
	})

	if got := env.String("S", "fallback"); got != "value" {
		t.Fatalf("String = %q", got)
	}
	if got := env.String("MISSING", "fallback"); got != "fallback" {
		t.Fatalf("String missing = %q", got)
	}
	if got := env.String("EMPTY", "fallback"); got != "fallback" {
		t.Fatalf("String empty = %q", got)
	}
	if got := env.Bool("B", false); !got {
		t.Fatalf("Bool = %v", got)
	}
	if got := env.Bool("MISSING", true); !got {
		t.Fatalf("Bool fallback = %v", got)
	}
	if got := env.Int("I", 0); got != 42 {
		t.Fatalf("Int = %d", got)
	}
	if got := env.Duration("D", 0); got != 5*time.Second {
		t.Fatalf("Duration = %v", got)
	}
	if got := env.BaseURL("BASE", ""); got != "https://api.example.com" {
		t.Fatalf("BaseURL = %q", got)
	}
}

func TestRequired(t *testing.T) {
	env := config.FromMap(map[string]string{})
	if _, err := env.Required("X"); err == nil {
		t.Fatal("Required 缺变量应报错")
	}
	env2 := config.FromMap(map[string]string{"X": "v"})
	got, err := env2.Required("X")
	if err != nil || got != "v" {
		t.Fatalf("Required = %q, %v", got, err)
	}
}

func TestJoin(t *testing.T) {
	cases := []struct{ base, path, want string }{
		{"https://a.com/", "/qtcloud-auth", "https://a.com/qtcloud-auth"},
		{"https://a.com", "qtcloud-learn", "https://a.com/qtcloud-learn"},
		{"", "/x", "/x"},
		{"https://a.com", "", "https://a.com"},
	}
	for _, tc := range cases {
		if got := config.Join(tc.base, tc.path); got != tc.want {
			t.Fatalf("Join(%q,%q) = %q, want %q", tc.base, tc.path, got, tc.want)
		}
	}
}
