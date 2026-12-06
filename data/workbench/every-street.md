---
title: every street in Tallinn
icon: route
status: running
order: 0
summary: An art project: run every street in Tallinn, one loop at a time, until the loops add up to a drawing of the whole city.
link: https://cptx.ee/archives/runs/
hardware: my phone (GrapheneOS), running shoes, the cptx.ee VM
software: OpenTracks, OpenStreetMap, scripts/runs-import.py, shapely, cptx.ee
---
## guide

1. **Plan a loop** that takes in at least one street I have never run, and starts and ends at the same place.
2. **Record it with OpenTracks** on the phone. Nothing leaves the phone until I export it.
3. **Export the run** as KMZ and keep the file off the site, in `~/cptx-data/runs/tracks/`.
4. **Run the importer** (`scripts/runs-import.py`): it closes the loop, drops the times, fetches the streets, parks and sea around it from OpenStreetMap once, and suggests the places with a Wikipedia article along the way.
5. **Name it and write the notes**: a title, a line for each place, maybe a croquis.
6. **Publish** with a preview and a yes, like any post. The loop appears on [/archives/runs/](/archives/runs/).

## notes

- **The city gives the chapters.** Tallinn has 8 districts (linnaosad) and 84 subdistricts (asumid). Every finished subdistrict closes a chapter with a croquis. The first one under way is Põhja-Tallinn: Kalamaja, Pelgulinn, Karjamaa and the rest.
- **The artwork is the whole city.** Each loop is one drawing; together they become one map of Tallinn where every street I have run lights up, with how much is left. That map is the next thing to build on [/archives/runs/](/archives/runs/).
- **Privacy grows with the project.** A loop has no start and no finish, and the private corners never get highlights. The more streets the map covers, the less any single loop points to my front door.
- **The rules:** every new run adds streets I haven't run; a loop always ends where it started; no times, no paces, no leaderboards. The drawing matters, not the speed.
- **The blog is the excuse:** a new loop means a new map, and a new map means going somewhere I haven't been.
- How the maps are made: [how these maps are made](/archives/runs/) and [how this site works](/legaldocs/how-it-works/).
- Map data © [OpenStreetMap contributors](https://www.openstreetmap.org/copyright).
