package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRunRendering(t *testing.T) {
	dir := t.TempDir()
	input := writeFixture(t, dir, "greetings.tmpl",
		"Root: {{ .greeting }}\n{{ define \"shout\" }}{{ upper .greeting }}!{{ end }}")
	params := writeFixture(t, dir, "params.yml", "greeting: hello\nnested:\n  number: 0\n  enabled: false\n")
	list := writeFixture(t, dir, "list.yml", "- uno\n- dos\n")
	scalar := writeFixture(t, dir, "scalar.yml", "hello\n")

	tests := []struct {
		name  string
		args  []string
		input string
		want  string
	}{
		{name: "implicit stdin with Sprig", input: "{{ upper \"hi\" }}", want: "HI"},
		{name: "explicit stdin", args: []string{"-i", "-"}, input: "bytes\n", want: "bytes\n"},
		{name: "empty input flag uses stdin", args: []string{"--input="}, input: "bytes", want: "bytes"},
		{name: "empty template", want: ""},
		{name: "file and mapping", args: []string{"-i", input, "-p", params}, want: "Root: hello\n"},
		{name: "named template", args: []string{"--input", input, "--param", params, "--execute", "shout"}, want: "HELLO!"},
		{name: "parameters can be a list", args: []string{"-p", list}, input: "{{ range . }}{{ . }} {{ end }}", want: "uno dos "},
		{name: "parameters can be a scalar", args: []string{"-p", scalar}, input: "{{ upper . }}", want: "HELLO"},
		{name: "default missing key", args: []string{"-p", params}, input: "{{ .missing }}", want: "<no value>"},
		{
			name:  "strict accepts present zero values",
			args:  []string{"--strict", "-p", params},
			input: "{{ .nested.number }}:{{ .nested.enabled }}",
			want:  "0:false",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, strings.NewReader(tc.input), &stdout, &stderr)
			if code != 0 || stderr.Len() != 0 || stdout.String() != tc.want {
				t.Fatalf("run() = (%d, %q, %q), want (0, %q, empty stderr)", code, &stdout, &stderr, tc.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		t.Run(arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{arg}, iotest.ErrReader(io.ErrUnexpectedEOF), &stdout, &stderr)
			if code != 0 || stderr.Len() != 0 || strings.Count(stdout.String(), "Usage:") != 1 {
				t.Fatalf("run() = (%d, %q, %q), want (0, one usage message, empty stderr)", code, &stdout, &stderr)
			}
			for _, flag := range []string{"--input", "--param", "--strict", "--execute"} {
				if !strings.Contains(stdout.String(), flag) {
					t.Errorf("help is missing %s: %q", flag, &stdout)
				}
			}
		})
	}
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	invalidTemplate := writeFixture(t, dir, "invalid.tmpl", "{{")
	invalidYAML := writeFixture(t, dir, "invalid.yml", "foo: [one,\n")
	validYAML := writeFixture(t, dir, "valid.yml", "outer:\n  present: yes\n")
	missingFile := filepath.Join(dir, "missing.yml")

	tests := []struct {
		name  string
		args  []string
		input string
		want  []string
	}{
		{name: "unknown flag", args: []string{"--not-a-flag"}, want: []string{"unknown flag"}},
		{name: "unexpected positional", args: []string{"--", "extra"}, want: []string{"unexpected argument: \"extra\""}},
		{name: "empty name", args: []string{"--execute="}, want: []string{"--execute requires a non-empty template name"}},
		{name: "missing input file", args: []string{"-i", missingFile}, want: []string{"read template", missingFile}},
		{name: "missing parameter file", args: []string{"-p", missingFile}, want: []string{"read parameters", missingFile}},
		{name: "invalid template from file", args: []string{"-i", invalidTemplate}, want: []string{"parse template", invalidTemplate}},
		{name: "invalid template from stdin", input: "{{", want: []string{"parse template from stdin"}},
		{name: "invalid parameter file", args: []string{"-p", invalidYAML}, want: []string{"parse parameters", invalidYAML}},
		{name: "missing named template", args: []string{"--execute", "missing"}, input: "not written", want: []string{"execute template \"missing\" from stdin"}},
		{
			name:  "strict missing nested key in named template",
			args:  []string{"--strict", "--execute", "selected", "-p", validYAML},
			input: "{{ define \"selected\" }}{{ .outer.absent }}{{ end }}",
			want:  []string{"execute template \"selected\" from stdin", "map has no entry for key \"absent\""},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, strings.NewReader(tc.input), &stdout, &stderr)
			if code != 1 || stdout.Len() != 0 {
				t.Fatalf("run() = (%d, %q, %q), want (1, empty stdout, diagnostic)", code, &stdout, &stderr)
			}
			if strings.Count(stderr.String(), "go-template:") != 1 {
				t.Errorf("expected one diagnostic, got %q", &stderr)
			}
			for _, want := range tc.want {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr = %q, want it to contain %q", &stderr, want)
				}
			}
		})
	}
}

func TestRunIOErrors(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stdin io.Reader
		out   io.Writer
		want  string
	}{
		{name: "stdin", stdin: iotest.ErrReader(io.ErrUnexpectedEOF), out: io.Discard, want: "read template from stdin: unexpected EOF"},
		{name: "render", stdin: strings.NewReader("content"), out: brokenWriter{}, want: "execute template from stdin: io: read/write on closed pipe"},
		{name: "help", args: []string{"--help"}, stdin: strings.NewReader(""), out: brokenWriter{}, want: "write help: io: read/write on closed pipe"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if code := run(tc.args, tc.stdin, tc.out, &stderr); code != 1 || !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("run() = (%d, %q), want (1, diagnostic containing %q)", code, &stderr, tc.want)
			}
		})
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func writeFixture(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
