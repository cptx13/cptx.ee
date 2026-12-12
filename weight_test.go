package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMeasureHomeWeight(t *testing.T) {
	dir := t.TempDir()
	html := `<html><head><link rel="icon" href="/favicon.ico"><link rel="stylesheet" href="/css/s.css?v=1">` +
		`<script src="/js/a.js?v=1"></script><script>inline()</script></head>` +
		`<body><img src="/images/b.svg"><img src="/images/b.svg"><a href="/css/s.css">x</a></body></html>`
	files := map[string]int{"css/s.css": 100, "js/a.js": 20, "images/b.svg": 7, "favicon.ico": 999}
	for p, n := range files {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), make([]byte, n), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644)
	want := int64(len(html) + 100 + 20 + 7) // favicon and plain links not counted, the svg once
	if got := measureHomeWeight(dir); got != want {
		t.Errorf("weight = %d, want %d", got, want)
	}
	if measureHomeWeight(t.TempDir()) != 0 {
		t.Error("no index.html should weigh 0")
	}
	if clubTeam(81) != "green team range (under 100 KB)" || clubTeam(351.72) != "blue team range (under 512 KB)" {
		t.Error("clubTeam ranges")
	}
}
