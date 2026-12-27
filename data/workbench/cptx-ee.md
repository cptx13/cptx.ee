---
title: cptx.ee
icon: globe
status: running
order: 6
summary: This site: a small Go server, written in Obsidian, published from a chat, every page under 512 KB.
link: https://cptx.ee/
hardware: an exe.dev VM
software: Go, htmlc, goldmark, GitHub Actions, Obsidian, Claude
---
## guide

1. **Write in Obsidian.** On the phone, a note in the vault's quick-drafts inbox, started from a template (croquis, rima, project, café, bedside book). On the computer, a loose draft.
2. **Ask Claude to file it.** "Check inbox" picks up every note marked ready and shows one preview: paths, URLs, first lines, and any typos as questions. The words are never rewritten.
3. **Say yes.** The change goes to a branch on GitHub, where checks build the site, run the tests, compare every URL against the last version and open every page.
4. **Only a green branch reaches main.** A small VM polls GitHub every minute, rebuilds the Go server and swaps it in only if it starts; otherwise the old version stays up.
5. **Check it live.** After each deploy, the same checks confirm the new version is running and open the live pages.

## design

- Plain HTML from Go templates, with a little JavaScript only where it helps: the theme switch, a random post, search.
- System fonts and no web fonts, monochrome on bone or ink: every page stays under 512 KB ([512KB Club](https://512kb.club/), green team).
- One tree menu for everything; dates as day.month.year.

## notes

- The long version: [how this site works](/legaldocs/how-it-works/). Every line of code is on [GitHub](https://github.com/cptx13/cptx.ee).
- Photos live on the server, not in git.
- The books in the [library](/archives/library/) are scanned with [Libib](https://www.libib.com/).
