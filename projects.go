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
	Slug, Number, Name, City, Country, Address, Date, Price, Info, Map string
	C, P, T, X                                                         int
	Draft                                                              bool
	Body                                                               string // rendered HTML, Carlos's words
}

var siteCafes []Cafe

// cafeNext are the places waiting for their review (Carlos, 2026-12-12).
var cafeNext = []string{"Rocket Bean", "Rohe", "Nihe", "Pulla", "Värav", "T-35", "Kopli Köök", "Karjase Sai", "Fika",
	"F-Hoone", "Fotografiska", "Patarein Pagar", "Piko", "Colab", "Röst", "Caffeine Reval", "Kokomo", "Read Raamatupood"}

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
			Slug: strings.TrimSuffix(base, ".md"), Number: fm["number"], Name: fm["name"], City: fm["city"], Country: fm["country"], Address: fm["address"],
			Date: fm["date"], Price: fm["price"], Info: fm["info"], Map: fm["map"],
			Draft: fm["draft"] == "true", Body: strings.TrimSpace(renderMarkdown(body)),
		}
		if c.Name == "" || len(c.Date) != 10 || c.City == "" || c.Country == "" {
			return nil, fmt.Errorf("%s: needs name:, date: (YYYY-MM-DD), city: and country:", f)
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
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date > out[j].Date })
	return out, nil
}

