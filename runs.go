package main

// /archives/runs/: the loops I run, one page each. data/runs/<slug>.json is made by
// scripts/runs-import.py from an OpenTracks recording: the loop (closed, so it has
// no start and no finish), its distance, and the streets, parks and sea around it
// from OpenStreetMap as ready-made SVG paths. Nothing here reads times or raw GPS:
// the raw tracks stay off git, and the map is drawn here, so readers' browsers load
// nothing from another site.

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const runsDir = "data/runs"

type runLabel struct {
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type runHighlight struct {
	Name string  `json:"name"`
	Note string  `json:"note"`
	Wiki string  `json:"wiki"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type run struct {
	Slug       string              `json:"-"`
	Title      string              `json:"title"`
	Place      string              `json:"place"`
	Order      int                 `json:"order"`
	Km         float64             `json:"km"`
	Note       string              `json:"note"`   // a line under the distance (e.g. the recording stopped)
	Missed     string              `json:"missed"` // a guessed stretch the recording missed, drawn dashed
	Width      int                 `json:"width"`
	Height     int                 `json:"height"`
	Layers     map[string][]string `json:"layers"`
	Route      string              `json:"route"`
	Shape      string              `json:"shape"`
	Labels     []runLabel          `json:"labels"`
	Highlights []runHighlight      `json:"highlights"`
	mapSVG     string
	shapeSVG   string
}

type runShelf struct {
	Runs   []*run
	BySlug map[string]*run
	Whole  *runsMap // every street covered so far (data/runs-map.json); nil until made
}

// runsMap is data/runs-map.json, made by scripts/runs-map.py from every loop.
type runsMap struct {
	Width    int                 `json:"width"`
	Height   int                 `json:"height"`
	Layers   map[string][]string `json:"layers"`
	Covered  []string            `json:"covered"`
	Trails   []string            `json:"trails"`
	Labels   []runLabel          `json:"labels"`
	Loops    int                 `json:"loops"`
	StreetKm float64             `json:"street_km"`
	svg      string
}

const runsMapFile = "data/runs-map.json"

func loadRunsMap(path string) (*runsMap, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m := &runsMap{}
	if err := json.Unmarshal(raw, m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	all := append(append([]string{}, m.Covered...), m.Trails...)
	for _, l := range m.Layers {
		all = append(all, l...)
	}
	for _, p := range all {
		if !runPathRe.MatchString(p) {
			return nil, fmt.Errorf("%s: a path holds something other than numbers", path)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="run-map" viewBox="0 0 %d %d" role="img" aria-label="%s">`, m.Width, m.Height,
		html.EscapeString(fmt.Sprintf("Every street covered by %s, %.1f km of streets, on a map of Tallinn", runCountLabel(m.Loops), m.StreetKm)))
	for _, k := range runLayerOrder {
		if len(m.Layers[k]) == 0 {
			continue
		}
		fmt.Fprintf(&b, `<g class="m-%s">`, k)
		for _, d := range m.Layers[k] {
			fmt.Fprintf(&b, `<path d="%s"/>`, d)
		}
		b.WriteString(`</g>`)
	}
	for _, l := range m.Labels {
		fmt.Fprintf(&b, `<text class="m-label" x="%.0f" y="%.0f">%s</text>`, l.X, l.Y, html.EscapeString(l.Name))
	}
	b.WriteString(`<g class="m-trail">`)
	for _, d := range m.Trails {
		fmt.Fprintf(&b, `<path d="%s"/>`, d)
	}
	b.WriteString(`</g><g class="m-covered">`)
	for _, d := range m.Covered {
		fmt.Fprintf(&b, `<path d="%s"/>`, d)
	}
	b.WriteString(`</g></svg>`)
	m.svg = b.String()
	return m, nil
}

// layers are drawn bottom to top
var runLayerOrder = []string{"sea", "park", "beach", "rail", "path", "street", "road", "main"}

