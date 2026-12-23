## Findings

Read 2026-12-23 00:35–00:55 UTC, read-only. No layer's `lastEditDate` changed while it was read. I read every record's attributes and geometry in four layers. For the facility map I used server-side counts over all 380,999 records, and the geometry of 6,000. **[Client]** marks a ruling that changes what a client is told, for the owner to confirm.

### Answers

- **Every count in this bead still holds,** except two it left out: one more AA record (4,212) and 1,172 class airspace records whose hours are `NOTAM`.
- **`EXCLUSION=1` isn't a hole.** It is the part of the airspace that remains there, often with a higher floor. Dropping those records, or subtracting them, loses real airspace.
- **57 security records cover the coastal waters out to 12 NM,** yet the restriction is around military vessels. Read plainly, they ban drones along the whole coast.
- **`GLOBAL_ID` is stable, `OBJECTID` isn't.** The security layer has no stable ID.
- **The class and special use layers turn over on 2026-12-24.** Nothing in them states an edition.

### Failure count per layer

"Rejected" fails a standard as written. "Misread" passes, but means something else if read plainly; one record can be in several of those counts.

| Layer | Records | Last edit (UTC) | Rejected | Misread |
|---|---|---|---|---|
| `Class_Airspace` | 6,041 | 2026-10-29 11:47 | **4,422** | 1,366 hours not `H24`, 6 exclusions |
| `Special_Use_Airspace` | 1,545 | 2026-10-29 12:02 | **38** | 279 exclusions, 154 `-9998` meaning unlimited |
| `DoD_Mar_13` | 2,295 | 2026-12-22 14:20 | **37** | 57 territorial waters |
| `Part_Time_National_Security_UAS_Flight_Restrictions` | 5 | 2026-12-16 15:15 | **0** | 2 whose window has ended |
| `FAA_UAS_FacilityMap_Data` | 380,999 | 2026-12-22 02:57 | **0** (geometry sampled) | 70,804 with `CEILING` 0 |

What was rejected (a record can fail more than once):

- **Class:** 4,215 ceilings with no unit or reference, 209 with no class, 7 with no `WKHR_CODE`, 1 self-touching ring (MARYLAND CLASS E5, `BC12ED4F-…`).
- **Special use:** 22 with no `DST_CODE`, 21 of them with no `GMTOFFSET` either; 15 with floor and ceiling both 0 ft AGL; 1 ceiling with no reference (R-4001B).
- **Security:** 13 self-touching rings; 6 records with a zero-area ring, 2 of them among the 13; 20 records sharing 10 `FAA_ID`s.

No layer has a null geometry, an unclosed or short ring, an out-of-range position, an edge over 180°, a `crs` member or a third coordinate in `f=geojson`. No ceiling is below its floor where the two share a reference. **Every ring winds clockwise,** so every one needs rewriting on output.

### Rulings

**1. `-9998` with AA: the ceiling is unspecified, as its own value. [Client]**
- The FAA's data dictionary defines AA as "And Above". All 4,212 are US Class E, with a floor and no published ceiling.
- Never serve -9998, "unlimited", or a filled-in 18,000 ft. 14 CFR 71.71 gives most Class E a default top of 18,000 ft MSL, but the layer doesn't say so, and "unlimited" would put it inside Class A.
- The same value covers four odd records: YUMA CLASS E2 (`ANI`, no unit), CYA201(S) and CYA159(S) (`BYNOTAM`), and R-4001B (10,000 FT, no reference, and unchanged in the pending edition). Each says why. An unspecified ceiling can only overstate the airspace.
- `UPPER_CODE=UNLTD` means unlimited, whatever the unit says: 6 class and 154 special use records.

**2. TI and TNI: a vertical limit says whether it is inclusive. [Client]**
- TI is "To and Including", TNI "To but not Including", ANI "Above but not Including".
- It matters: 846 special use and 115 class ceilings are TNI, and 208 special use and 14 class floors are ANI. 18,000 ft MSL TNI meets Class A without overlapping it.
- When the code is null or `OTHER` (6 special use floors), take it as inclusive, the larger airspace.

**3. `EXCLUSION=1`: serve it as part of the named airspace, with its own limits. [Client]**
- The data dictionary says an exclusion's geometry "shows what remains as part of the named airspace". The data agrees: BRADY LOW MOA runs from 500 ft AGL, and its exclusion, "EXCLUDES SFC TO 1500 FT AGL", from 1,500.
- The FAA's AIXM file agrees, as the thread comparing it with this layer reports: it joins W-174H's exclusion shape to the airspace as a UNION. I didn't check that file myself.
- 203 of the 279 lie in a gap in the main polygon, so dropping them loses airspace. The other 76 overlap it, so the main record overstates there. Serve both and subtract nothing.
- **The 15 at 0–0 ft AGL mean nothing remains,** as in SELLS 1 MOA, "EXCLUDES R-2304". Leave them out by a named rule whose count clients can see.
- **4 Yukon MOA exclusions are seasonal and sit in a gap** ("SFC TO 2000 FT AGL APR 15 - SEP 15"). Out of season no record covers the air from 100 ft AGL up to their floor. Serve their floor as 100 ft AGL, their MOA's own, and carry the remark.
- The 6 class records are the same: San Diego's VFR corridor (4) and King Salmon (2).
- Carry `REMARKS` for all special use airspace. 63 more records exclude something in text alone, like "R-5202B WHEN ACTIVE".

