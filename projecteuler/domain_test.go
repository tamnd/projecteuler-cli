package projecteuler

import (
	"testing"
)

// domain_test.go tests the pure, network-free parts of the domain: Info fields
// and helper functions. The HTTP behaviour is covered in projecteuler_test.go
// (external test package, uses httptest).

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "projecteuler" {
		t.Errorf("Scheme = %q, want projecteuler", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "euler" {
		t.Errorf("Identity.Binary = %q, want euler", info.Identity.Binary)
	}
}

func TestParseID_valid(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"1", 1},
		{"42", 42},
		{"900", 900},
		{"  10  ", 10},
	}
	for _, tc := range cases {
		got, err := parseID(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("parseID(%q) = (%d, %v), want (%d, nil)", tc.in, got, err, tc.want)
		}
	}
}

func TestParseID_invalid(t *testing.T) {
	invalid := []string{"abc", "-1", "0", ""}
	for _, s := range invalid {
		_, err := parseID(s)
		if err == nil {
			t.Errorf("parseID(%q) should return an error", s)
		}
	}
}

func TestMatchAll(t *testing.T) {
	cases := []struct {
		title string
		words []string
		want  bool
	}{
		{"Largest Prime Factor", []string{"prime"}, true},
		{"Largest Prime Factor", []string{"prime", "factor"}, true},
		{"Largest Prime Factor", []string{"prime", "palindrome"}, false},
		{"Even Fibonacci Numbers", []string{"fibonacci"}, true},
		{"Even Fibonacci Numbers", []string{"fibonacci"}, true}, // case-insensitive title match
		{"", []string{"prime"}, false},
	}
	for _, tc := range cases {
		got := matchAll(tc.title, tc.words)
		if got != tc.want {
			t.Errorf("matchAll(%q, %v) = %v, want %v", tc.title, tc.words, got, tc.want)
		}
	}
}

func TestStripHTML(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"<p>Hello</p>", "Hello"},
		{"&amp; &lt;b&gt;", "& <b>"},
		{"  multiple   spaces  ", "multiple spaces"},
	}
	for _, tc := range cases {
		got := stripHTML(tc.in)
		if got != tc.want {
			t.Errorf("stripHTML(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseSolvedCount(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"1,544,567", 1544567},
		{"12,345 people have solved", 12345},
		{"100", 100},
		{"", 0},
		{"no numbers here", 0},
	}
	for _, tc := range cases {
		got := parseSolvedCount(tc.in)
		if got != tc.want {
			t.Errorf("parseSolvedCount(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestIsBlocked(t *testing.T) {
	blocked := [][]byte{
		[]byte("<title>Security Verification</title>"),
		[]byte("grecaptcha.execute('xxx')"),
		[]byte("stackprotect"),
	}
	for _, b := range blocked {
		if !isBlocked(b) {
			t.Errorf("isBlocked(%q) should be true", string(b))
		}
	}
	normal := []byte("<html><body><h2>Problem 1</h2></body></html>")
	if isBlocked(normal) {
		t.Error("isBlocked(normal page) should be false")
	}
}
