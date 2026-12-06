package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRuns(t *testing.T) {
	s, err := loadRuns(runsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range s.Runs {
		if !strings.Contains(r.mapSVG, `class="m-route"`) || !strings.HasPrefix(r.shapeSVG, "<svg") {
			t.Errorf("%s: map or shape not drawn", r.Slug)
		}
		if strings.Contains(r.mapSVG, "<script") {
			t.Errorf("%s: script in map", r.Slug)
		}
	}
}

func TestRunsRejectBadPaths(t *testing.T) {
	dir := t.TempDir()
	bad := `{"title":"x","width":10,"height":10,"route":"M0,0 L1,1\"/><script>","shape":""}`
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadRuns(dir); err == nil {
		t.Fatal("a path with markup was accepted")
	}
}