**4. No class: take the kind from `TYPE_CODE`, and never invent a class. [Client]**
- **The 176 are all foreign** special use airspace: Canada, Mexico and Russia. None is in `Special_Use_Airspace`, by ID or name. Serve them as special use airspace. The coverage still claims only the US.
- **Mode C is its own kind,** a transponder rule and not a class. Go by `TYPE_CODE=MODE-C`, 46 records: the 33 with no class, 5 that say `Other`, and 8 Canadian ones that say E.

**5. `WKHR_CODE`: only `H24` is in effect at all times. [Client]**
- `RMK` (187): in effect when the remark is "Continuous" (57), otherwise possibly in effect. 61 have no remark at all. All but 2 are foreign.
- Null (7): possibly in effect. All are Moose Jaw MOAs in Canada.
- **`NOTAM` (1,172), which this bead missed:** possibly in effect. It includes 520 of the 578 US Class D and 133 of the 340 US Class C. Serve the remark.
- HAGERSTOWN CLASS E2's remark is "ACTIVE WHEN CLASS D IS NOT IN EFFECT". Keep it possibly in effect.

**6. Null required attributes.**
- Require `GLOBAL_ID`, `NAME`, `TYPE_CODE`, both limits' value and code, `EXCLUSION` on special use and `TIMESOFUSE`. Apart from the ceilings in ruling 1, none is null.
- Don't require `CLASS`, `LOCAL_TYPE`, `IDENT`, `STATE`, `COUNTRY` (blank on all class records) or `EXCLUSION` on class airspace (null on 455).
- **No time zone (22):** possibly in effect, unless the times are continuous. **[Client]** R-6404A, R-6404C and R-6405 are CONTINUOUS and need no zone.
- Blanks come as null, `''`, `'  '` and `<Null>`. Trim, then treat all four as null.
- `UPPER_VAL` is a number on class airspace and a string on special use.

**7. `GLOBAL_ID`: use it as the source's identifier.**

| Editions | Shared | Gone | Added |
|---|---|---|---|
| Class, `Test_Class_Airspace` (July 2026) to live | 6,022 | 39 | 19 |
| Class, live to pending | 6,040 | 1 | 11 |
| Special use, live to pending | 1,545 | 0 | 2 |

- It survives a rename: ABILENE DYESS AFB CLASS E5 became ABILENE CLASS E5. No unchanged record got a new ID.
- `OBJECTID` moved on 2,819 of 6,040. It only orders pages.
- **Security has only `FAA_ID`, and 10 are used twice:** 7 exact duplicates, 1 pair that differs in `Airspace`, and 2 pairs with different geometry (Rome Labs 1 and 2). Serve one of each exact duplicate and both of every other pair, with an ID built from `FAA_ID` and the geometry. That ID changes when a boundary does.
- Facility map: `GLOBALID` is unique on all records. In 120 sampled from an August 2026 copy, 113 are in the live layer, each on the same cell.

**8. Antimeridian: nothing crosses it.** Two security records, territorial waters 1 and 2, are already cut there, at ±179.999988541. That leaves a gap of under 3 m. The rule against an edge over 180° rejects nothing.

**9. Largest polygon, for air-d1x.3.**

| Layer | Positions in a ring | Rings | Polygons |
|---|---|---|---|
| Class | 38,025 (CONTIGUOUS UNITED STATES CLASS A) | 2 | 2 |
| Special use | 15,941 (ISABELLA MOA) | 2 | 1 |
| Security | **93,031** (territorial waters 57) | **51** (JBPHH 8) | **10** (San Clemente 2) |
| Part-time | 818 | 3 | 1 |
| Facility map (sampled) | 5 | 1 | 1 |

- Caps at about twice that: **200,000 positions per ring, 100 rings per polygon, 20 polygons per geometry.** TFRs from air-1md.2 may need their own.
- The 14 self-touching rings only touch themselves at a point. Splitting them there (`make_valid`) keeps the area to within 0.001%. Repair by a named rule and don't reject. **[Client]**
- Rounding to six decimals makes 26 valid security records and 1 special use record invalid. Validate after rounding (air-szq.1). I didn't test class airspace for this.

**10. `FAA_UAS_FacilityMap_Data` is canonical.**
- It alone has a current effective date, 11/26/2026 on every record.

