package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type EnvMap map[string]string

type Pair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Change struct {
	Key   string `json:"key"`
	Left  string `json:"left"`
	Right string `json:"right"`
}

type Summary struct {
	Added     int `json:"added"`
	Removed   int `json:"removed"`
	Changed   int `json:"changed"`
	Unchanged int `json:"unchanged"`
}

type Report struct {
	SchemaVersion int      `json:"schema_version"`
	Left          string   `json:"left,omitempty"`
	Right         string   `json:"right,omitempty"`
	Summary       Summary  `json:"summary"`
	Added         []Pair   `json:"added"`
	Removed       []Pair   `json:"removed"`
	Changed       []Change `json:"changed"`
	Unchanged     []Pair   `json:"unchanged,omitempty"`
}

type Diff struct {
	Added     []Pair
	Removed   []Pair
	Changed   []Change
	Unchanged []Pair
}

func ParseEnv(r io.Reader) (EnvMap, error) {
	out := make(EnvMap)
	scanner := bufio.NewScanner(r)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.IndexByte(line, '=')
		if eq < 1 {
			return nil, fmt.Errorf("line %d: expected KEY=VALUE", lineNo)
		}
		key := strings.TrimSpace(line[:eq])
		if !validKey(key) {
			return nil, fmt.Errorf("line %d: invalid key %q", lineNo, key)
		}
		value, err := parseValue(strings.TrimSpace(line[eq+1:]))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		out[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func validKey(key string) bool {
	if key == "" {
		return false
	}
	for i, r := range key {
		if r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			continue
		}
		if i > 0 && r >= '0' && r <= '9' {
			continue
		}
		return false
	}
	return true
}

func parseValue(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	switch raw[0] {
	case '"':
		if len(raw) < 2 || raw[len(raw)-1] != '"' {
			return "", fmt.Errorf("unterminated double quote")
		}
		value, err := strconv.Unquote(raw)
		if err != nil {
			return "", fmt.Errorf("invalid quoted value: %w", err)
		}
		return value, nil
	case '\'':
		if len(raw) < 2 || raw[len(raw)-1] != '\'' {
			return "", fmt.Errorf("unterminated single quote")
		}
		return raw[1 : len(raw)-1], nil
	default:
		return raw, nil
	}
}

func DiffEnvs(left, right EnvMap) Diff {
	keys := make([]string, 0, len(left)+len(right))
	seen := make(map[string]struct{}, len(left)+len(right))
	for key := range left {
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			keys = append(keys, key)
		}
	}
	for key := range right {
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)

	diff := Diff{
		Added:     make([]Pair, 0),
		Removed:   make([]Pair, 0),
		Changed:   make([]Change, 0),
		Unchanged: make([]Pair, 0),
	}
	for _, key := range keys {
		leftValue, leftOK := left[key]
		rightValue, rightOK := right[key]
		switch {
		case leftOK && rightOK:
			if leftValue == rightValue {
				diff.Unchanged = append(diff.Unchanged, Pair{Key: key, Value: leftValue})
			} else {
				diff.Changed = append(diff.Changed, Change{Key: key, Left: leftValue, Right: rightValue})
			}
		case leftOK:
			diff.Removed = append(diff.Removed, Pair{Key: key, Value: leftValue})
		case rightOK:
			diff.Added = append(diff.Added, Pair{Key: key, Value: rightValue})
		}
	}
	return diff
}

func FormatText(w io.Writer, diff Diff, showSame bool) error {
	for _, pair := range diff.Added {
		if _, err := fmt.Fprintf(w, "+ %s=%s\n", pair.Key, pair.Value); err != nil {
			return err
		}
	}
	for _, pair := range diff.Removed {
		if _, err := fmt.Fprintf(w, "- %s=%s\n", pair.Key, pair.Value); err != nil {
			return err
		}
	}
	for _, change := range diff.Changed {
		if _, err := fmt.Fprintf(w, "~ %s: %s -> %s\n", change.Key, change.Left, change.Right); err != nil {
			return err
		}
	}
	if showSame {
		for _, pair := range diff.Unchanged {
			if _, err := fmt.Fprintf(w, "= %s=%s\n", pair.Key, pair.Value); err != nil {
				return err
			}
		}
	}
	return nil
}

func BuildReport(leftPath, rightPath string, diff Diff) Report {
	return Report{
		SchemaVersion: 1,
		Left:          leftPath,
		Right:         rightPath,
		Summary: Summary{
			Added:     len(diff.Added),
			Removed:   len(diff.Removed),
			Changed:   len(diff.Changed),
			Unchanged: len(diff.Unchanged),
		},
		Added:     diff.Added,
		Removed:   diff.Removed,
		Changed:   diff.Changed,
		Unchanged: diff.Unchanged,
	}
}

func FormatJSON(leftPath, rightPath string, diff Diff) ([]byte, error) {
	return json.MarshalIndent(BuildReport(leftPath, rightPath, diff), "", "  ")
}
