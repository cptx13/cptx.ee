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

## Repository map

| Path | What lives there |
|---|---|
| `content/` | Posts (`posts/croquis` holds croquis and rimas, told apart by `categories`; `posts/recuerdos`), pockets (bedsidetable, cheatsheet), manifesto, legal docs, newsletter issues |
| `pages/`, `components/` | Page templates (`.vue`, rendered on the server) |
| `static/` | CSS, small JS files, icons and the 512KB Club badge (no web fonts) |
| `data/library/` | The library: Libib export, shelves, overrides, generated `books.json`; the vinyl list `vinyl.csv` and generated `vinyl.json`; the film list `films.csv` and generated `films.json` |
| `data/runs/` | One JSON file per run: title, distance, the loop and its map as SVG paths, the places along the way (made by `scripts/runs-import.py`) |
| `data/reads.tsv` | Articles I kept (title, author, link only), shown on `/pockets/links/` |
| `data/runs-map.json` | The "every street so far" map: street stretches covered by the loops |
| `data/places.tsv`, `data/countries.tsv`, `data/land-*.txt` | City lights and the readers' country map |
| `data/cafes/` | One markdown file per café of Café con C (`_template.md` shows the fields) |
| `data/workbench/` | One markdown file per project: hardware, software, guide, notes |
| `main.go` | Startup and routes |
| `content.go` | Markdown loading, frontmatter, post IDs and URLs |
| `site_extras.go` | Headers, compression, RSS, sitemap, `/healthz`, redirects |
| `build.go` | Static build into `dist/` |
| `addons.go`, `places.go`, `words.go` | On this day, the map of every post, city lights, the words I use most |
| `bedside.go` | Books on the bedside table linked to their library pages |
| `library.go` | Archives and library pages |
| `vinyl.go` | The vinyl crate (`/archives/vinyl/`): records, square covers, listen links |
| `films.go` | The film shelf (`/archives/films/`): films, posters, where-to-watch links |
| `runs.go` | The runs (`/archives/runs/`): the loops, their maps and the places along the way |
| `stats.go`, `geo.go`, `cloudnets.go` | Readers' counters: people's visits, countries and readers vs machines, without cookies or timers; visits from cloud networks count as machines (`/addons/readers/`) |
| `newsletter.go` | Newsletter page, issues (`/newsletter/<n>/`, Spanish `/newsletter/<n>/es/`), kiosk covers |
| `search.go` | Site-wide search (`/search/`) |
| `legal.go` | `/legaldocs/` (privacy — including the newsletter —, cookies, how the site works) |
| `feeds.go`, `reads.go` | The feed reader for the blogs I follow, and the kept articles |
| `workbench.go` | `/pockets/workbench/` and one guide page per project |
| `projects.go` | `/projects/` (featured, builds, sites) and `/projects/cafe-con-c/` |
| `links.go` | `/pockets/links/`: the cheatsheet links, kept articles and the latest from the feeds |
| `photos.go`, `pockets_photos.go` | Photos, pockets |
| `scripts/` | `check.sh`, URL snapshot (`urls.sh`), live smoke test, link check, Lighthouse; importers for the library, vinyl, films and runs; newsletter draft/send; `readers-drop-country.py` to take a scraper burst out of past days |
| `*.service`, `*.timer`, `deploy.sh` | How the VM runs and deploys the site |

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

Deployment details are in [DEPLOYMENT.md](DEPLOYMENT.md).

## 512KB Club

cptx.ee is a member of the [512KB Club](https://512kb.club/), a list of sites whose homepage, with everything it loads, weighs less than 512 KB uncompressed. The aim is to keep bringing it down.

| When | Homepage weight | Team |
|---|---|---|
| Joined, 30.11.2026 | 351.72 KB | blue (under 512 KB) |
| 12.12.2026, after the redesign | 81.12 KB | green range (under 100 KB) |

The redesign removed the web fonts and the full list of posts from the homepage. The current weight, measured again at every deploy, is on the [512KB Club project page](https://cptx.ee/pockets/workbench/512kb-club/).

## Security

Please report security problems privately; see [SECURITY.md](SECURITY.md).

## Credits

The move from Hugo to Go and htmlc was started by [Dario Hamidi](https://github.com/dhamidi), who also wrote htmlc and dispatch. Book data comes from [Open Library](https://openlibrary.org) and Google Books; record data from [MusicBrainz](https://musicbrainz.org), [Wikidata](https://www.wikidata.org) and the [Cover Art Archive](https://coverartarchive.org); film data from [OMDb](https://www.omdbapi.com); maps from [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors; countries from [DB-IP](https://db-ip.com) Lite.

All writing and photographs © cptx. Please ask before reusing them.
