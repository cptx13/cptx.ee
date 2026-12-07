---
title: "manifesto"
author: cptx
date: 2026-11-29
draft: false
categories: ["manifesto"]
tags: [manifesto]
showTags: false
toc: false
---
Over the last decade, I have accumulated an obscene amount of digital notes. The official count hovers around **3,000**, reflecting only what I consider somewhat readable; the true number remains unknown to me, and yet, they somehow hold some value, they are true mathoms.

A mathom is a term coined by J.R.R. Tolkien to describe an object that Hobbits have no immediate use for but are unwilling to discard. Often considered a trinket or knick-knack, this idea has become integral to my recent efforts concerning my notes and writings.

This site emerged out of necessity and stubbornness. Instead of addressing my hoarding tendencies, I sought various organizational systems from different platforms, however, I became tired of fighting and losing data due to their monopolistic practices.

Since creating this site, I have developed various ways to organize my existing data. Thanks to [Obsidian](https://obsidian.md/) and its philosophy of prioritizing "file over app," I have regained my digital freedom and creative ownership.

---

### the principles

- **file over app**: everything starts as a plain markdown file that I own and can open with anything, today and in twenty years.
- **one source, many shapes**: the same files become pages, a feed, maps and heatmaps, without ever being rewritten for a platform.
- **quiet by design**: no ads, no trackers, no cookies, no accounts. Pages are rendered on the server and read fine without JavaScript.
- **nothing disappears**: old links keep working; removed pages redirect to where their content went.
- **the words are mine**: AI helps me build and run this site, but it does not write here. It can fix a filename, a date or a broken link; every sentence on cptx.ee is written by me. Why, and what it costs, is in [*The apprentice and the brooms*](/croquis/202611291/).

---

### how it works

**Writing.** Everything is written in my [Obsidian](https://obsidian.md/) vault, *Mathom*. Drafts stay there; when a piece is ready, it is copied into the site's repository as markdown, keeping the vault-only notes behind.

**Code.** cptx.ee is a small [Go](https://go.dev/) application, built and maintained with the help of AI ([Claude](https://claude.ai) and the agent on exe.dev); it never writes the texts. [goldmark](https://github.com/yuin/goldmark) turns markdown into HTML, [htmlc](https://github.com/dhamidi/htmlc) renders the templates on the server and [dispatch](https://github.com/dhamidi/dispatch) handles the URLs. The source code and every published text live on [GitHub](https://github.com/cptx13/cptx.ee).

**Publishing.** The site runs on a small [exe.dev](https://exe.dev) virtual machine that checks GitHub every minute. When something new arrives, it builds the site, starts it, checks that it answers, and only then replaces the running version; if anything fails, the previous version stays up. Every change is also tested on GitHub before and after it goes live: the build, that no existing URL breaks, and the live pages.

**Extras.** On every start the server reads all the posts and builds the [addons](/addons/) (the archive map, the cities, the words, the reading list), the [library](/archives/library/), the [vinyl](/archives/vinyl/) crate and the [films](/archives/films/): book data comes from my Libib scans, with covers and details from [Open Library](https://openlibrary.org/) and other public catalogues; record covers come from [MusicBrainz](https://musicbrainz.org/) and the [Cover Art Archive](https://coverartarchive.org/), or are photos of our own copies; film details and posters come from the [Open Movie Database](https://www.omdbapi.com/). The [runs](/archives/runs/) are drawn here too: each loop comes from my own recording, closed so it has no start, no finish and no times, and the streets, parks and sea around it come from [OpenStreetMap](https://www.openstreetmap.org/), fetched once when the run is added. Photos, covers and posters live only on the server, and the recordings of my runs never reach it. A few times a day it also collects the newest posts from the blogs I follow, so your browser never has to. There is an [RSS feed](/index.xml) for the croquis and rimas, and a sitemap for everything else.

---

### the sections

My works are organized and distributed using the following system:

- **[croquis](/categories/croquis/)** are quick, often rough notes made to capture the essence or form of a subject that may lead to more detailed work. Since November 2026, croquis tagged **#retales** are a new chapter: forgotten texts and tales, retold and repurposed like scraps of fabric.

- **[rimas](/rimas/)** are poems. The name is the Spanish word for "rhyme," which I first used for my earlier poems to mark the quality and immediacy of some works.

- **[recuerdos](/categories/recuerdos/)** are daily memories written from 2021 to 2024, a project that began as a naive attempt to document lived experiences but evolved into something far more demanding. What started as voluntary writing gradually transformed into a disciplined obligation, eventually stirring feelings of guilt with each passing day. Over 1,000 entries reflect the tension between the desire to preserve memory and the burden of maintaining the practice.

- **[photos](/photos/)** are collections of photographs from various places and years, served directly from the server.

- **[addons](/addons/)** are my playground, where I try new features that make the blog more immersive: an [archive map](/addons/map/) of every day I wrote, [what I wrote on this day](/addons/today/) in other years, the [cities that light up](/addons/places/) across my posts, the [words](/addons/words/) I keep coming back to, the [articles I kept](/addons/reads/) from other people next to the latest from the blogs I follow, and the [readers](/addons/readers/) who come by.

- **[pockets](/pockets/)** comprise my daily resources, everything I would carry around if I could.
  - **[bedsidetable](/pockets/bedsidetable/)**: Some books I have enjoyed recently.
  - **[cheatsheet](/pockets/cheatsheet/)**: Some links I like to have at hand.
  - **[workbench](/pockets/workbench/)**: My projects, each with a guide to how it is put together.

- **[archives](/archives/)** are the things we keep: mathoms of a more physical kind.
  - **[written by me](/archives/written-by-me/)**: published books—manuscripts that have been formatted, reviewed, and are considered complete.
  - **[library](/archives/library/)**: some of the books Merzeede and I own, shown as covers or spines and shelved by genre, colour, author, decade, language or size. Not all of them have been scanned yet.
  - **[vinyl](/archives/vinyl/)**: some of our records, by cover, sorted by genre, artist, decade or colour, with links to listen to each one.
  - **[films](/archives/films/)**: some of our films on DVD and Blu-ray, by poster, sorted by genre, title, director, decade or colour, with links to read about each one and find where to watch it.
  - **[runs](/archives/runs/)**: the loops I run, drawn as closed circuits with no start, no finish and no times, on a map of the streets around them, with the places I pass on the way, and one map that puts every loop together to show each street I have run so far. They are the logbook of an art project: [running every street in Tallinn](/pockets/workbench/every-street/). CDs are next.

- **[newsletter](/newsletter/)** is a weekly issue by email, in English and Spanish: what changed here, what I wrote, what I wrote on the same days in earlier years, and what I have been reading, listening to and watching. Every issue is kept on the [kiosk](/newsletter/kiosk/).
