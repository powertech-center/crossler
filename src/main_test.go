// CLI tests verify output streams and exit codes without invoking external packaging tools.
package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	previousVersion := Version
	Version = "test-version"
	t.Cleanup(func() {
		Version = previousVersion
	})

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name: "status",
			wantStdout: "Crossler test-version\n" +
				"Cross-platform packaging tool\n" +
				"Run 'crossler --help' for usage information.\n",
		},
		{
			name:       "version",
			args:       []string{"--version"},
			wantStdout: "test-version\n",
		},
		{
			name: "help",
			args: []string{"--help"},
			wantStdout: "Usage:\n" +
				"  crossler                        Show version and status\n" +
				"  crossler --version              Show version number\n" +
				"  crossler --help                 Show this help message\n" +
				"  crossler <config> [key=value]   Build packages from config\n",
		},
		{
			name:       "configuration is not implemented",
			args:       []string{"crossler.toml", "version=1.0"},
			wantCode:   1,
			wantStderr: "Not implemented yet\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}