var cafeSorts = []struct{ Key, Label string }{
	{"score", "total"}, {"c", "C"}, {"p", "P"}, {"t", "T"}, {"x", "X"},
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

// cptxAvg is the CPTX mark: the average of the four letters, as in the original reviews.
func cptxAvg(c Cafe) string {
	return strconv.FormatFloat(float64(c.C+c.P+c.T+c.X)/4, 'f', 2, 64)
}

// dmy turns 2022-02-16 into 16.02.2022 (day, month, year).
func dmy(iso string) string {
	if len(iso) != 10 {
		return iso
	}
	return iso[8:10] + "." + iso[5:7] + "." + iso[0:4]
}

// dots draws a score as four characters: ●●●○.
func dots(n int) string {
	return strings.Repeat("●", n) + strings.Repeat("○", 4-n)
}

func cafeCard(c Cafe) map[string]any {
	mapURL := c.Map
	if mapURL == "" {
		q := strings.TrimSpace(c.Name + ", " + c.Address + ", " + c.City + ", " + c.Country)
		mapURL = "https://www.openstreetmap.org/search?query=" + url.QueryEscape(q)
	}
	where := c.City + ", " + c.Country
	if c.Address != "" {
		where = c.Address + " · " + where
	}
	names := map[string]string{"C": "calidad", "P": "precio", "T": "temática", "X": "xclusividad"}
	var scores []any
	for _, s := range []struct {
		L string
		N int
	}{{"C", c.C}, {"P", c.P}, {"T", c.T}, {"X", c.X}} {
		var beans []any
		for i := 1; i <= 4; i++ {
			cls := "bean"
			if i > s.N {
				cls = "bean off"
			}
			beans = append(beans, map[string]any{"Class": cls})
		}
		scores = append(scores, map[string]any{
			"Letter": s.L, "Name": names[s.L], "N": s.N, "Beans": beans, "Label": names[s.L] + " " + strconv.Itoa(s.N) + " of 4",
		})
	}
	return map[string]any{
		"Slug": c.Slug, "Number": c.Number, "Name": c.Name, "Where": where, "HasWhere": where != "", "Map": mapURL,
		"Date": dmy(c.Date), "CPTX": cptxAvg(c),
		"Price": c.Price, "HasPrice": c.Price != "", "Info": c.Info, "HasInfo": c.Info != "",
		"Body": c.Body, "HasBody": c.Body != "", "Scores": scores, "Draft": c.Draft,
	}
}

func buildCafeData(cs []Cafe, sortKey string) map[string]any {
	list := append([]Cafe(nil), cs...)
	switch sortKey {
	case "", "score":
		sortKey = "score"
		sort.SliceStable(list, func(i, j int) bool {
			return list[i].C+list[i].P+list[i].T+list[i].X > list[j].C+list[j].P+list[j].T+list[j].X
		})
	case "c", "p", "t", "x":
		sort.SliceStable(list, func(i, j int) bool { return cafeScore(list[i], sortKey) > cafeScore(list[j], sortKey) })
	default:
		sortKey = "score"
		sort.SliceStable(list, func(i, j int) bool {
			return list[i].C+list[i].P+list[i].T+list[i].X > list[j].C+list[j].P+list[j].T+list[j].X
		})
	}
	var cards, sorts []any
	rank, prev := 0, -1
	for i, c := range list {
		card := cafeCard(c)
		{
			v := c.C + c.P + c.T + c.X
			if sortKey != "score" {
				v = cafeScore(c, sortKey)
			}
			if v != prev {
				rank, prev = i+1, v
			}
			card["Rank"] = "#" + strconv.Itoa(rank)
		}
		cards = append(cards, card)
	}
	for _, s := range cafeSorts {
		href := "/projects/cafe-con-c/"
		if s.Key != "score" {
			href += "?sort=" + s.Key
		}
		sorts = append(sorts, map[string]any{"Label": s.Label, "Href": href, "Active": s.Key == sortKey})
	}
	cities := map[string]bool{}
	for _, c := range list {
		if c.City != "" {
			cities[c.City] = true
		}
	}
	var next []any
	for _, n := range cafeNext {
		next = append(next, n)
	}
	return map[string]any{"cafes": cards, "count": len(list), "hasCafes": len(list) > 0, "sorts": sorts, "cityCount": len(cities), "next": next}
}

// projectKinds sorts the workbench projects into the categories of /projects/.
var projectKinds = map[string]string{
	"every-street": "featured",
	"cptx-ee":      "sites", "512kb-club": "sites", "notai-ee": "sites", "templat-ee": "sites",
}

var projectCategories = []struct{ Slug, Title string }{{"builds", "builds"}, {"sites", "sites"}}

func projectKind(p Project) string {
	if k, ok := projectKinds[p.Slug]; ok {
		return k
	}
	return "builds"
}

func projectRow(p Project) map[string]any {
	return map[string]any{"Title": p.Title, "Href": "/pockets/workbench/" + p.Slug + "/", "Meta": workbenchStatus[p.Status], "Summary": p.Summary}
}

// buildProjectsData is /projects/: the big ones as cards, then every build and
// site as a row under its category, so every project is one click away.
func buildProjectsData(ps []Project, cs []Cafe) map[string]any {
	featured := []any{map[string]any{"Title": "café con c", "Href": "/projects/cafe-con-c/", "Status": "running", "StatusLabel": "running",
		"Meta": strconv.Itoa(len(cs)) + " cafés", "Summary": "My favourite cafés, on the Gio scale: C · P · T · X."}}
	groups := map[string][]any{}
	for _, p := range ps {
		row := projectRow(p)
		row["Status"] = p.Status
		row["StatusLabel"] = workbenchStatus[p.Status]
		k := projectKind(p)
		if k == "featured" {
			row["Meta"] = "guide"
			featured = append(featured, row)
			continue
		}
		groups[k] = append(groups[k], row)
	}
	var cats []any
	for _, c := range projectCategories {
		cats = append(cats, map[string]any{"Title": c.Title, "Href": "/projects/" + c.Slug + "/",
			"Meta": strconv.Itoa(len(groups[c.Slug])) + " projects", "Projects": groups[c.Slug]})
	}
	return map[string]any{"featured": featured, "categories": cats}
}

func buildCategoryData(ps []Project, slug, title string) map[string]any {
	var rows []any
	for _, p := range ps {
		if projectKind(p) == slug {
			rows = append(rows, projectRow(p))
		}
	}
	return map[string]any{"title": title, "projects": rows}
}

func registerProjects(mux *http.ServeMux, render func(http.ResponseWriter, string, map[string]any), notFound http.HandlerFunc) {
	mux.HandleFunc("/projects/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/projects/":
			render(w, "ProjectsPage", buildProjectsData(siteProjects, siteCafes))
		case "/projects/cafe-con-c/":
			render(w, "CafePage", buildCafeData(siteCafes, r.URL.Query().Get("sort")))
		default:
			for _, c := range projectCategories {
				if r.URL.Path == "/projects/"+c.Slug+"/" {
					render(w, "ProjectCategoryPage", buildCategoryData(siteProjects, c.Slug, c.Title))
					return
				}
			}
			notFound(w, r)
		}
	})
}

// writeProjectsPages puts /projects/ and /projects/cafe-con-c/ in dist/ (urls.txt, sitemap, check.sh).
func writeProjectsPages(engine *htmlc.Engine, distDir string) error {
	type page struct {
		comp string
		data map[string]any
	}
	pages := map[string]page{
		"projects":            {"ProjectsPage", buildProjectsData(siteProjects, siteCafes)},
		"projects/cafe-con-c": {"CafePage", buildCafeData(siteCafes, "")},
	}
	for _, c := range projectCategories {
		pages["projects/"+c.Slug] = page{"ProjectCategoryPage", buildCategoryData(siteProjects, c.Slug, c.Title)}
	}
	for dir, page := range pages {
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
