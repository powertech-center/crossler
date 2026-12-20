// Package licenses supplies bundled license templates and downloads other SPDX
// license texts. Templates are formatted to 78 columns; product-specific notices and
// user-supplied files are handled by the packaging configuration layer.
package licenses

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// #region Sources - Bundled templates and the SPDX catalog

const (
	spdxRepository  = "https://raw.githubusercontent.com/spdx/license-list-data/"
	spdxURL         = spdxRepository + "main/json"
	maxResponseSize = 4 << 20
)

// Standard templates are regenerated from spdx/license-list-data by generate.go.
// Proprietary is Crossler's own template. GNU short names use the -only entries.
//
//go:generate go run generate.go
//go:embed *.txt
var templates embed.FS

var downloadClient = &http.Client{Timeout: 20 * time.Second}

// bundledName maps case-insensitive Crossler names to embedded filenames.
// The old GNU identifiers denote the same version as their explicit -only IDs.
func bundledName(identifier string) string {
	switch strings.ToLower(identifier) {
	case "proprietary":
		return "Proprietary"
	case "mit":
		return "MIT"
	case "apache-2.0":
		return "Apache-2.0"
	case "bsd-3-clause":
		return "BSD-3-Clause"
	case "mpl-2.0":
		return "MPL-2.0"
	case "gpl-2.0", "gpl-2.0-only":
		return "GPL-2.0"
	case "gpl-3.0", "gpl-3.0-only":
		return "GPL-3.0"
	case "agpl-3.0", "agpl-3.0-only":
		return "AGPL-3.0"
	default:
		return ""
	}
}

// #endregion Sources

// #region Downloads - Bounded requests with cancellation and source validation

// readJSON rejects HTTP failures, oversized responses, and malformed JSON.
func readJSON(ctx context.Context, client *http.Client, address string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return fmt.Errorf("create license request: %w", err)
	}
	response, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download license data: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download license data: HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return fmt.Errorf("read license data: %w", err)
	}
	if len(data) > maxResponseSize {
		return fmt.Errorf("license data exceeds %d bytes", maxResponseSize)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode license data: %w", err)
	}
	return nil
}

// download retrieves and formats SPDX text. The catalog supplies the
// canonical spelling, so mixed-case input also works for downloaded licenses.
func download(ctx context.Context, identifier string, client *http.Client, sourceURL string) (string, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return "", fmt.Errorf("license identifier is empty")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var catalog struct {
		Licenses []struct {
			ID string `json:"licenseId"`
		} `json:"licenses"`
	}
	if err := readJSON(ctx, client, sourceURL+"/licenses.json", &catalog); err != nil {
		return "", fmt.Errorf("resolve license %q: %w", identifier, err)
	}
	for _, entry := range catalog.Licenses {
		if !strings.EqualFold(entry.ID, identifier) {
			continue
		}
		var license struct {
			ID   string `json:"licenseId"`
			Text string `json:"licenseText"`
		}
		address := sourceURL + "/details/" + url.PathEscape(entry.ID) + ".json"
		if err := readJSON(ctx, client, address, &license); err != nil {
			return "", fmt.Errorf("load license %q: %w", identifier, err)
		}
		if license.ID != entry.ID || strings.TrimSpace(license.Text) == "" {
			return "", fmt.Errorf("invalid SPDX text for license %q", identifier)
		}
		return Format(license.Text), nil
	}
	return "", fmt.Errorf("license %q not found in SPDX", identifier)
}

// #endregion Downloads

// load checks embedded names before consulting the external source.
func load(ctx context.Context, identifier string, client *http.Client, sourceURL string) (string, error) {
	identifier = strings.TrimSpace(identifier)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if name := bundledName(identifier); name != "" {
		data, err := templates.ReadFile(name + ".txt")
		if err != nil {
			return "", fmt.Errorf("read bundled license %q: %w", identifier, err)
		}
		return string(data), nil
	}
	return download(ctx, identifier, client, sourceURL)
}

// Download fetches a license directly from an SPDX Git revision and formats it
// with Format, bypassing bundled templates. A commit SHA makes regeneration
// reproducible; an empty revision uses the current main branch.
// It has the same identifier, cancellation, and network error behavior as Text.
func Download(ctx context.Context, identifier, revision string) (string, error) {
	if revision == "" {
		revision = "main"
	}
	sourceURL := spdxRepository + url.PathEscape(revision) + "/json"
	return download(ctx, identifier, downloadClient, sourceURL)
}

// Text returns a formatted license template by case-insensitive identifier.
// Proprietary and seven common licenses are bundled; explicit GNU -only names
// are aliases for the corresponding bundled GNU texts.
// Other identifiers are downloaded from SPDX with a 20-second request timeout.
// Unknown identifiers, unavailable downloads, and canceled contexts return errors.
// This function accepts individual identifiers, not paths or SPDX expressions.
func Text(ctx context.Context, identifier string) (string, error) {
	return load(ctx, identifier, downloadClient, spdxURL)
}
