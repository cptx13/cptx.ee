# AGENTS.md

## Project overview

cptx.ee is a Go web server that serves a static site built from markdown content using htmlc, dispatch, and goldmark. It listens on port 8080.

## Build

```sh
go build -o cptx.ee .
```

## Deployment

See [DEPLOYMENT.md](DEPLOYMENT.md) for the full deployment setup (systemd user units, SSH host `cptx`, mise for Go toolchain management).

## Code map

| File | What lives there |
|---|---|
| `main.go` | Startup and routes (dispatch matches the path only, via `pathOnly` in `site_extras.go`, so query strings never 404) |
| `content.go` | Markdown loading, frontmatter, post IDs/URLs (`id:` in frontmatter pins a post's URL ID). Poems are `categories: ["rimas"]` inside `content/posts/croquis/`; `isRima` + `/rimas/` live in `site_extras.go` |
| `site_extras.go` | Headers, gzip, RSS, sitemap, `/healthz`, retired URLs |
| `build.go` | Static build into `dist/` |
| `feeds.go` | Feed reader for the blogs in the links (`feedSources`, feed cache, refresh limits) |
| `reads.go` | Kept articles (`data/reads.tsv`) + latest from the feed; `/addons/reads/` (moving to `/pockets/links/`) |
| `workbench.go` + `data/workbench/*.md` | `/pockets/workbench/`: project cards (status: running · tinkering · planned · revamp) and one guide page per project; every file has `hardware:` + `software:` lists and a body with `## guide` then `## notes` (the build fails otherwise) |
| `photos.go`, `pockets_photos.go` | Photo folders, thumbnails, pockets/photos page data |
| `addons.go`, `places.go`, `words.go` | `/addons/` pages |
| `library.go` | `/archives/` and the library |
| `vinyl.go` | `/archives/vinyl/`: records, covers, listen + info links (data from `scripts/vinyl-import.py`) |
| `films.go` | `/archives/films/`: films as 2:3 posters, watch + info links (data from `scripts/films-import.py`, OMDb; key in `~/cptx-data/omdb.key` on the VM, never in git) |
| `runs.go` | `/archives/runs/`: one page per loop, map drawn from `data/runs/<slug>.json` (made by `scripts/runs-import.py` from an OpenTracks KMZ/GPX + OpenStreetMap; raw tracks and `~/cptx-data/runs/private.txt` never in git); the index's "every street so far" map is `data/runs-map.json` from `scripts/runs-map.py` |
| `bedside.go` | Bedside-table books linked to their library pages ("on my bedside table · <month>") |
| `stats.go`, `geo.go`, `cloudnets.go`, `static/js/hello.js` | Readers' counters (people via the `/_hello` beacon on the first tap/wheel/click/key, not scroll; hellos from cloud networks count as machines; no timers; a visit to a post is a read; countries; raw HTML loads shown as "machines"; daily totals in `~/cptx-data/stats/`) and `/addons/readers/` |
| `newsletter.go` + `content/newsletter/` | Newsletter = every email; the weekly ones are issues (`NNN.md` → `/newsletter/<n>/`, Spanish `NNN.es.md` → `/newsletter/<n>/es/`; "issue 01", read-counted, generated cover art) kept on the kiosk `/newsletter/kiosk/`; how it works is the `#newsletter` section of the privacy policy; `scripts/newsletter-draft.py` drafts the weekly issue (en + es); `scripts/newsletter-send.py` (CI job `newsletter`, after deploy-verify) sends each new issue through Buttondown as one bilingual email (repo variable `NEWSLETTER_MODE=send`; `draft` keeps it waiting); `buttondownUser` (`cptx`) in `newsletter.go` opens the sign-up form. Details: DEPLOYMENT.md → Newsletter |
| `projects.go` + `data/cafes/*.md` | `/projects/` (featured, then `/projects/builds/` and `/projects/sites/`; kinds in `projectKinds`) and `/projects/cafe-con-c/` (one file per café: `name, number, date, city` + `c p t x` 1–4, the text below; `_*.md` are templates; `draft: true` shows only with `CAFE_DRAFTS=1`; `cafeNext` = coming up) |
| `links.go` | `/pockets/links/`: cheatsheet links (`content/pockets/cheatsheet.md`), kept articles (`data/reads.tsv`) and the feed, views all · kept · latest |
| `components/SiteHeader.vue` | The menu: a tree of six sections with their pages; random, search and theme buttons. Fonts are system stacks (`--font-mono`, `--font-read` in `style.css`) |
| `search.go` | `/search/?q=`: full text of posts + library, accent-insensitive, server-side |
| `legal.go` + `content/legaldocs/` | `/legaldocs/`: privacy, cookies, how the site works |

Before pushing: `scripts/check.sh` (runs in CI on every push).
