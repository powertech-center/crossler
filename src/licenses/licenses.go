// Package licenses supplies bundled license templates and downloads other SPDX
// license texts. Prepare copies a custom file unchanged or writes a personalized
// template, formatted to 78 columns, for the packaging configuration layer.
package licenses

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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

// #region Preparation - Personalization and a single output file

// placeholders recognizes explicit fields and conventional uppercase fields.
// Bare words are interpreted only in copyright notices, never in legal prose.
var placeholders = regexp.MustCompile(`<([^<>\r\n]+)>|\[([^\[\]\r\n]+)\]|\b(?:YEAR|YYYY|AUTHOR|OWNER|EMAIL)\b`)

// wrappedFields restores recognized fields split by the source formatter.
var wrappedFields = regexp.MustCompile(`<[^<>]{1,200}>|\[[^\[\]]{1,200}\]`)

// fieldKinds maps alternate source spellings to the three supplied values.
var fieldKinds = map[string]string{
	"year": "year", "yyyy": "year",
	"owner": "company", "author": "company", "copyright holder": "company",
	"copyright holders": "company", "copyright owner": "company",
	"copyright owners": "company", "name of copyright owner": "company",
	"name of author": "company", "organization": "company",
	"email": "email", "e-mail": "email", "email address": "email", "e-mail address": "email",
}

// noticeSpacing removes spaces left before punctuation by omitted fields.
var noticeSpacing = regexp.MustCompile(`[ \t]+([.,;:])`)

// personalize fills known fields without rewriting literal names or years.
// Recognized application sections remain examples, including unfilled fields.
// Unknown fields are retained with a warning; SPDX has no universal field schema.
func personalize(text, company, maintainer string, now time.Time, warnings io.Writer) string {
	company = strings.Join(strings.Fields(company), " ")
	email := ""
	if address, err := mail.ParseAddress(strings.TrimSpace(maintainer)); err == nil {
		email = address.Address
	}
	warned := make(map[string]bool)
	warn := func(message string) {
		if !warned[message] {
			fmt.Fprintln(warnings, "Warning: "+message)
			warned[message] = true
		}
	}
	// Only the recognized instruction suffix is excluded. Its fields describe
	// example source headers rather than the copyright of the packaged product.
	boundary := len(text)
	offset := 0
	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(lower, "how to apply") || strings.HasPrefix(lower, "appendix:") || strings.HasPrefix(lower, "how to use this license") {
			boundary = offset
			break
		}
		offset += len(line) + 1
	}
	body := wrappedFields.ReplaceAllStringFunc(text[:boundary], func(token string) string {
		field := strings.ToLower(strings.Join(strings.Fields(token[1:len(token)-1]), " "))
		if strings.ContainsAny(token, "\r\n") && fieldKinds[field] != "" {
			return token[:1] + field + token[len(token)-1:]
		}
		return token
	})
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		lower := strings.ToLower(strings.TrimSpace(line))
		notice := strings.HasPrefix(lower, "copyright") || strings.HasPrefix(lower, "©")
		changed := false
		lines[i] = placeholders.ReplaceAllStringFunc(line, func(token string) string {
			field := token
			bracketed := token[0] == '<' || token[0] == '['
			if bracketed {
				field = token[1 : len(token)-1]
			} else if !notice {
				return token
			}
			field = strings.ToLower(strings.Join(strings.Fields(field), " "))
			var value string
			switch fieldKinds[field] {
			case "year":
				value = fmt.Sprintf("%04d", now.Year())
			case "company":
				value = company
				if value == "" {
					warn("license requires a copyright holder; company is empty")
				}
			case "email":
				value = email
				if value == "" {
					warn("license requires an email address; maintainer has no valid address")
				}
			default:
				// URLs, addresses, and numeric references are not template fields.
				if bracketed && !strings.ContainsAny(field, ":/@") && strings.ContainsAny(field, "abcdefghijklmnopqrstuvwxyz") {
					warn(fmt.Sprintf("unrecognized license field %q was left unchanged", token))
				}
				return token
			}
			changed = true
			return value
		})
		if changed {
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			lines[i] = indent + noticeSpacing.ReplaceAllString(strings.Join(strings.Fields(lines[i]), " "), "$1")
		}
	}
	return Format(strings.Join(lines, "\n") + text[boundary:])
}

// prepare injects the download source, clock, and warning output for testing.
// Relative source paths are resolved against the working directory; callers that
// interpret paths relative to input must resolve them before calling Prepare.
func prepare(filename, license, company, maintainer string, client *http.Client, sourceURL string, now time.Time, warnings io.Writer) error {
	if strings.TrimSpace(filename) == "" {
		return fmt.Errorf("license output filename is empty")
	}
	license = strings.TrimSpace(license)
	var data []byte
	if license != "" {
		info, err := os.Stat(license)
		if err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("license source %q is not a regular file", license)
			}
			data, err = os.ReadFile(license)
			if err != nil {
				return fmt.Errorf("read license file %q: %w", license, err)
			}
			if output, err := os.Stat(filename); err == nil && os.SameFile(info, output) {
				return nil
			}
		} else if !os.IsNotExist(err) || filepath.IsAbs(license) || strings.ContainsAny(license, `/\`) {
			return fmt.Errorf("read license file %q: %w", license, err)
		}
	}
	if data == nil {
		if license == "" {
			license = "Proprietary"
		}
		text, err := load(context.Background(), license, client, sourceURL)
		if err != nil {
			return err
		}
		data = []byte(personalize(text, company, maintainer, now, warnings))
	}
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("write license file %q: %w", filename, err)
	}
	return nil
}

// Prepare writes a custom license file or a generated license to filename.
// An existing source file takes precedence over a case-insensitive license ID.
// Custom files are copied byte for byte; an empty license selects Proprietary.
// Known template fields use the current local year, company, and the email in
// maintainer (either a bare address or Name <address>). Missing values are omitted
// with warnings on stderr. Recognized application sections and literal notices stay;
// unrecognized fields remain unchanged with warnings rather than being guessed.
// Relative paths use the working directory. The output directory must exist.
// Unknown IDs, source, download, and write failures return errors for the caller
// to report and abort packaging. This function never exits the process.
func Prepare(filename, license, company, maintainer string) error {
	return prepare(filename, license, company, maintainer, downloadClient, spdxURL, time.Now(), os.Stderr)
}

// #endregion Preparation
