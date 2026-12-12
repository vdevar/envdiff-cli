package main

import (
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
