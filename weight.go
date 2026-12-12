// Home weight: how heavy the homepage is, counted the way the 512KB Club
// counts it — the page itself plus the stylesheets, scripts and images it
// loads, uncompressed. Measured from dist/ at every startup (so at every
// deploy) and shown on the 512KB Club project page next to the weight the
// site joined the club with.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The weight cptx.ee joined the 512KB Club with (blue team).
const (
	clubJoinedKB   = 351.72
	clubJoinedDate = "30.11.2026"
)

var (
	homeWeightBytes int64
	homeWeightDate  string
)

var (
	weightTagRE  = regexp.MustCompile(`<(?:link|script|img)\b[^>]*>`)
	weightAttrRE = regexp.MustCompile(`\b(?:href|src)="(/[^"?#]*)`)
)

// measureHomeWeight adds up dist/index.html and the local files it loads.
func measureHomeWeight(distDir string) int64 {
	html, err := os.ReadFile(filepath.Join(distDir, "index.html"))
	if err != nil {
		return 0
	}
	total := int64(len(html))
	seen := map[string]bool{}
	for _, tag := range weightTagRE.FindAllString(string(html), -1) {
		if strings.HasPrefix(tag, "<link") && !strings.Contains(tag, `rel="stylesheet"`) {
			continue // icons, feeds and canonical links aren't loaded with the page
		}
		m := weightAttrRE.FindStringSubmatch(tag)
		if m == nil || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		if fi, err := os.Stat(filepath.Join(distDir, filepath.FromSlash(m[1]))); err == nil && !fi.IsDir() {
			total += fi.Size()
		}
	}
	return total
}

// clubTeam names the 512KB Club team for a weight in KB.
func clubTeam(kb float64) string {
	switch {
	case kb < 100:
		return "green team range (under 100 KB)"
	case kb < 250:
		return "orange team range (under 250 KB)"
	case kb < 512:
		return "blue team range (under 512 KB)"
	}
	return "over 512 KB"
}

func setHomeWeight(distDir string) {
	homeWeightBytes = measureHomeWeight(distDir)
	homeWeightDate = time.Now().Format("02.01.2006")
}

// clubWeightData is the "weight" block of the 512KB Club project page.
func clubWeightData() map[string]any {
	nowKB := float64(homeWeightBytes) / 1024
	d := map[string]any{
		"joined":    fmt.Sprintf("%.2f KB", clubJoinedKB),
		"joinedOn":  clubJoinedDate,
		"joinedFor": "blue team",
		"hasNow":    homeWeightBytes > 0,
		"now":       fmt.Sprintf("%.2f KB", nowKB),
		"nowOn":     homeWeightDate,
		"nowFor":    clubTeam(nowKB),
		"change":    "",
	}
	if homeWeightBytes > 0 {
		d["change"] = fmt.Sprintf("%.0f%% lighter than when it joined", (1-nowKB/clubJoinedKB)*100)
		if nowKB > clubJoinedKB {
			d["change"] = fmt.Sprintf("%.0f%% heavier than when it joined", (nowKB/clubJoinedKB-1)*100)
		}
	}
	return d
}
