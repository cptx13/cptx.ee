// Projects: /projects/ — every project in one list (the workbench guides plus
// series such as Café con C), and /projects/cafe-con-c/ — Carlos's favourite
// cafés on the Gio scale. Café source: data/cafes/*.md (one file per café;
// files starting with "_" are templates and are never shown).

package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/dhamidi/htmlc"
)

const cafesDir = "data/cafes"

// Cafe is one place on the Café con C page.
type Cafe struct {
	Slug, Name, City, Address, Visited, Price, Info, Map string
	C, P, T, X                                           int
	Draft                                                bool
	Body                                                 string // rendered HTML, Carlos's words
}

var siteCafes []Cafe

func loadCafes(dir string, withDrafts bool) ([]Cafe, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var out []Cafe
	for _, f := range files {
		base := filepath.Base(f)
		if strings.HasPrefix(base, "_") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		fm, body := parseFrontmatter(string(b))
		c := Cafe{
			Slug: strings.TrimSuffix(base, ".md"), Name: fm["name"], City: fm["city"], Address: fm["address"],
			Visited: fm["visited"], Price: fm["price"], Info: fm["info"], Map: fm["map"],
			Draft: fm["draft"] == "true", Body: strings.TrimSpace(renderMarkdown(body)),
		}
		if c.Name == "" || c.City == "" {
			return nil, fmt.Errorf("%s: needs name: and city:", f)
		}
		for _, s := range []struct {
			key string
			dst *int
		}{{"c", &c.C}, {"p", &c.P}, {"t", &c.T}, {"x", &c.X}} {
			n, err := strconv.Atoi(strings.TrimSpace(fm[s.key]))
			if err != nil || n < 1 || n > 4 {
				return nil, fmt.Errorf("%s: %s: must be 1, 2, 3 or 4 (the Gio scale)", f, s.key)
			}
			*s.dst = n
		}
		if c.Draft && !withDrafts {
			continue
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Visited > out[j].Visited })
	return out, nil
}

var cafeSorts = []struct{ Key, Label string }{
	{"visited", "visited"}, {"c", "C"}, {"p", "P"}, {"t", "T"}, {"x", "X"}, {"city", "city"}, {"name", "name"},
}

func cafeScore(c Cafe, k string) int {
	switch k {
	case "c":
		return c.C
	case "p":
		return c.P
	case "t":
		return c.T
	}
	return c.X
}

// dots draws a score as four characters: ●●●○.
func dots(n int) string {
	return strings.Repeat("●", n) + strings.Repeat("○", 4-n)
}

func cafeCard(c Cafe) map[string]any {
	mapURL := c.Map
	if mapURL == "" {
		q := strings.TrimSpace(c.Name + ", " + c.Address + ", " + c.City)
		mapURL = "https://www.openstreetmap.org/search?query=" + url.QueryEscape(q)
	}
	where := c.City
	if c.Address != "" {
		where = c.Address + " · " + c.City
	}
	names := map[string]string{"C": "calidad", "P": "precio", "T": "temática", "X": "xclusividad"}
	var scores []any
	for _, s := range []struct {
		L string
		N int
	}{{"C", c.C}, {"P", c.P}, {"T", c.T}, {"X", c.X}} {
		scores = append(scores, map[string]any{
			"Letter": s.L, "Dots": dots(s.N), "Label": names[s.L] + " " + strconv.Itoa(s.N) + " of 4",
		})
	}
	return map[string]any{
		"Slug": c.Slug, "Name": c.Name, "Where": where, "Map": mapURL, "Visited": c.Visited,
		"Price": c.Price, "HasPrice": c.Price != "", "Info": c.Info, "HasInfo": c.Info != "",
		"Body": c.Body, "HasBody": c.Body != "", "Scores": scores, "Draft": c.Draft,
	}
}

func buildCafeData(cs []Cafe, sortKey string) map[string]any {
	list := append([]Cafe(nil), cs...)
	switch sortKey {
	case "c", "p", "t", "x":
		sort.SliceStable(list, func(i, j int) bool { return cafeScore(list[i], sortKey) > cafeScore(list[j], sortKey) })
	case "city":
		sort.SliceStable(list, func(i, j int) bool { return list[i].City < list[j].City })
	case "name":
		sort.SliceStable(list, func(i, j int) bool { return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name) })
	default:
		sortKey = "visited"
	}
	var cards, sorts []any
	for _, c := range list {
		cards = append(cards, cafeCard(c))
	}
	for _, s := range cafeSorts {
		href := "/projects/cafe-con-c/"
		if s.Key != "visited" {
			href += "?sort=" + s.Key
		}
		sorts = append(sorts, map[string]any{"Label": s.Label, "Href": href, "Active": s.Key == sortKey})
	}
	return map[string]any{"cafes": cards, "count": len(list), "hasCafes": len(list) > 0, "sorts": sorts}
}

// buildProjectsData is /projects/: Café con C first, then the workbench guides.
func buildProjectsData(ps []Project, cs []Cafe) map[string]any {
	meta := "series"
	if len(cs) > 0 {
		meta = strconv.Itoa(len(cs)) + " cafés"
		if len(cs) == 1 {
			meta = "1 café"
		}
	}
	rows := []any{map[string]any{"Title": "café con c", "Href": "/projects/cafe-con-c/", "Meta": meta}}
	for _, p := range ps {
		rows = append(rows, map[string]any{"Title": p.Title, "Href": "/pockets/workbench/" + p.Slug + "/", "Meta": workbenchStatus[p.Status]})
	}
	return map[string]any{"projects": rows}
}

func registerProjects(mux *http.ServeMux, render func(http.ResponseWriter, string, map[string]any), notFound http.HandlerFunc) {
	mux.HandleFunc("/projects/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/projects/":
			render(w, "ProjectsPage", buildProjectsData(siteProjects, siteCafes))
		case "/projects/cafe-con-c/":
			render(w, "CafePage", buildCafeData(siteCafes, r.URL.Query().Get("sort")))
		default:
			notFound(w, r)
		}
	})
}

// writeProjectsPages puts /projects/ and /projects/cafe-con-c/ in dist/ (urls.txt, sitemap, check.sh).
func writeProjectsPages(engine *htmlc.Engine, distDir string) error {
	for dir, page := range map[string]struct {
		comp string
		data map[string]any
	}{
		"projects":            {"ProjectsPage", buildProjectsData(siteProjects, siteCafes)},
		"projects/cafe-con-c": {"CafePage", buildCafeData(siteCafes, "")},
	} {
		html, err := engine.RenderPageString(page.comp, page.data)
		if err != nil {
			return fmt.Errorf("%s: %w", page.comp, err)
		}
		out := filepath.Join(distDir, filepath.FromSlash(dir))
		if err := os.MkdirAll(out, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(withDoctype(html)), 0o644); err != nil {
			return err
		}
	}
	return nil
}
