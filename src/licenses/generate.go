//go:build ignore

// Regenerate the bundled standard licenses through the production SPDX downloader
// and formatter. Run go generate ./src/licenses from the module root.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/powertech-center/crossler/src/licenses"
)

// sourceRevision pins all templates to one reviewed SPDX snapshot. Update this
// SHA deliberately when refreshing the catalog, rather than mixing revisions.
const sourceRevision = "8ef412df51e71cd92dafdf837676973375627222"

// regenerate fetches every source before replacing files, so an unavailable
// source cannot leave a mixture of refreshed and stale templates.
func regenerate() error {
	sources := []struct {
		name       string
		identifier string
	}{
		{"MIT", "MIT"},
		{"Apache-2.0", "Apache-2.0"},
		{"GPL-3.0", "GPL-3.0-only"},
		{"AGPL-3.0", "AGPL-3.0-only"},
		{"GPL-2.0", "GPL-2.0-only"},
		{"BSD-3-Clause", "BSD-3-Clause"},
		{"MPL-2.0", "MPL-2.0"},
	}
	texts := make(map[string]string, len(sources)+1)
	for _, source := range sources {
		text, err := licenses.Download(context.Background(), source.identifier, sourceRevision)
		if err != nil {
			return fmt.Errorf("regenerate %s: %w", source.name, err)
		}
		texts[source.name] = text
	}
	proprietary, err := os.ReadFile("Proprietary.txt")
	if err != nil {
		return err
	}
	texts["Proprietary"] = licenses.Format(string(proprietary))
	for name, text := range texts {
		if err := os.WriteFile(name+".txt", []byte(text), 0644); err != nil {
			return err
		}
		fmt.Println("Generated", name+".txt")
	}
	return nil
}

func main() {
	if err := regenerate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