| Other service | `MAP_EFF` | Records |
|---|---|---|
| `_AppTest` | 8/31/2026 | 371,291 |
| `_Primary`, `_Secondary`, `_V5_Dev` | 1/26/2023 | 371,352 |
| `_V5` | 10/6/2022, null on 5 | 370,441 |
| `_Test`, `_V5_AppTest` | 5/16/2022 | 368,347 |
| `_UUID` | no such field, and no `CEILING` | 378,411 |

- `CEILING` is 0–400 in steps of 50, always in Feet, and it is an authorization altitude. 0 means none is pre-approved, not a ceiling at the surface.
- 38,125 cells have `APT1_LAANC` 0, so there is no LAANC there whatever `CEILING` says. **[Client]** Serve it.

### What this bead didn't ask

- **Territorial waters: serve the 57 as possibly in effect, with the reason. [Client]** Their `FAA_ID` contains "US Territorial Waters Boundaries", and their `POC` is for "operators needing to approach military vessels". The FAA's announcement restricts 3,000 ft around and 1,000 ft above Navy vessels, but the layer's ceiling says 400' AGL. I read that announcement only as a search excerpt. Check the NOTAM before wording this.
- **Part-time restrictions have one window each,** in true UTC. Sunny Point's (2) ended 2026-12-22 04:59:59. Concord's (3) runs 2027-01-04 08:00 to 2027-01-15 08:00. Once a window ends the next isn't known, so say possibly in effect, not clear. **[Client]**
- **A gap no bead covers:** `National_Defense_Airspace_TFR_Areas` holds 8 areas in effect by NOTAM (San Angelo, Dallas, Beale AFB, Macon, Libby AAF, Grand Forks ×2, S Finegayan). They have no vertical limits. File a bead, or list them as left out. **[Client]**
- `Prohibited_Areas` is the 14 prohibited areas already in `Special_Use_Airspace`, with the same IDs.

### For other beads

- **air-1md.5:** the quota is shared by everyone who queries the FAA's organization. My queries cost 3 units each, yet I got one 429, inside an HTTP 200, at 7,739 of 6,000. Usage I saw otherwise ran from 144 to 5,155. Back off 60 s as it says. A long URL gets a bare 404.
- **air-1md.5:** class airspace is about 580 MB of GeoJSON, up to 80 MB for 500 records. gzip cuts it by about 60%.
- **air-1md.4:** take the edition from the FAA's 56-day calendar and check `lastEditDate` against it. `Pending_*` holds the next edition, last edited 2026-12-07.
- **air-1md.7:** 353 distinct `TIMESOFUSE` strings. 145 records use sunrise or sunset.

### Queries

`$B` is `https://services6.arcgis.com/ssFJjBXIUyZDrSYZ/arcgis/rest/services`, and `$L` is `$B/<layer>/FeatureServer/0`. A where clause goes in `$L/query?where=…&returnCountOnly=true&f=json`. "All attributes" and "all geometry" were counted locally.

| Ruling | Query |
|---|---|
| Edits, fields | `$L?f=json` |
| All attributes | `$L/query?where=1=1&outFields=*&returnGeometry=false&orderByFields=OBJECTID&resultOffset=…` (`FID` on `Test_Class_Airspace`) |
| All geometry | the same with `f=geojson` and geometry, checked with Shapely 2.2.0 (GEOS 3.14.1) |
| 1 | `UPPER_DESC='AA'`; `UPPER_VAL=-9998 AND UPPER_UOM IS NULL` |
| 2 | all attributes, by `UPPER_DESC` and `LOWER_DESC` |
| 3 | `EXCLUSION='1'`, then each polygon's overlap with the records of the same `NAME` that aren't exclusions |
| 4 | `CLASS IS NULL`; `TYPE_CODE='MODE-C'` |
| 5 | `WKHR_CODE='RMK'`; `WKHR_CODE='NOTAM'`; `WKHR_CODE IS NULL` |
| 6 | all attributes, null or blank by field |
| 7 | all attributes of the live, `Pending_` and `Test_` layers, joined on `GLOBAL_ID`; facility map: `returnDistinctValues=true` on `GLOBALID` |
| 8, 9 | all geometry |
| 10 | `groupByFieldsForStatistics=MAP_EFF` on each service |

### Not verified

- I read the FAA's data dictionary (`aeronav.faa.gov/Open_Data_Supp/Data_Dictionary.pdf`), its vessel announcement and 14 CFR 71.71 only as search excerpts. This session can't open those sites.
- I couldn't see who owns each facility map service, or whether it's marked authoritative: `www.arcgis.com` is blocked. Ruling 10 rests on the dates.
- Whether `Test_Class_Airspace` was a published edition. Its last edit is 2026-07-27.
- Stability of `FAA_ID` over time. I had one copy of the security layer.
