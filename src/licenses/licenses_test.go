// License tests cover offline templates, SPDX downloads, and source failures.
// The optional network test checks the real catalog without making CI depend on it.
package licenses

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBundled(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "bundled licenses must work offline", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	cases := []struct {
		identifier string
		contains   string
	}{
		{"pRoPrIeTaRy", "licensed, not sold"},
		{" mit ", "Permission is hereby granted"},
		{"APACHE-2.0", "Apache License"},
		{"bsd-3-clause", "Redistribution and use"},
		{"MPL-2.0", "Mozilla Public License"},
		{"GPL-2.0", "GNU GENERAL PUBLIC LICENSE"},
		{"GPL-2.0-only", "GNU GENERAL PUBLIC LICENSE"},
		{"GPL-3.0", "GNU GENERAL PUBLIC LICENSE"},
		{"gpl-3.0-ONLY", "GNU GENERAL PUBLIC LICENSE"},
		{"agpl-3.0", "GNU AFFERO GENERAL PUBLIC LICENSE"},
		{"AGPL-3.0-only", "GNU AFFERO GENERAL PUBLIC LICENSE"},
	}
	for _, tc := range cases {
		t.Run(tc.identifier, func(t *testing.T) {
			text, err := load(context.Background(), tc.identifier, server.Client(), server.URL)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(text, tc.contains) {
				t.Errorf("template %q is missing %q", tc.identifier, tc.contains)
			}
			publicText, err := Text(context.Background(), tc.identifier)
			if err != nil || publicText != text {
				t.Errorf("public Text differs from offline template: %v", err)
			}
		})
	}
	if requests != 0 {
		t.Errorf("bundled lookups made %d network requests", requests)
	}
}

func TestDownload(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		switch r.URL.Path {
		case "/licenses.json":
			fmt.Fprint(w, `{"licenses":[{"licenseId":"ISC"}]}`)
		case "/details/ISC.json":
			fmt.Fprint(w, `{"licenseId":"ISC","licenseText":"ISC test license\n"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	text, err := load(context.Background(), "isc", server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if text != "ISC test license\n" {
		t.Errorf("downloaded text = %q", text)
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(paths, ",") != "/licenses.json,/details/ISC.json" {
		t.Errorf("unexpected catalog/detail requests: %v", paths)
	}
}

func TestGNUOrLater(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/licenses.json":
			fmt.Fprint(w, `{"licenses":[{"licenseId":"GPL-3.0-or-later"}]}`)
		case "/details/GPL-3.0-or-later.json":
			fmt.Fprint(w, `{"licenseId":"GPL-3.0-or-later","licenseText":"Downloaded or-later template"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	text, err := load(context.Background(), "gpl-3.0-OR-LATER", server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if text != "Downloaded or-later template\n" {
		t.Errorf("or-later identifier used a different template: %q", text)
	}
}

func TestDownloadFormatting(t *testing.T) {
	source := "MIT License\n\n" + strings.Repeat("Permission is granted. ", 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/licenses.json" {
			fmt.Fprint(w, `{"licenses":[{"licenseId":"MIT"}]}`)
			return
		}
		fmt.Fprintf(w, `{"licenseId":"MIT","licenseText":%q}`, source)
	}))
	defer server.Close()
	// The direct downloader must bypass the real bundled MIT template and apply
	// the same formatter used by generation and the normal download fallback.
	text, err := download(context.Background(), "MIT", server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	want := "MIT License\n\n" + strings.TrimSpace(strings.Repeat("Permission is granted. ", 3)) + "\n"
	want += strings.Repeat(strings.TrimSpace(strings.Repeat("Permission is granted. ", 3))+"\n", 3)
	if text != want {
		t.Errorf("download did not reconstruct and wrap paragraphs:\ngot %q\nwant %q", text, want)
	}
}

func TestDownloadErrors(t *testing.T) {
	cases := []struct {
		name          string
		catalog       string
		details       string
		catalogStatus int
		detailsStatus int
		want          string
	}{
		{name: "unknown", catalog: `{"licenses":[]}`, want: "not found"},
		{name: "missing catalog", catalogStatus: 404, want: "HTTP 404"},
		{name: "catalog unavailable", catalogStatus: 503, want: "HTTP 503"},
		{name: "invalid catalog", catalog: `<html>error</html>`, want: "decode license data"},
		{name: "oversized catalog", catalog: strings.Repeat(" ", maxResponseSize+1), want: "exceeds"},
		{name: "missing text", detailsStatus: 404, want: "HTTP 404"},
		{name: "text unavailable", detailsStatus: 500, want: "HTTP 500"},
		{name: "invalid details", details: `{`, want: "decode license data"},
		{name: "empty text", details: `{"licenseId":"ISC","licenseText":" "}`, want: "invalid SPDX text"},
		{name: "wrong license", details: `{"licenseId":"MIT","licenseText":"wrong text"}`, want: "invalid SPDX text"},
		{name: "oversized text", details: strings.Repeat(" ", maxResponseSize+1), want: "exceeds"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/licenses.json" {
					if tc.catalogStatus != 0 {
						w.WriteHeader(tc.catalogStatus)
					}
					if tc.catalog != "" {
						fmt.Fprint(w, tc.catalog)
					} else {
						fmt.Fprint(w, `{"licenses":[{"licenseId":"ISC"}]}`)
					}
					return
				}
				if tc.detailsStatus != 0 {
					w.WriteHeader(tc.detailsStatus)
				}
				fmt.Fprint(w, tc.details)
			}))
			defer server.Close()
			text, err := load(context.Background(), "ISC", server.Client(), server.URL)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
			if text != "" {
				t.Errorf("returned text on failure: %q", text)
			}
		})
	}
}

func TestCancellationAndTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Text(ctx, "MIT"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled lookup: %v", err)
	}
	if _, err := Text(context.Background(), "  "); err == nil {
		t.Fatal("empty identifier accepted")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	client := server.Client()
	client.Timeout = 50 * time.Millisecond
	if _, err := load(context.Background(), "ISC", client, server.URL); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("download timeout: %v", err)
	}
	client.Timeout = 0
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := load(ctx, "ISC", server.Client(), server.URL); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("context deadline: %v", err)
	}
}

func TestTextSPDX(t *testing.T) {
	if os.Getenv("CROSSLER_TEST_NETWORK") != "1" {
		t.Skip("set CROSSLER_TEST_NETWORK=1 to check the live SPDX source")
	}
	for _, tc := range []struct{ identifier, contains string }{
		{"isc", "Permission to use"},
		{"unlicense", "public domain"},
	} {
		t.Run(tc.identifier, func(t *testing.T) {
			text, err := Text(context.Background(), tc.identifier)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(text, tc.contains) {
				t.Fatalf("unexpected live SPDX text: %q", text)
			}
		})
	}
	if _, err := Text(context.Background(), "Crossler-Nonexistent-License"); err == nil {
		t.Fatal("nonexistent SPDX license accepted")
	}
}
