---
title: every street in Tallinn
icon: route
status: running
order: 0
summary: An art project: run every street in Tallinn, one loop at a time, and keep the loops on the blog as drawings.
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

- The rules: every new run must add streets I haven't run; a loop always ends where it started; no times, no paces, no leaderboards. The drawing matters, not the speed.
- The blog is the excuse: a new loop means a new map, and a new map means going somewhere I haven't been.
- How the maps are made: [how these maps are made](/archives/runs/) and [how this site works](/legaldocs/how-it-works/).
- Map data © [OpenStreetMap contributors](https://www.openstreetmap.org/copyright).
