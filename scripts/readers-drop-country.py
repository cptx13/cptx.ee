#!/usr/bin/env python3
"""Take one country's people out of the readers' counts for some days (AD-13).

Used once for the cloud scrapers from China on 2026-12-06/07, which faked a
scroll and were counted as people. For each day given:

  - the country leaves `countries`, and its count leaves `visitors`;
  - the same number of visits leaves `visits`: each of those "people" opened at
    least one page. Visits are taken from the busiest pages first, never below 1
    while any other page can still give one, so real readers' single visits
    stay; if that isn't enough, the last ones come off the pages that gave the
    most. Pages that drop to 0 are removed.
  - `raw` is left alone: those loads are machines now (machines = raw - visits).

Stop the server first (it rewrites the files from memory every 5 minutes):

  systemctl --user stop cptx-ee.service
  python3 scripts/readers-drop-country.py ~/cptx-data/stats CN 2026-12-06 2026-12-07
  systemctl --user start cptx-ee.service

Add --dry-run to only print what would change. A copy of each changed month is
kept as YYYY-MM.json.bak-<date>.
"""

import json
import os
import shutil
import sys
import time


def drop(day, cc):
    n = day.get("countries", {}).pop(cc, 0)
    if not n:
        return 0, {}
    day["visitors"] = max(0, day.get("visitors", 0) - n)
    visits = day.setdefault("visits", {})
    left, taken = n, {}
    for floor in (1, 0):
        while left:
            pages = [p for p, v in visits.items() if v > floor]
            if not pages:
                break
            # Last visits go from the pages the scrapers hit most.
            p = max(pages, key=lambda k: (visits[k], k) if floor else (taken.get(k, 0), k))
            visits[p] -= 1
            taken[p] = taken.get(p, 0) + 1
            left -= 1
    for p in [p for p, v in visits.items() if v == 0]:
        del visits[p]
    return n, taken


def main(argv):
    dry = "--dry-run" in argv
    args = [a for a in argv if a != "--dry-run"]
    if len(args) < 3:
        sys.exit(__doc__)
    stats_dir, cc, days = args[0], args[1].upper(), args[2:]
    months = {}
    for d in days:
        months.setdefault(d[:7], []).append(d)
    for month, ds in sorted(months.items()):
        path = os.path.join(stats_dir, month + ".json")
        with open(path) as f:
            data = json.load(f)
        for d in ds:
            if d not in data:
                print(d, "not in", path)
                continue
            n, taken = drop(data[d], cc)
            top = sorted(taken.items(), key=lambda kv: -kv[1])
            print(f"{d}: -{n} {cc} visitors, -{sum(taken.values())} visits {top}")
            print(f"  now {data[d]['visitors']} visitors, {sum(data[d]['visits'].values())} visits")
        if not dry:
            shutil.copy2(path, path + ".bak-" + time.strftime("%Y%m%d%H%M%S"))
            tmp = path + ".tmp"
            with open(tmp, "w") as f:
                json.dump(data, f)
            os.replace(tmp, path)


if __name__ == "__main__":
    main(sys.argv[1:])
