// Preparation tests exercise the ready-to-package file contract and conservative
// personalization without depending on external network services.
package licenses

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// preparationDate fixes the local year independently of the test execution date.
var preparationDate = time.Date(2026, time.December, 31, 23, 0, 0, 0, time.FixedZone("local", -7*60*60))

// TestPrepareCopy preserves custom bytes, including placeholders and line endings.
func TestPrepareCopy(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "MIT")
	want := []byte("Custom <year> <owner>\r\n\x00exact bytes\r\n")
	if err := os.WriteFile(source, want, 0600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{filepath.Join(dir, "copy.txt"), source} {
		var warnings bytes.Buffer
		if err := prepare(target, source, "Company", "invalid", nil, "", preparationDate, &warnings); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(target)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("copy changed bytes: %q, %v", got, err)
		}
		if warnings.Len() != 0 {
			t.Errorf("custom file produced warnings: %s", &warnings)
		}
	}
}

// TestPrepareBundled checks defaults, public entry points, and untouched examples.
func TestPrepareBundled(t *testing.T) {
	for _, id := range []string{"", "  ", "Proprietary", "MIT", "BSD-3-Clause", "Apache-2.0", "GPL-2.0", "GPL-3.0", "AGPL-3.0", "MPL-2.0"} {
		t.Run(id, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "LICENSE")
			var warnings bytes.Buffer
			if err := prepare(filename, id, "Example Company", "Team <team@example.com>", nil, "", preparationDate, &warnings); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			if warnings.Len() != 0 {
				t.Errorf("unexpected warnings: %s", &warnings)
			}
			if id == "MIT" || id == "BSD-3-Clause" {
				if !strings.Contains(string(got), "2026 Example Company") {
					t.Errorf("notice was not filled: %s", got)
				}
			} else {
				name := bundledName(strings.TrimSpace(id))
				if name == "" {
					name = "Proprietary"
				}
				want, _ := templates.ReadFile(name + ".txt")
				if string(got) != string(want) {
					t.Error("license without product fields was changed")
				}
			}
		})
	}
	filename := filepath.Join(t.TempDir(), "LICENSE")
	before := time.Now().Format("2006")
	if err := Prepare(filename, "MIT", "Example Company", ""); err != nil {
		t.Fatal(err)
	}
	after := time.Now().Format("2006")
	got, err := os.ReadFile(filename)
	if err != nil || (!strings.Contains(string(got), before+" Example Company") && !strings.Contains(string(got), after+" Example Company")) {
		t.Fatalf("public entry point: %q, %v", got, err)
	}
}

// TestPrepareEmptyFile distinguishes an explicitly empty custom file from a
// missing source, including the case where input and output are the same file.
func TestPrepareEmptyFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(source, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{source, filepath.Join(dir, "copy.txt")} {
		var warnings bytes.Buffer
		if err := prepare(target, source, "", "", nil, "", preparationDate, &warnings); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(target)
		if err != nil || len(got) != 0 || warnings.Len() != 0 {
			t.Fatalf("empty custom file: %q, warnings %q, error %v", got, warnings.String(), err)
		}
	}
}

// TestPersonalize covers alternate spellings and values that must remain literal.
func TestPersonalize(t *testing.T) {
	cases := []struct {
		name, text, company, maintainer, want string
		warn                                  bool
	}{
		{"angle", "Copyright <year> <copyright holders> <email>\n", "Company", "Team <team@example.com>", "Copyright 2026 Company team@example.com\n", false},
		{"wrapped angle", "Copyright <year> <copyright\nholders>\n", "Company", "", "Copyright 2026 Company\n", false},
		{"wrapped square", "Copyright [yyyy] [name of copyright\nowner]\n", "Company", "", "Copyright 2026 Company\n", false},
		{"square", "Copyright [yyyy] [name of copyright owner] [email]\n", "Company", "team@example.com", "Copyright 2026 Company team@example.com\n", false},
		{"bare", "Copyright (C) YEAR by AUTHOR EMAIL\n", "Company", "team@example.com", "Copyright (C) 2026 by Company team@example.com\n", false},
		{"owner", "Copyright <year> <owner>.\n", "Company", "", "Copyright 2026 Company.\n", false},
		{"missing", "Copyright <year> <owner> <email>\n", "", "", "Copyright 2026\n", true},
		{"invalid email", "Copyright <year> <owner> <email>\n", "Company", "not an address", "Copyright 2026 Company\n", true},
		{"unused", "Terms of use.\n", "", "bad address", "Terms of use.\n", false},
		{"literal", "Copyright 2007 Free Software Foundation\n\nTHE AUTHOR DISCLAIMS WARRANTIES.\n", "Company", "", "Copyright 2007 Free Software Foundation\n\nTHE AUTHOR DISCLAIMS WARRANTIES.\n", false},
		{"url", "See <https://example.com/>.\n", "", "", "See <https://example.com/>.\n", false},
		{"example", "How to Apply These Terms to Your New Programs\n\nCopyright <year> <name of author>\n", "Company", "", "How to Apply These Terms to Your New Programs\n\nCopyright <year> <name of author>\n", false},
		{"wrapped example", "How to Apply These Terms to Your New Programs\n\nCopyright <year> <name of\nauthor>\n", "Company", "", "How to Apply These Terms to Your New Programs\n\nCopyright <year> <name of\nauthor>\n", false},
		{"unknown", "Copyright <year> <owner> <unrecognized field>\n", "Company", "", "Copyright 2026 Company <unrecognized field>\n", true},
		{"single pass", "Copyright <year> <owner>\n", "YEAR <year> OWNER", "", "Copyright 2026 YEAR <year> OWNER\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var warnings bytes.Buffer
			got := personalize(tc.text, tc.company, tc.maintainer, preparationDate, &warnings)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if (warnings.Len() > 0) != tc.warn {
				t.Errorf("warnings = %q, wanted warning: %v", warnings.String(), tc.warn)
			}
		})
	}
}

