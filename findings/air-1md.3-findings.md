## Findings

Measured 2026-12-23 on every record of the FAA's ArcGIS layers `Class_Airspace` (6,041) and `Special_Use_Airspace` (1,545), both last edited 2026-10-29, and on NASR's `aixm5.0.zip` for the 2026-11-26 edition. **[Client]** marks what changes what a client is told, for the owner to confirm.

### Answers

- **The FAA's polygons sit less than 8 m inside the curve almost everywhere, and up to 55 m along the coast.** The FAA draws arcs with a point about every 200 m or closer. Lines 3 or 12 NM offshore have points up to about 3 km apart.
- **Recommended source for special use airspace: ArcGIS. [Client]** AIXM does hold true arcs, but its shapes match the FAA's own legal text less well.
- **Recommended margin: 60 m outward on both layers. [Client]** It covers every chord measured.
- **The margin doesn't cover two larger errors:** long straight lines (up to 1.8 km special use, 3.1 km class) and 12 airspaces where ArcGIS leaves out a corner their legal text names.

### Chord error

How far the middle of each chord falls inside its circle, in metres.

| Airspace | Arcs | Records | Median | 95% | 99% | Worst |
|---|---|---|---|---|---|---|
| Class B | 713 | 274 | 0.14 | 0.61 | 1.35 | 2.6 |
| Class C | 605 | 339 | 0.00 | 0.60 | 2.58 | 2.7 |
| Class D | 871 | 571 | 0.00 | 0.64 | 1.04 | 2.6 |
| Class E5 | 4,904 | 3,020 | 0.38 | 0.85 | 41.2 | **54.6** |
| Class E6 | 41 | 13 | 30.5 | 41.7 | 41.8 | 41.8 |
| All of `Class_Airspace` | 10,688 | 5,455 | 0.38 | 1.68 | 30.5 | **54.6** |
| Restricted | 159 | – | 0.54 | 2.55 | 10.7 | 26.4 |
| Prohibited | 7 | – | 1.34 | 5.02 | 5.70 | 5.9 |
| Warning | 66 | – | 0.14 | 40.7 | 41.5 | 41.5 |
| MOA | 431 | – | 0.18 | 0.90 | 30.5 | 41.5 |
| All of `Special_Use_Airspace` | 687 | 457 | 0.53 | 3.03 | 38.7 | **41.5** |

- **Nearly every chord over 6 m is a 3 or 12 NM offshore line:** 237 of 239 in US class airspace (62 records), and all 32 in special use airspace (21 records).
- **On a concave side the chord errs outward,** so it is already safe there.

**Method.** I found runs of points that lie on one circle (at least 6 points, all within 1 m of it), fitted the circle on the WGS 84 ellipsoid, and measured each chord's midpoint against it. A side more than 1.5 times the run's median length counts as a straight side, not a chord.

**Check against true arcs.** AIXM gives the centre and radius of 523 special use arcs and circles. I could match 402 to ArcGIS points:
- On the 394 with points up to 200 m apart, the worst chord error is 2.5 m, and it equals spacing² ÷ 8 × radius, as it should.
- ArcGIS points lie on the true circle: within 1 m for 111 of 127 full circles.

### Arcs the two sources draw differently

Some legal descriptions contradict themselves: the stated radius doesn't pass through the stated endpoints. AIXM keeps the radius; in the case I worked through (A-371), ArcGIS keeps the endpoints.

Of 295 arcs outside exclusions, ArcGIS is inside AIXM by more than 10 m on 37, 25 m on 16, 60 m on 7 and 100 m on 4. The worst are A-632E (316 m), Ada West MOA (198 m), A-632D (142 m) and A-371 (123 m). Neither source is plainly right.

### Why ArcGIS for special use airspace

| | ArcGIS | AIXM 5.0 |
|---|---|---|
| Corners more than 20 m from the legal text's (7,647 checked) | **88** | 627, most by exactly one arc-second |
| P-56B and P-73, "0.5-mile radius" | **805 m** | 741 m, rounded to 0.4 NM: **64 m too small** |
| Tortugas MOA, "12 NM from the shoreline" | **arcs of 12.0 NM** | up to 7 km inside ArcGIS |
| Curves | chords, error known | true arcs |
| Work to read | shared with class airspace (air-1md.5) | three nested zips, then arcs, unions and subtractions of our own |
| National security areas | not in this layer | 15 |
| Schedules | free text | structured, in UTC |

