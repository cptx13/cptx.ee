#!/usr/bin/env python3
"""Runs import (archives/runs): one OpenTracks recording -> data/runs/<slug>.json.

    python3 scripts/runs-import.py TRACK.kmz --slug telliskivi --title "Telliskivi and back"

TRACK is an OpenTracks export (KMZ, KML or GPX). The raw track never goes into git:
keep it in ~/cptx-data/runs/tracks/. Needs shapely (pip install shapely).

What it does, in order:
1. Reads every point of the track and measures the distance.
2. Draws the run as a loop: the last point joins the first, so the page shows a
   closed circuit with no start, no finish and no times. Every stored path begins
   at the point farthest from where the recording began. Points are simplified
   (about 3 m) and smoothed; timestamps, speed and heart rate are never read.
3. Fetches the streets, parks, water, sea and rail around the loop from
   OpenStreetMap (Overpass API) once, clips them to the frame, and stores them as
   ready-made SVG paths. The site never asks OpenStreetMap anything; readers'
   browsers load nothing from another site.
   --missed draws a guess at a stretch the recording missed (dashed, in another
   colour, never counted in the distance); --note explains it on the page.
4. Suggests highlights: named places with a Wikipedia article within 80 m of the
   loop, outside the private zones in ~/cptx-data/runs/private.txt (one
   `lat,lon,metres` per line, never in git). Carlos edits titles, notes and the
   list in the JSON; a re-import keeps what he wrote and only redraws the map.

--features FILE uses a saved feature file (the compact format written by --save-features)
instead of asking Overpass, for offline rebuilds.
"""
import argparse, json, math, os, re, sys, urllib.parse, urllib.request, zipfile

from shapely.geometry import LineString, Point, Polygon, box
from shapely.ops import linemerge, polygonize, unary_union

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "..", "data", "runs")
OVERPASS = "https://overpass-api.de/api/interpreter"
UA = "cptx-runs/0.1 ( https://cptx.ee )"
W = 900                    # map width in SVG units
PAD_M = 230                # metres of city around the loop
HL_M = 80                  # highlight search radius
NEIGHBOURHOODS = ["quarter", "neighbourhood", "suburb"]


# ---- track -------------------------------------------------------------------
def read_track(path):
    raw = open(path, "rb").read()
    if path.lower().endswith(".kmz"):
        with zipfile.ZipFile(path) as z:
            raw = z.read([n for n in z.namelist() if n.endswith(".kml")][0])
    t = raw.decode("utf-8", "replace")
    pts = []
    for c in re.findall(r"<(?:gx:)?coord>([^<]+)</(?:gx:)?coord>", t):      # KML 2.3 / gx tracks
        lo, la = map(float, c.split()[:2]); pts.append((la, lo))
    if not pts:
        for blk in re.findall(r"<coordinates>([^<]+)</coordinates>", t):  # KML LineString
            for c in blk.split():
                lo, la = map(float, c.split(",")[:2]); pts.append((la, lo))
    if not pts:
        for la, lo in re.findall(r'<trkpt[^>]*lat="([-\d.]+)"[^>]*lon="([-\d.]+)"', t):  # GPX
            pts.append((float(la), float(lo)))
    if len(pts) < 10:
        sys.exit("no track points in " + path)
    return pts


class Proj:
    """Equirectangular projection in metres around the track's centre."""
    def __init__(self, pts):
        self.la0 = sum(p[0] for p in pts) / len(pts)
        self.lo0 = sum(p[1] for p in pts) / len(pts)
        self.kx = 111320 * math.cos(math.radians(self.la0))
        self.ky = 110574

    def xy(self, la, lo):
        return ((lo - self.lo0) * self.kx, (la - self.la0) * self.ky)

    def ll(self, x, y):
        return (self.la0 + y / self.ky, self.lo0 + x / self.kx)


def chaikin(ps, n=2):
    for _ in range(n):
        q = []
        for i in range(len(ps)):
            a, b = ps[i], ps[(i + 1) % len(ps)]
            q += [(.75 * a[0] + .25 * b[0], .75 * a[1] + .25 * b[1]), (.25 * a[0] + .75 * b[0], .25 * a[1] + .75 * b[1])]
        ps = q
    return ps


