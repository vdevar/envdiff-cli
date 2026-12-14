package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseEnv(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    EnvMap
		wantErr bool
	}{
		{
			name:  "simple",
			input: "A=1\nB=two\n",
			want:  EnvMap{"A": "1", "B": "two"},
		},
		{
			name:  "comments and export",
			input: "# note\nexport A=1\n\nB=2 # inline\n",
			want:  EnvMap{"A": "1", "B": "2 # inline"},
		},
		{
			name:  "quoted values",
			input: "A=\"hello world\"\nB='single value'\nC=\"\"\n",
			want:  EnvMap{"A": "hello world", "B": "single value", "C": ""},
		},
		{
			name:  "duplicate last wins",
			input: "A=1\nA=2\n",
			want:  EnvMap{"A": "2"},
		},
		{
			name:    "invalid line",
			input:   "A=1\nNOPE\n",
			wantErr: true,
		},
		{
			name:    "invalid key",
			input:   "1A=1\n",
			wantErr: true,
		},
		{
			name:    "unterminated quote",
			input:   "A=\"oops\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEnv(strings.NewReader(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v want %#v", got, tt.want)
			}
		})
	}
}

func TestDiffEnvs(t *testing.T) {
	tests := []struct {
		name  string
		left  EnvMap
		right EnvMap
		want  Diff
	}{
		{
			name:  "mixed changes",
			left:  EnvMap{"A": "1", "B": "2", "C": "3"},
			right: EnvMap{"A": "1", "B": "20", "D": "4"},
			want: Diff{
				Added:     []Pair{{Key: "D", Value: "4"}},
				Removed:   []Pair{{Key: "C", Value: "3"}},
				Changed:   []Change{{Key: "B", Left: "2", Right: "20"}},
				Unchanged: []Pair{{Key: "A", Value: "1"}},
			},
		},
		{
			name:  "all unchanged",
			left:  EnvMap{"A": "1"},
			right: EnvMap{"A": "1"},
			want: Diff{
				Added:     []Pair{},
				Removed:   []Pair{},
				Changed:   []Change{},
				Unchanged: []Pair{{Key: "A", Value: "1"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DiffEnvs(tt.left, tt.right); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v want %#v", got, tt.want)
			}
		})
	}
}

func TestFormatText(t *testing.T) {
	diff := Diff{
		Added:     []Pair{{Key: "B", Value: "2"}},
		Removed:   []Pair{{Key: "A", Value: "1"}},
		Changed:   []Change{{Key: "C", Left: "old", Right: "new"}},
		Unchanged: []Pair{{Key: "D", Value: "4"}},
	}
	var buf bytes.Buffer
	if err := FormatText(&buf, diff, true); err != nil {
		t.Fatalf("format text: %v", err)
	}
	want := "+ B=2\n- A=1\n~ C: old -> new\n= D=4\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	left := filepath.Join(dir, "left.env")
	right := filepath.Join(dir, "right.env")
	if err := os.WriteFile(left, []byte("A=1\nB=2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(right, []byte("A=1\nB=3\nC=4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantOutput []string
	}{
		{
			name:       "text diff",
			args:       []string{"--left", left, "--right", right},
			wantCode:   1,
			wantOutput: []string{"+ C=4", "~ B: 2 -> 3"},
		},
		{
			name:       "json diff",
			args:       []string{"--left", left, "--right", right, "--format", "json"},
			wantCode:   1,
			wantOutput: []string{"\"schema_version\": 1", "\"changed\""},
		},
		{
			name:       "no differences",
			args:       []string{"--left", left, "--right", left},
			wantCode:   0,
			wantOutput: []string{},
		},
		{
			name:       "missing flags",
			args:       []string{},
			wantCode:   2,
			wantOutput: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != tt.wantCode {
				t.Fatalf("exit code = %d want %d; stderr=%s", got, tt.wantCode, stderr.String())
			}
			for _, want := range tt.wantOutput {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("output %q missing %q", stdout.String(), want)
				}
			}
		})
	}
}