// TestPrepareWrappedDownload fills a multiword marker after source formatting
// has moved part of it onto the following physical line.
func TestPrepareWrappedDownload(t *testing.T) {
	prefix := "Copyright <year> " + strings.Repeat("notice ", 7)
	text := prefix + "<copyright holders>\n"
	formatted := Format(text)
	if !strings.Contains(formatted, "<copyright\nholders>") {
		t.Fatalf("test fixture did not wrap the marker: %q", formatted)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/licenses.json" {
			io.WriteString(w, `{"licenses":[{"licenseId":"ISC"}]}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"licenseId": "ISC", "licenseText": text})
	}))
	defer server.Close()
	filename := filepath.Join(t.TempDir(), "LICENSE")
	var warnings bytes.Buffer
	if err := prepare(filename, "ISC", "Company", "", server.Client(), server.URL, preparationDate, &warnings); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filename)
	want := Format(strings.Replace(prefix, "<year>", "2026", 1) + "Company\n")
	if err != nil || string(got) != want || warnings.Len() != 0 {
		t.Fatalf("wrapped download: got %q, want %q; warnings %q, error %v", got, want, warnings.String(), err)
	}
}

// TestPersonalizeWarnings reports each missing field once, even when repeated.
func TestPersonalizeWarnings(t *testing.T) {
	var warnings bytes.Buffer
	got := personalize("Copyright <year> <owner> <email>\n\n<copyright holder> offers no warranty; contact <email>.\n", "", "bad address", preparationDate, &warnings)
	if strings.Contains(got, "<owner>") || strings.Contains(got, "<email>") || strings.Contains(got, "<copyright holder>") {
		t.Fatalf("missing values left placeholders: %q", got)
	}
	if strings.Count(warnings.String(), "Warning:") != 2 {
		t.Errorf("wanted one holder and one email warning, got %q", warnings.String())
	}
}

// TestPrepareDownloaded covers preparation through the actual catalog loader.
func TestPrepareDownloaded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/licenses.json":
			io.WriteString(w, `{"licenses":[{"licenseId":"ISC"}]}`)
		case "/details/ISC.json":
			json.NewEncoder(w).Encode(map[string]string{"licenseId": "ISC", "licenseText": "Copyright <year> <owner> <email>\n\nTerms apply.\n"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	filename := filepath.Join(t.TempDir(), "LICENSE")
	var warnings bytes.Buffer
	if err := prepare(filename, "isc", "Company", "team@example.com", server.Client(), server.URL, preparationDate, &warnings); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filename)
	if err != nil || string(got) != "Copyright 2026 Company team@example.com\n\nTerms apply.\n" || warnings.Len() != 0 {
		t.Fatalf("downloaded result: %q, warnings %q, error %v", got, warnings.String(), err)
	}
	if err := prepare(filename, "Nonexistent-License", "", "", server.Client(), server.URL, preparationDate, &warnings); err == nil {
		t.Fatal("unknown identifier succeeded")
	}
	after, _ := os.ReadFile(filename)
	if !bytes.Equal(after, got) {
		t.Error("failed lookup overwrote existing destination")
	}
}

// TestPrepareFileErrors rejects invalid sources and unwritable destinations.
func TestPrepareFileErrors(t *testing.T) {
	dir := t.TempDir()
	cases := []struct{ filename, license string }{
		{filepath.Join(dir, "out"), dir},
		{filepath.Join(dir, "out"), filepath.Join(dir, "missing.txt")},
		{dir, "MIT"},
		{filepath.Join(dir, "missing", "out"), "MIT"},
		{"", "MIT"},
	}
	for _, tc := range cases {
		if err := prepare(tc.filename, tc.license, "Company", "", nil, "", preparationDate, io.Discard); err == nil {
			t.Errorf("expected error for filename %q, license %q", tc.filename, tc.license)
		}
	}
}
