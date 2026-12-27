# cptx.ee

[![check](https://github.com/cptx13/cptx.ee/actions/workflows/check.yml/badge.svg)](https://github.com/cptx13/cptx.ee/actions/workflows/check.yml)

The source of **[cptx.ee](https://cptx.ee)**, a personal site of short prose, poems, daily memories and photos, with the books, records and films on our shelves, the loops I run and a few projects.

> Over the last decade, I have accumulated an obscene amount of digital notes. The official count hovers around **3,000**, reflecting only what I consider somewhat readable; the true number remains unknown to me, and yet, they somehow hold some value, they are true mathoms.

Read the rest in the **[manifesto](https://cptx.ee/manifesto/)**.

## What's on the site

| Section | What it is |
|---|---|
| [writing](https://cptx.ee/writing/) | Every post in one list: [croquis](https://cptx.ee/categories/croquis/) (short prose), [rimas](https://cptx.ee/rimas/) (poems) and [recuerdos](https://cptx.ee/categories/recuerdos/) (daily memories, 2021–2024, a closed series of 1,000+ entries) |
| [archives](https://cptx.ee/archives/) | The books I wrote, a library of the books Merzeede and I own, our vinyl records, our films, the photos, and the loops I run, drawn on maps of Tallinn |
| [pockets](https://cptx.ee/pockets/) | Things I carry around: books I'm reading, [links](https://cptx.ee/pockets/links/) (with the articles I kept and the latest from the blogs I follow), and other ways into the writing: on this day, a map of every post, the words I use most, city lights and readers |
| [projects](https://cptx.ee/projects/) | [Café con C](https://cptx.ee/projects/cafe-con-c/), every street in Tallinn, and the builds and sites, each with a guide |
| [newsletter](https://cptx.ee/newsletter/) | A weekly issue by email, in English and Spanish; every issue is kept on the [kiosk](https://cptx.ee/newsletter/kiosk/) |

New croquis and rimas are also published as an [RSS feed](https://cptx.ee/index.xml), and the site can be searched at [/search](https://cptx.ee/search/).

## How it works

A small Go server renders markdown into HTML pages. No JavaScript framework, no database, no trackers and no web fonts (system font stacks only); the few scripts are small, plain JavaScript, and every page works without them. The homepage is kept light on purpose: see [512KB Club](#512kb-club). The site counts its own readers (daily totals only, no cookies): see [readers](https://cptx.ee/addons/readers/).

- **Stack:** Go, [htmlc](https://github.com/dhamidi/htmlc) (server-side `.vue` templates), [dispatch](https://github.com/dhamidi/dispatch) (routing), [goldmark](https://github.com/yuin/goldmark) (markdown) and [gofeed](https://github.com/mmcdole/gofeed) (reads the blogs I follow for [links](https://cptx.ee/pockets/links/)).
- **Writing** happens in an [Obsidian](https://obsidian.md/) vault; published pieces are copied here as markdown under `content/`.
- **AI:** the code and the machinery are built and maintained with the help of AI ([Claude](https://claude.ai) and the agent on exe.dev). The texts are not: AI may fix frontmatter, filenames and links, never the writing. See [*The apprentice and the brooms*](https://cptx.ee/croquis/202611291/).
- **Hosting:** an [exe.dev](https://exe.dev) VM checks this repository every minute. When `main` moves, it builds the new version, swaps it in only if it starts and answers its health check, and keeps the previous one otherwise.
- **Checks:** every push runs [`scripts/check.sh`](scripts/check.sh) (build, tests, content lint, a snapshot of all ~3,000 URLs so none silently disappear, and a request to every page). On `main`, CI then waits for the live site to report the new commit and smoke-tests it.
- **Photos and book covers** live only on the server, not in git.
- **Runs:** [`scripts/runs-import.py`](scripts/runs-import.py) turns an OpenTracks recording into `data/runs/<slug>.json`: the loop closed on itself (no start, no finish, no times), its distance, and the streets, parks and sea around it from [OpenStreetMap](https://www.openstreetmap.org/copyright), fetched once and stored as SVG paths. The server draws the map from that file, so pages load no map tiles from anyone. The raw recordings stay off git. [`scripts/runs-map.py`](scripts/runs-map.py) puts every loop on one map (`data/runs-map.json`): the streets they have covered, lit in orange, and how many kilometres of street that adds up to.
- **Newsletter:** issues are markdown files too (`content/newsletter/NNN.md`, Spanish `NNN.es.md`), drafted by [`scripts/newsletter-draft.py`](scripts/newsletter-draft.py). Once an issue is live, CI sends it through [Buttondown](https://buttondown.com) as one bilingual email ([`scripts/newsletter-send.py`](scripts/newsletter-send.py)); Buttondown handles sign-ups, confirmation and unsubscribes. Open and click tracking are off.

```
content/*.md ──► GitHub (main) ──► check ──► VM pulls, builds, swaps ──► https://cptx.ee
                                                                  └──► new issue? ──► Buttondown ──► inboxes
```

## Where things are

```
cptx.ee/
├── content/     the writing: posts, pockets, newsletter issues, legal docs, manifesto
├── data/        lists and collections: library, records, films, runs, cafés, projects, kept articles
├── app/         the Go code that turns content and data into pages, one file per feature
├── templates/   page layouts (.vue): pages/ for whole pages, components/ for shared parts
├── static/      CSS, small JavaScript files, icons
├── scripts/     tools: checks, importers for the collections, newsletter
├── deploy/      how the server runs the site: systemd units and DEPLOYMENT.md
├── .github/     automatic checks on every push
├── main.go      starts the site (everything else is in app/)
├── deploy.sh    run by the server every minute to publish what is on main
├── urls.txt     every public URL, so none disappears by accident
└── go.mod, go.sum, mise.toml   Go version and libraries
```

| To change… | Look in |
|---|---|
| A post, poem or recuerdo | `content/posts/` (`croquis/` holds croquis and rimas, told apart by `categories`; `recuerdos/`) |
| Pockets, manifesto, legal docs, newsletter issues | `content/pockets/`, `content/manifesto.md`, `content/legaldocs/`, `content/newsletter/` |
| Books, records, films | `data/library/` (lists by hand, `*.json` made by the importers in `scripts/`) |
| Runs | `data/runs/` (one file per loop) and `data/runs-map.json` |
| Projects and Café con C | `data/workbench/` (one file per project) and `data/cafes/` (one file per café; `_template.md` shows the fields) |
| Kept articles | `data/reads.tsv` (title, author, link only) |
| How a page looks | `templates/pages/` (one file per page) and `static/css/style.css` |
| The menu and footer | `templates/components/SiteHeader.vue`, `SiteFooter.vue` |
| How a page is put together | `app/` — see below |

### The code in `app/`

| File | What it does |
|---|---|
| `main.go` | Startup and routes |
| `content.go` | Reads the markdown: frontmatter, post IDs and URLs |
| `build.go` | Writes the whole site into `dist/` (used by the checks) |
| `site_extras.go` | Headers, compression, RSS, sitemap, `/healthz`, redirects |
| `library.go`, `vinyl.go`, `films.go`, `runs.go` | The archives: library, records, films, runs |
| `photos.go`, `pockets_photos.go`, `bedside.go` | Photos, pockets, the bedside table |
| `links.go`, `feeds.go`, `reads.go` | The links pocket: links, the blogs' feeds, kept articles |
| `projects.go`, `workbench.go` | Projects, Café con C, the guide page of each project |
| `addons.go`, `places.go`, `words.go` | On this day, the map of every post, city lights, the words I use most |
| `stats.go`, `geo.go`, `cloudnets.go` | Readers' counters, without cookies or timers |
| `newsletter.go` | The newsletter page, issues and kiosk |
| `search.go` | Search (`/search/`) |
| `legal.go` | Legal docs (`/legaldocs/`) |
| `weight.go` | Weighs the homepage for the 512KB Club |
| `*_test.go` | Tests, run on every push |

## Posts and URLs

A post is a markdown file with a small frontmatter block:

```yaml
---
title: "Título"
author: cptx
date: 2026-11-15
draft: false
categories: ["croquis"]   # or ["rimas"] for a poem
showTags: true
---
```

Croquis, rimas and recuerdos get URLs like `/croquis/202611151/`: the date plus the post's position among same-day posts, ordered by filename. Adding `id: 202611151` pins that number, so a post keeps its URL if its date or filename changes. Old `/posts/<section>/<slug>/` addresses redirect to the new ones, and the poems' former `/croquis/<id>/` addresses redirect to `/rimas/<id>/`.

How the server deploys the site is in [deploy/DEPLOYMENT.md](deploy/DEPLOYMENT.md).

## 512KB Club

cptx.ee is a member of the [512KB Club](https://512kb.club/), a list of sites whose homepage, with everything it loads, weighs less than 512 KB uncompressed. The aim is to keep bringing it down.

| When | Homepage weight | Team |
|---|---|---|
| Joined, 30.11.2026 | 351.72 KB | blue (under 512 KB) |
| 12.12.2026, after the redesign | 81.12 KB | green range (under 100 KB) |
| Listed green, December 2026 | 98.22 KB (the club's count, with the favicons) | green (under 100 KB) |

The redesign removed the web fonts and the full list of posts from the homepage. The current weight, measured again at every deploy, is on the [512KB Club project page](https://cptx.ee/pockets/workbench/512kb-club/).

## Security

Please report security problems privately; see [SECURITY.md](SECURITY.md).

## Credits

The move from Hugo to Go and htmlc was started by [Dario Hamidi](https://github.com/dhamidi), who also wrote htmlc and dispatch. Book data comes from [Open Library](https://openlibrary.org) and Google Books; record data from [MusicBrainz](https://musicbrainz.org), [Wikidata](https://www.wikidata.org) and the [Cover Art Archive](https://coverartarchive.org); film data from [OMDb](https://www.omdbapi.com); maps from [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors; countries from [DB-IP](https://db-ip.com) Lite.

All writing and photographs © cptx. Please ask before reusing them.
