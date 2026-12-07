#!/usr/bin/env python3
"""The whole map of /archives/runs/: every street the loops have covered, on one map.

    python3 scripts/runs-map.py                   # fetches OpenStreetMap once (Overpass)
    python3 scripts/runs-map.py --features FILE   # offline, from saved features

Reads the loops stored in data/runs/*.json (field `loop`, written by runs-import.py),
fetches the streets, parks and sea around all of them once, and writes data/runs-map.json:
the base map as SVG paths, the street stretches within 15 m of any loop (drawn in the
accent on the page), the loops themselves (drawn faint underneath), and the kilometres of street covered. Guessed stretches (`missed`)
are never counted. Run it again after every new loop. Needs shapely.
"""
import argparse, glob, importlib.util, json, math, os

from shapely.geometry import LineString, Polygon, box
from shapely.ops import unary_union

HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location("runs_import", os.path.join(HERE, "runs-import.py"))
ri = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ri)

W = 1000
PAD_M = 300
NEAR_M = 15          # a street counts as run when a loop passes within this distance
STREETS = "ABCD"     # main, road, street, path/cycleway


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--features", help="saved features (JSON) instead of Overpass")
    a = ap.parse_args()
    loops = []
    for f in sorted(glob.glob(os.path.join(HERE, "..", "data", "runs", "*.json"))):
        d = json.load(open(f))
        if d.get("loop"):
            loops.append(d["loop"])
    if not loops:
        raise SystemExit("no loops in data/runs (re-import them so they carry `loop`)")
    allpts = [tuple(p) for l in loops for p in l]
    P = ri.Proj(allpts)
    if a.features:
        saved = json.load(open(a.features))
        feats = [(k, [tuple(p) for p in g]) for k, g in saved["features"]]
        places = saved["places"]
    else:
        las, los = [p[0] for p in allpts], [p[1] for p in allpts]
        m = 0.012
        s, n, w, e = min(las) - m, max(las) + m, min(los) - 2 * m, max(los) + 2 * m
        feats, places = ri.fetch_features(s, w, n, e), ri.fetch_places(s, w, n, e)
    xy = [[P.xy(*p) for p in l] for l in loops]
    xs, ys = [p[0] for l in xy for p in l], [p[1] for l in xy for p in l]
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
    names = {"W": "sea", "P": "park", "S": "beach", "R": "rail", "D": "path", "C": "street", "B": "road", "A": "main"}
    allp = [P.xy(*q) for _, g in feats for q in g]
    big = box(min(p[0] for p in allp) - 1, min(p[1] for p in allp) - 1, max(p[0] for p in allp) + 1, max(p[1] for p in allp) + 1)
    coast = [LineString([P.xy(*q) for q in g]) for k, g in feats if k == "K"]
    for pg in ri.sea_polygons(coast, big):
        q = pg.intersection(frame)
        for part in getattr(q, "geoms", [q]):
            if part.geom_type == "Polygon" and not part.is_empty:
                layers["sea"].append(ri.pathd([f(p) for p in part.exterior.coords], True))
    near = unary_union([LineString(l + [l[0]]) for l in xy]).buffer(NEAR_M)
    covered, seen = [], []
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
                layers[names[k]].append(ri.pathd([f(p) for p in q.exterior.coords], True))
            elif q.geom_type == "LineString":
                layers[names[k]].append(ri.pathd([f(p) for p in q.coords]))
                if k in STREETS:
                    run = q.intersection(near)
                    for r in getattr(run, "geoms", [run]):
                        if r.geom_type == "LineString" and r.length > 35:   # not the mouths of side streets
                            covered.append(ri.pathd([f(p) for p in r.coords]))
                            seen.append(r)
    # the same street can come twice (overlapping fetches): count each stretch once
    km = unary_union([s.buffer(4) for s in seen]).area / 8 / 1000 if seen else 0
    labels = []
    for p in places:
        if p["place"] in ri.NEIGHBOURHOODS:
            px, py = P.xy(p["lat"], p["lon"])
            if frame.contains(LineString([(px, py), (px + .1, py)])):
                lx, ly = f((px, py))
                labels.append({"name": p["name"], "x": round(min(max(lx, 70), W - 70)), "y": round(min(max(ly, 20), H - 14))})
    # the loops themselves, faint, so paths and squares missing from the street data still show
    trails = [ri.pathd([f(p) for p in ri.chaikin(l)], True) for l in xy]
    out = {"width": W, "height": H, "layers": layers, "covered": covered, "trails": trails, "labels": labels,
           "loops": len(loops), "street_km": round(km, 1)}
    path = os.path.join(HERE, "..", "data", "runs-map.json")
    json.dump(out, open(path, "w"), ensure_ascii=False, indent=1)
    print("%d loops, %.1f km of streets covered -> %s" % (len(loops), km, path))


if __name__ == "__main__":
    main()
