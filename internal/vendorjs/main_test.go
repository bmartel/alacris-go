package main

import (
	"crypto/sha1"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStaleUI(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "ui", "components"), 0o755); err != nil {
		t.Fatal(err)
	}
	const stale = "ui/components/old.js"
	for _, name := range []string{"ui/index.js", stale, "alacris.js"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := staleUI(dir, map[string][]byte{"ui/index.js": nil})
	if err != nil || !slices.Equal(got, []string{stale}) {
		t.Fatalf("staleUI = %v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, stale)); err != nil {
		t.Fatalf("checking stale files must leave them in place: %v", err)
	}
}

func TestReadBounded(t *testing.T) {
	got, err := readBounded(strings.NewReader("abc"), 3)
	if err != nil || string(got) != "abc" {
		t.Fatalf("exact limit: %q, %v", got, err)
	}
	if got, err := readBounded(strings.NewReader("abcd"), 3); err == nil || got != nil {
		t.Fatalf("oversized file: %q, %v", got, err)
	}
}

func TestVerifyDist(t *testing.T) {
	data := []byte("package")
	sum := sha512.Sum512(data)
	integrity := "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
	legacy := fmt.Sprintf("%x", sha1.Sum(data))
	if err := verifyDist(data, integrity, ""); err != nil {
		t.Fatal(err)
	}
	if err := verifyDist(data, "", legacy); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"sha512-wrong", "unknown-hash"} {
		if verifyDist(data, invalid, legacy) == nil {
			t.Errorf("accepted %q using fallback checksum", invalid)
		}
	}
	if verifyDist(data, "", "") == nil {
		t.Error("accepted unverified bytes")
	}
}
