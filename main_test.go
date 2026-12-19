package main

import (
	"bytes"
	"sort"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return stdout.String(), code
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		want     string   // exact output, if non-empty
		contains []string // lines that must be present
		excludes []string // line prefixes that must be absent
	}{
		{name: "exact code", args: []string{"403"}, want: "Forbidden\n"},
		{name: "code with multiple messages", args: []string{"103"}, want: "Early Hints; Checkpoint (unofficial)\n"},
		{name: "prefix match by code", args: []string{"40"}, contains: []string{"404 Not Found"}, excludes: []string{"500 ", "410 "}},
		{name: "prefix match by class", args: []string{"4"}, contains: []string{"499 Token Required (ArcGIS); Client Closed Request (nginx)"}, excludes: []string{"200 "}},
		{name: "keyword search is case-insensitive", args: []string{"forbidden"}, want: "403 Forbidden\n"},
		{name: "keyword search matches several codes", args: []string{"bad"}, want: "400 Bad Request\n502 Bad Gateway\n"},
		{name: "keyword search looks at every message", args: []string{"nginx"}, contains: []string{"499 Token Required (ArcGIS); Client Closed Request (nginx)"}},
		{name: "keyword is a regexp", args: []string{"^not"}, want: "304 Not Modified\n404 Not Found\n406 Not Acceptable\n501 Not Implemented\n510 Not Extended\n"},
		{name: "invalid regexp falls back to literal", args: []string{"(arcgis"}, want: "498 Invalid Token (ArcGIS)\n499 Token Required (ArcGIS); Client Closed Request (nginx)\n"},
		{name: "list all", args: nil, contains: []string{"200 OK", "598 Network read timeout error (unofficial)"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, code := runCLI(t, tt.args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0", code)
			}
			if tt.want != "" || (tt.contains == nil && tt.excludes == nil) {
				if got != tt.want {
					t.Errorf("output = %q, want %q", got, tt.want)
				}
			}
			lines := strings.Split(got, "\n")
			for _, c := range tt.contains {
				if !containsLine(lines, c) {
					t.Errorf("output does not contain line %q:\n%s", c, got)
				}
			}
			for _, e := range tt.excludes {
				for _, l := range lines {
					if strings.HasPrefix(l, e) {
						t.Errorf("output contains unexpected line %q", l)
					}
				}
			}
		})
	}
}

func TestVersionAndUsage(t *testing.T) {
	if got, _ := runCLI(t, "--version"); got != "httpstatus dev\n" {
		t.Errorf("--version = %q", got)
	}
	if got, _ := runCLI(t, "-h"); !strings.HasPrefix(got, "Usage:") {
		t.Errorf("-h = %q", got)
	}
	if _, code := runCLI(t, "1", "2"); code != 2 {
		t.Errorf("exit code with two args = %d, want 2", code)
	}
}

func TestStatusesSortedAndUnique(t *testing.T) {
	if !sort.SliceIsSorted(statuses, func(i, j int) bool { return statuses[i].Code < statuses[j].Code }) {
		t.Fatal("statuses must be sorted by code")
	}
	for i := 1; i < len(statuses); i++ {
		if statuses[i-1].Code == statuses[i].Code {
			t.Errorf("duplicate code %d", statuses[i].Code)
		}
	}
	for _, s := range statuses {
		if len(s.Messages) == 0 {
			t.Errorf("code %d has no message", s.Code)
		}
	}
}

func containsLine(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}
	return false
}