// an SVG path from the importer is only numbers and M/L/Z
var runPathRe = regexp.MustCompile(`^[MLZ0-9., -]*$`)
var runSlugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// loadRuns reads data/runs/*.json; no folder just means no runs yet.
func loadRuns(dir string) (*runShelf, error) {
	s := &runShelf{BySlug: map[string]*run{}}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return s, err
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return s, err
		}
		r := &run{}
		if err := json.Unmarshal(raw, r); err != nil {
			return s, fmt.Errorf("%s: %w", f, err)
		}
		r.Slug = strings.TrimSuffix(filepath.Base(f), ".json")
		if !runSlugRe.MatchString(r.Slug) {
			return s, fmt.Errorf("%s: bad file name (lower case, digits, dashes)", f)
		}
		if r.Title == "" || r.Width <= 0 || r.Height <= 0 || r.Route == "" {
			return s, fmt.Errorf("%s: needs title, width, height and route", f)
		}
		paths := append([]string{r.Route, r.Shape, r.Missed}, func() []string {
			var all []string
			for _, l := range r.Layers {
				all = append(all, l...)
			}
			return all
		}()...)
		for _, p := range paths {
			if !runPathRe.MatchString(p) {
				return s, fmt.Errorf("%s: a path holds something other than numbers", f)
			}
		}
		for _, h := range r.Highlights {
			if h.Wiki != "" && !strings.HasPrefix(h.Wiki, "https://") {
				return s, fmt.Errorf("%s: highlight %q: wiki must be an https link", f, h.Name)
			}
		}
		r.mapSVG, r.shapeSVG = r.drawMap(), r.drawShape()
		s.Runs = append(s.Runs, r)
		s.BySlug[r.Slug] = r
	}
	if s.Whole, err = loadRunsMap(filepath.Join(filepath.Dir(dir), filepath.Base(runsMapFile))); err != nil {
		return s, err
	}
	sort.SliceStable(s.Runs, func(i, j int) bool {
		if s.Runs[i].Order != s.Runs[j].Order {
			return s.Runs[i].Order < s.Runs[j].Order
		}
		return s.Runs[i].Title < s.Runs[j].Title
	})
	return s, nil
}

func (lib *library) runShelf() *runShelf {
	if lib.Runs == nil {
		lib.Runs = &runShelf{BySlug: map[string]*run{}}
	}
	return lib.Runs
}

func (r *run) path() string  { return "/archives/runs/" + r.Slug + "/" }
func (r *run) km() string    { return fmt.Sprintf("%.1f", r.Km) }
func (r *run) label() string { return r.Title + ", " + r.km() + " km" }