- **AIXM's schedules may be worth having.** If air-1md.7 finds the free text too hard to parse, AIXM is the place to look. That would need its own bead.
- **Both held the same edition:** the 2026-10-29 and 2026-11-26 zips contain identical airspace files.

**Facts about AIXM, if it's ever needed:**
- `nfdc.faa.gov/webContent/28DaySub/<edition>/aixm5.0.zip` answers a GET with 200 and a HEAD with 503. That explains the 503 in this bead. The next edition, 2026-12-24, is already up.
- It is 4.9 MB, and 23 MB once unpacked: 1,238 files, the largest 58 KB.
- **Its positions are longitude first** (CRS84), not latitude first as this bead expects.
- It covers special use airspace only, so it can't check class airspace.

### Margin

- **60 m outward, on every polygon from both layers. [Client]** The worst chord measured is 54.6 m, and the longest chord spacing found (3.2 km at 12 NM) would give 59 m.
- 10 m would do for all but about 83 coastal records. One number is simpler, and it also covers 288 of the 295 arcs above.
- **The cost:** every edge overstates its airspace by up to 60 m (200 ft), so two neighbours overlap by up to 120 m.
- **`EXCLUSION=1` records grow outward too,** because air-1md.1 found they are airspace that remains. Its 15 records at 0–0 ft mean nothing remains: leave them out as it rules, without growing or subtracting them.
- Grow in metres, not degrees. simplefeatures, which air-d1x.3 already names, has a pure Go `Buffer`.
- TFRs don't need this margin where they are built from their own circles and arcs.

### What the margin doesn't cover

**Long straight lines. [Client]** GeoJSON draws a line straight in longitude and latitude; the shortest path on the ground bows toward the pole. The text says only "to lat., long.", and the FAA's own data is inconsistent: of 1,158 long special use edges I could compare, ArcGIS follows the straight line on 949, the great circle on 126 and neither on 83.

| Layer | Edges where the two differ by over 60 m | Records | Worst |
|---|---|---|---|
| `Special_Use_Airspace` | 556 | 295 | 1.8 km |
| `Class_Airspace` | 1,147 | 288 | 3.1 km |

Recommended: where they differ by more than the margin, take in both lines.

**Corners ArcGIS leaves out. [Client]** In 12 airspaces, a corner that the legal text names and AIXM has lies 0.2 to 1.7 km outside the ArcGIS polygon: Beaufort 1 MOA, Powder River 1C High and Low MOA, R-2901C, R-2907B, R-4007, R-4813A and B, Stony B MOA, W-148A and B, and W-228A. I didn't find out why. Several are where a straight side meets an arc or a shoreline. Recommended: report them to the FAA, and state the gap until it answers.

### For the owner to confirm

1. ArcGIS as the source for special use airspace.
2. A 60 m outward margin on class and special use airspace.
3. Taking in both lines where a long straight edge is ambiguous.
4. Reporting the 12 airspaces with missing corners to the FAA.

### Beads to file

- **Grow a polygon-only lateral boundary outward by a named margin** (P1, under air-d1x; blocks air-1md.6 and air-1md.8). The original lies wholly inside the result; the margin is in metres at any latitude; holes shrink; a result crossing the antimeridian is cut (RFC 7946 §3.1.9).
- **Take in both readings of a long straight edge** (P2, under air-d1x; after item 3). Applies where the straight line and the great circle differ by more than the margin.
- **Report the missing corners of 12 special use airspaces to the FAA** (P2, `human`).

**air-1md.8, additions to its scope:** the source is ArcGIS `Special_Use_Airspace`; apply the 60 m margin; serve `EXCLUSION=1` records as air-1md.1 rules. AIXM isn't loaded, so no zip or GML beads are needed.

### Not verified

- **Whether class airspace arcs have the right centre and radius.** The chord figures assume the FAA's points lie on the true curve. That held for special use airspace, but I had no second source for class airspace.
- **Arcs with fewer than six points, and curves that aren't circles,** such as rivers and shorelines.
- **121 of AIXM's 523 arcs,** mostly exclusions, had too few matching ArcGIS points.
- **The FAA's rule for straight lines.** `www.faa.gov` is blocked from the cloud environment.
- **The 2026-12-24 edition.** Rerun this if the FAA changes how it draws arcs.
