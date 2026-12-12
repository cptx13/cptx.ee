// Links: /pockets/links/ — the cheatsheet's links, the articles kept from
// them (data/reads.tsv) and the latest posts from their feeds, in one page.
// Views: ?view=kept, ?view=latest, or one section (?view=blogs …); default all.

package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/dhamidi/htmlc"
)

const cheatsheetFile = "content/pockets/cheatsheet.md"

// LinkSection is one heading of the cheatsheet with its links.
type LinkSection struct {
	Slug, Title string
	Links       []LinkItem
}

// LinkItem is one link of the cheatsheet.
type LinkItem struct{ Name, URL, Host string }

var cheatLinkRe = regexp.MustCompile(`^\s*[*-]\s*\[([^\]]+)\]\(([^)\s]+)\)`)

func parseCheatsheet(text string) []LinkSection {
	var out []LinkSection
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "#### ") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "#### "))
			slug := strings.ToLower(strings.SplitN(title, "/", 2)[0])
			out = append(out, LinkSection{Slug: slug, Title: strings.ToLower(strings.ReplaceAll(title, "/", " / "))})
			continue
		}
		if m := cheatLinkRe.FindStringSubmatch(line); m != nil && len(out) > 0 {
			s := &out[len(out)-1]
			s.Links = append(s.Links, LinkItem{Name: m[1], URL: m[2], Host: linkHost(m[2])})
		}
	}
	return out
}

// linkHost is the host without www., with the internationalised マリウス host
// written the way the feed and kept list write it, so the two match.
func linkHost(s string) string {
	h := readHost(s)
	if h == "マリウス.com" {
		return "xn--gckvb8fzb.com"
	}
	return h
}

func keptDate(k string) string {
	if len(k) == 10 {
		return k[8:10] + "." + k[5:7] + "." + k[2:4]
	}
	if len(k) == 7 {
		return k[5:7] + "." + k[0:4]
	}
	return k
}

func buildLinksData(reads []Read, cache *FeedCache, q url.Values) map[string]any {
	b, _ := os.ReadFile(cheatsheetFile)
	sections := parseCheatsheet(string(b))

	keptBy := map[string]int{}
	keptKey := map[string]bool{}
	for _, r := range reads {
		keptBy[linkHost(r.URL)]++
		keptKey[linkKey(r.URL)] = true
	}
	feedHosts := map[string]bool{}
	for _, s := range feedSources {
		feedHosts[linkHost(s.FeedURL)] = true
	}

	view := q.Get("view")
	valid := map[string]bool{"all": true, "kept": true, "latest": true}
	total := 0
	for _, s := range sections {
		valid[s.Slug] = true
		total += len(s.Links)
	}
	if !valid[view] {
		view = "all"
	}

	var secs []any
	for _, s := range sections {
		if view != "all" && view != s.Slug {
			continue
		}
		var rows []any
		for _, l := range s.Links {
			rows = append(rows, map[string]any{
				"Name": l.Name, "URL": l.URL, "Host": strings.TrimPrefix(readHost(l.URL), "www."),
				"Kept": keptBy[l.Host], "HasKept": keptBy[l.Host] > 0, "InFeed": feedHosts[l.Host],
			})
		}
		secs = append(secs, map[string]any{"Title": s.Title, "Slug": s.Slug, "Anchor": "#" + s.Slug, "Count": len(s.Links), "Links": rows})
	}

	var kept []any
	for i, r := range reads {
		if view == "all" && i >= 5 {
			break
		}
		by := r.Author
		if h := readHost(r.URL); h != "" {
			if h == "xn--gckvb8fzb.com" {
				h = "マリウス.com"
			}
			if by != "" {
				by += " · "
			}
			by += h
		}
		kept = append(kept, map[string]any{"Date": keptDate(r.Kept), "Title": r.Title, "URL": r.URL, "By": by})
	}

	var latest []any
	if cache != nil && (view == "latest" || view == "all") {
		for i, it := range cache.Items {
			if view == "all" && i >= 5 {
				break
			}
			latest = append(latest, map[string]any{
				"Date": it.Date.Format("02.01.06"), "Title": it.Title, "URL": it.Link, "Source": it.Source,
				"Kept": keptKey[linkKey(it.Link)],
			})
		}
	}

	views := []any{
		map[string]any{"Label": "all", "N": strconv.Itoa(total), "Href": "/pockets/links/", "Active": view == "all"},
		map[string]any{"Label": "★ kept", "N": strconv.Itoa(len(reads)), "Href": "/pockets/links/?view=kept", "Active": view == "kept"},
		map[string]any{"Label": "◉ feed", "N": strconv.Itoa(len(feedSources)), "Href": "/pockets/links/?view=latest", "Active": view == "latest"},
	}

	return map[string]any{
		"views": views, "sections": secs,
		"showKept": view == "all" || view == "kept", "kept": kept, "keptMore": view == "all" && len(reads) > 5,
		"keptCount": len(reads), "showLatest": view == "latest" || view == "all", "latest": latest, "noLatest": len(latest) == 0,
		"latestMore": view == "all" && cache != nil && len(cache.Items) > 5, "feedCount": len(feedSources), "linkCount": total,
		"showLinks": view != "kept" && view != "latest",
	}
}

// linksSummary is the pockets row's fact: "67 links · 21 kept".
func linksSummary(reads []Read) string {
	b, _ := os.ReadFile(cheatsheetFile)
	n := 0
	for _, s := range parseCheatsheet(string(b)) {
		n += len(s.Links)
	}
	return fmt.Sprintf("%d links · %d kept", n, len(reads))
}

func registerLinks(mux *http.ServeMux, render func(http.ResponseWriter, string, map[string]any)) {
	mux.HandleFunc("/pockets/links/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pockets/links/" {
			http.NotFound(w, r)
			return
		}
		cache, err := loadFeedCache()
		if err != nil {
			cache = nil
		}
		render(w, "LinksPage", buildLinksData(siteReads, cache, r.URL.Query()))
	})
}

// writeLinksPage puts /pockets/links/ in dist/ (urls.txt, sitemap, check.sh).
func writeLinksPage(engine *htmlc.Engine, distDir string) error {
	html, err := engine.RenderPageString("LinksPage", buildLinksData(siteReads, nil, url.Values{}))
	if err != nil {
		return err
	}
	out := filepath.Join(distDir, "pockets", "links")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "index.html"), []byte(withDoctype(html)), 0o644)
}