func (r *run) drawMap() string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="run-map" viewBox="0 0 %d %d" role="img" aria-label="%s">`, r.Width, r.Height,
		html.EscapeString(r.label()+", drawn on a map of "+r.placeName()))
	for _, k := range runLayerOrder {
		if len(r.Layers[k]) == 0 {
			continue
		}
		fmt.Fprintf(&b, `<g class="m-%s">`, k)
		for _, d := range r.Layers[k] {
			fmt.Fprintf(&b, `<path d="%s"/>`, d)
		}
		b.WriteString(`</g>`)
	}
	for _, l := range r.Labels {
		fmt.Fprintf(&b, `<text class="m-label" x="%.0f" y="%.0f">%s</text>`, l.X, l.Y, html.EscapeString(l.Name))
	}
	if r.Missed != "" {
		fmt.Fprintf(&b, `<path class="m-missed" d="%s"/>`, r.Missed)
	}
	fmt.Fprintf(&b, `<path class="m-route" d="%s"/>`, r.Route)
	for i, h := range r.Highlights {
		fmt.Fprintf(&b, `<g class="m-stop"><circle cx="%.1f" cy="%.1f" r="14"/><text x="%.1f" y="%.1f">%d</text></g>`, h.X, h.Y, h.X, h.Y+5, i+1)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func (r *run) drawShape() string {
	return fmt.Sprintf(`<svg class="rn-shape" viewBox="0 0 160 160" aria-hidden="true"><path d="%s"/></svg>`, r.Shape)
}

func (r *run) placeName() string {
	if r.Place == "" {
		return "Tallinn"
	}
	return r.Place
}

func (r *run) item() map[string]any {
	return map[string]any{"Href": r.path(), "Title": r.Title, "Km": r.km(), "Shape": r.shapeSVG, "Label": r.label()}
}

func (s *runShelf) totalKm() float64 {
	t := 0.0
	for _, r := range s.Runs {
		t += r.Km
	}
	return t
}

func wholeSVG(s *runShelf) string {
	if s.Whole == nil {
		return ""
	}
	return s.Whole.svg
}

func runCountLabel(n int) string {
	if n == 1 {
		return "1 loop"
	}
	return fmt.Sprintf("%d loops", n)
}

func buildRunsData(lib *library) map[string]any {
	s := lib.runShelf()
	var items []any
	for _, r := range s.Runs {
		items = append(items, r.item())
	}
	return map[string]any{
		"pageTitle": "runs | cptx",
		"canonical": siteURL + "/archives/runs/",
		"runs":      items,
		"empty":     len(items) == 0,
		"stats":     fmt.Sprintf("%s · %.1f km", runCountLabel(len(s.Runs)), s.totalKm()),
		"hasWhole":  s.Whole != nil,
		"whole":     wholeSVG(s),
		"wholeStats": func() string {
			if s.Whole == nil {
				return ""
			}
			return fmt.Sprintf("%.1f km of streets run so far", s.Whole.StreetKm)
		}(),
	}
}

func buildRunData(lib *library, r *run) map[string]any {
	s := lib.runShelf()
	var stops []any
	for i, h := range r.Highlights {
		wl := "wikipedia"
		if h.Wiki != "" && !strings.HasPrefix(h.Wiki, "https://en.") {
			wl = "wikipedia (" + strings.SplitN(strings.TrimPrefix(h.Wiki, "https://"), ".", 2)[0] + ")"
		}
		stops = append(stops, map[string]any{"N": i + 1, "Name": h.Name, "Note": h.Note, "HasNote": h.Note != "",
			"Wiki": h.Wiki, "HasWiki": h.Wiki != "", "WikiLabel": wl})
	}
	var prev, next map[string]any
	for i, x := range s.Runs {
		if x == r {
			if i > 0 {
				prev = s.Runs[i-1].item()
			}
			if i+1 < len(s.Runs) {
				next = s.Runs[i+1].item()
			}
		}
	}
	return map[string]any{
		"pageTitle":   r.Title + " | runs | cptx",
		"description": fmt.Sprintf("%s: a %s km loop in %s, drawn without a start, a finish or times.", r.Title, r.km(), r.placeName()),
		"canonical":   siteURL + r.path(),
		"title":       r.Title,
		"slug":        r.Slug,
		"km":          r.km(),
		"place":       r.placeName(),
		"note":        r.Note,
		"hasNote":     r.Note != "",
		"hasMissed":   r.Missed != "",
		"map":         r.mapSVG,
		"stops":       stops,
		"hasStops":    len(stops) > 0,
		"prev":        prev,
		"next":        next,
		"hasPrev":     prev != nil,
		"hasNext":     next != nil,
	}
}

// runsCard is the archives hub card: count + the first loops' shapes.
func runsCard(lib *library) map[string]any {
	s := lib.runShelf()
	var strip []any
	for i, r := range s.Runs {
		if i == 6 {
			break
		}
		strip = append(strip, r.item())
	}
	return map[string]any{"runsCount": runCountLabel(len(s.Runs)), "hasRuns": len(s.Runs) > 0, "runsStrip": strip}
}

// serveRuns handles everything under /archives/runs/.
func serveRuns(w http.ResponseWriter, r *http.Request, lib *library, render func(http.ResponseWriter, string, map[string]any), notFound http.HandlerFunc) {
	path := r.URL.Path
	if path == "/archives/runs/" {
		render(w, "RunsPage", buildRunsData(lib))
		return
	}
	slug := strings.TrimPrefix(path, "/archives/runs/")
	if !strings.HasSuffix(slug, "/") {
		notFound(w, r)
		return
	}
	x := lib.runShelf().BySlug[strings.TrimSuffix(slug, "/")]
	if x == nil {
		notFound(w, r)
		return
	}
	render(w, "RunPage", buildRunData(lib, x))
}