# ---- OpenStreetMap -------------------------------------------------------------
def overpass(query):
    req = urllib.request.Request(OVERPASS, data=urllib.parse.urlencode({"data": query}).encode(), headers={"User-Agent": UA})
    with urllib.request.urlopen(req, timeout=180) as r:
        return json.load(r)


def kind_of(t):
    h = t.get("highway")
    if h in ("primary", "primary_link", "secondary", "secondary_link", "trunk", "trunk_link"): return "A"
    if h in ("tertiary", "tertiary_link"): return "B"
    if h in ("residential", "unclassified", "living_street", "pedestrian"): return "C"
    if h == "cycleway": return "D"
    if t.get("natural") == "coastline": return "K"
    if t.get("natural") == "water": return "W"
    if t.get("natural") == "beach": return "S"
    if t.get("leisure") == "park" or t.get("natural") == "wood" or t.get("landuse") == "forest": return "P"
    if t.get("railway") == "rail": return "R"
    return None


def fetch_features(s, w, n, e):
    bb = "%f,%f,%f,%f" % (s, w, n, e)
    q = ("[out:json][timeout:120];("
         'way["highway"~"^(primary|primary_link|secondary|secondary_link|trunk|trunk_link|tertiary|tertiary_link|residential|unclassified|living_street|pedestrian|cycleway)$"](%s);'
         'way["natural"~"^(coastline|water|beach|wood)$"](%s);way["leisure"="park"](%s);way["landuse"="forest"](%s);'
         'way["railway"="rail"](%s);relation["natural"="water"](%s);relation["leisure"="park"](%s););out geom qt;') % ((bb,) * 7)
    feats = []
    for el in overpass(q)["elements"]:
        k = kind_of(el.get("tags", {}))
        geoms = [el.get("geometry")] if el["type"] == "way" else [m.get("geometry") for m in el.get("members", [])]
        for g in geoms:
            if k and g and len(g) > 1:
                feats.append((k, [(p["lat"], p["lon"]) for p in g if p]))
    return feats


def fetch_places(s, w, n, e):
    bb = "%f,%f,%f,%f" % (s, w, n, e)
    q = ('[out:json][timeout:60];(nwr["name"]["wikipedia"](%s);nwr["name"]["place"~"^(quarter|neighbourhood|suburb)$"](%s););out center tags qt;') % (bb, bb)
    out = []
    for el in overpass(q)["elements"]:
        la = el.get("lat") or el.get("center", {}).get("lat")
        lo = el.get("lon") or el.get("center", {}).get("lon")
        t = el.get("tags", {})
        if la is None or t.get("route") or t.get("type") == "route":
            continue
        out.append({"name": t.get("name:en") or t["name"], "lat": la, "lon": lo, "wikipedia": t.get("wikipedia", ""), "place": t.get("place", "")})
    return out


def wiki_url(tag):
    if ":" not in tag:
        return ""
    lang, title = tag.split(":", 1)
    return "https://%s.wikipedia.org/wiki/%s" % (lang, urllib.parse.quote(title.replace(" ", "_")))


def private_zones():
    p = os.path.expanduser("~/cptx-data/runs/private.txt")
    zones = []
    if os.path.exists(p):
        for line in open(p):
            line = line.split("#")[0].strip()
            if line:
                la, lo, r = map(float, line.split(","))
                zones.append((la, lo, r))
    return zones


# ---- drawing ------------------------------------------------------------------
def sea_polygons(coast, frame):
    lines = [list(l.coords) for l in coast]
    joined = True
    while joined:
        joined = False
        for i in range(len(lines)):
            for j in range(len(lines)):
                a, b = lines[i], lines[j]
                if i != j and a[0] != a[-1] and b[0] != b[-1] and math.dist(a[-1], b[0]) < 40:
                    lines[i] = a + b; del lines[j]; joined = True; break
            if joined:
                break
    x0, y0, x1, y1 = frame.bounds

    def edge(p):
        return min([(p[0] - x0, (x0 - 1, p[1])), (x1 - p[0], (x1 + 1, p[1])), (p[1] - y0, (p[0], y0 - 1)), (y1 - p[1], (p[0], y1 + 1))])[1]
    cl = [LineString(([edge(c[0])] if c[0] != c[-1] else []) + c + ([edge(c[-1])] if c[0] != c[-1] else [])) for c in lines if len(c) > 1]
    if not cl:
        return []
    water = []
    for pg in polygonize(unary_union(cl + [frame.exterior])):
        pt = pg.representative_point()
        ln = min(cl, key=lambda l: l.distance(pt))
        s = ln.project(pt)
        a, b = ln.interpolate(max(0, s - 1)), ln.interpolate(min(ln.length, s + 1))
        if (b.x - a.x) * (pt.y - a.y) - (b.y - a.y) * (pt.x - a.x) < 0:   # OSM coastline: water on the right
            water.append(pg)
    return water


def pathd(ps, close=False):
    return "M" + " L".join("%.1f,%.1f" % p for p in ps) + (" Z" if close else "")


def build(track, feats, places, old, missed_ll=None):
    P = Proj(track)
    raw = [P.xy(*p) for p in track]
    km = sum(math.dist(raw[i], raw[i + 1]) for i in range(len(raw) - 1)) / 1000
    loop = list(LineString(raw).simplify(3.0).coords)
    if math.dist(loop[0], loop[-1]) < 1:
        loop = loop[:-1]
    # a closed loop has no first point: start every list (and so every SVG path) at the
    # point farthest from where the recording started, never at the start itself
    top = max(range(len(loop)), key=lambda i: math.dist(loop[i], loop[0]))
    loop = loop[top:] + loop[:top]
    missed = [P.xy(la, lo) for la, lo in (missed_ll or [])]
    xs, ys = [p[0] for p in loop + missed], [p[1] for p in loop + missed]
    x0, x1, y0, y1 = min(xs) - PAD_M, max(xs) + PAD_M, min(ys) - PAD_M, max(ys) + PAD_M
    w, h = x1 - x0, y1 - y0
    if w / h < 4 / 3:
        c = (x0 + x1) / 2; w = h * 4 / 3; x0, x1 = c - w / 2, c + w / 2
    else:
        c = (y0 + y1) / 2; h = w * 3 / 4; y0, y1 = c - h / 2, c + h / 2
    frame = box(x0, y0, x1, y1)
    S = W / w
    H = round(h * S)
    f = lambda p: ((p[0] - x0) * S, (y1 - p[1]) * S)
    layers = {k: [] for k in ["sea", "park", "beach", "rail", "path", "street", "road", "main"]}
    # coastlines end where the fetched area ends: close the sea against that edge
    allp = [P.xy(*q) for _, g in feats for q in g]
    big = box(min(p[0] for p in allp) - 1, min(p[1] for p in allp) - 1, max(p[0] for p in allp) + 1, max(p[1] for p in allp) + 1)
    coast = [LineString([P.xy(*q) for q in g]) for k, g in feats if k == "K"]
    for pg in sea_polygons(coast, big):
        for q in getattr(pg.intersection(frame), "geoms", [pg.intersection(frame)]):
            if q.geom_type == "Polygon" and not q.is_empty:
                layers["sea"].append(pathd([f(p) for p in q.exterior.coords], True))
    names = {"W": "sea", "P": "park", "S": "beach", "R": "rail", "D": "path", "C": "street", "B": "road", "A": "main"}
    for k, g in feats:
        if k == "K":
            continue
        ps = [P.xy(*q) for q in g]
        if k in "WPS":
            if len(ps) < 3:
                continue
            geom = Polygon(ps).buffer(0).intersection(frame)
        else:
            geom = LineString(ps).simplify(2.5).intersection(frame)
        for q in getattr(geom, "geoms", [geom]):
            if q.is_empty:
                continue
            if q.geom_type == "Polygon":
                layers[names[k]].append(pathd([f(p) for p in q.exterior.coords], True))
            elif q.geom_type == "LineString":
                layers[names[k]].append(pathd([f(p) for p in q.coords]))
    sm = chaikin(loop)
    route = pathd([f(p) for p in sm], True)
    xs, ys = [p[0] for p in loop], [p[1] for p in loop]
    # the loop alone, fitted into a 160 × 160 box, for the index
    sc = 140 / max(max(xs) - min(xs), max(ys) - min(ys))
    ox, oy = (160 - (max(xs) - min(xs)) * sc) / 2, (160 - (max(ys) - min(ys)) * sc) / 2
    shape = pathd([(ox + (p[0] - min(xs)) * sc, oy + (max(ys) - p[1]) * sc) for p in sm], True)
    line = LineString(loop + [loop[0]])
    zones = private_zones()

    def private(la, lo):
        return any(math.dist(P.xy(la, lo), P.xy(zl, zo)) < zr for zl, zo, zr in zones)
    # highlights: keep Carlos's list; otherwise suggest places near the loop
    hl = old.get("highlights") if old else None
    if hl is None:
        hl = []
        for p in places:
            if p["wikipedia"] and not p["place"] and line.distance(Point(P.xy(p["lat"], p["lon"]))) < HL_M and not private(p["lat"], p["lon"]):
                hl.append({"name": p["name"], "note": "", "wiki": wiki_url(p["wikipedia"]), "lat": p["lat"], "lon": p["lon"]})
    for x in hl:
        pt = Point(P.xy(x["lat"], x["lon"]))
        on = line.interpolate(line.project(pt))
        x["at"] = line.project(pt)
        q = (on.x, on.y) if pt.distance(on) < 60 else (pt.x, pt.y)
        x["x"], x["y"] = [round(v, 1) for v in f(q)]
    hl.sort(key=lambda x: x.pop("at"))
    labels = []
    for p in places:
        if p["place"] in NEIGHBOURHOODS and frame.contains(Point(P.xy(p["lat"], p["lon"]))):
            lx, ly = f(P.xy(p["lat"], p["lon"]))
            labels.append({"name": p["name"], "x": round(min(max(lx, 70), W - 70)), "y": round(min(max(ly, 20), H - 14))})
    return {
        "title": old.get("title") if old else "",
        "place": old.get("place", "Tallinn") if old else "Tallinn",
        "order": old.get("order", 0) if old else 0,
        "km": round(km, 1),
        "width": W, "height": H,
        "layers": layers, "route": route, "shape": shape,
        "labels": old.get("labels", labels) if old else labels,
        "highlights": hl,
        "note": old.get("note", "") if old else "",
        "missed_ll": missed_ll or [],
        "loop": [[round(v, 5) for v in P.ll(*p)] for p in loop],
        "missed": pathd([f(p) for p in missed]) if len(missed) > 1 else "",
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("track")
    ap.add_argument("--slug", required=True)
    ap.add_argument("--title")
    ap.add_argument("--missed", help='a guess at a stretch the recording missed: "lat,lon;lat,lon;…" (kept on re-import)')
    ap.add_argument("--note", help="a line shown under the distance, e.g. why part of the run is missing (kept on re-import)")
    ap.add_argument("--features", help="saved features (JSON) instead of Overpass")
    ap.add_argument("--save-features", help="write the fetched features + places here (JSON)")
    a = ap.parse_args()
    if not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", a.slug):
        sys.exit("slug: lower case letters, digits and dashes")
    track = read_track(a.track)
    out = os.path.join(OUT, a.slug + ".json")
    old = json.load(open(out)) if os.path.exists(out) else None
    if a.features:
        saved = json.load(open(a.features))
        feats, places = [(k, [tuple(p) for p in g]) for k, g in saved["features"]], saved["places"]
    else:
        las, los = [p[0] for p in track], [p[1] for p in track]
        m = 0.012
        s, n, w, e = min(las) - m, max(las) + m, min(los) - 2 * m, max(los) + 2 * m
        feats, places = fetch_features(s, w, n, e), fetch_places(s, w, n, e)
        if a.save_features:
            json.dump({"features": feats, "places": places}, open(a.save_features, "w"))
    missed_ll = [tuple(map(float, x.split(","))) for x in a.missed.split(";")] if a.missed else (old or {}).get("missed_ll") or []
    data = build(track, feats, places, old, missed_ll)
    if a.title:
        data["title"] = a.title
    if a.note:
        data["note"] = a.note
    if not data["title"]:
        sys.exit("give the run a --title the first time")
    os.makedirs(OUT, exist_ok=True)
    json.dump(data, open(out, "w"), ensure_ascii=False, indent=1)
    print("%s: %.1f km, %d highlights -> %s" % (a.slug, data["km"], len(data["highlights"]), out))


if __name__ == "__main__":
    main()
