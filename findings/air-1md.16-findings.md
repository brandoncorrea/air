## Findings

Read 2026-12-23, 00:45–01:10 UTC. **[Client]** marks what changes what a client is told, for the owner to confirm.

### Answers

- **National parks: not in the first release. State the gap instead. [Client]** The rule closes park land to launching, landing and operating drones. It isn't airspace, it has no floor or ceiling, and its exceptions exist only as text in each park's compendium. If parks are served later, they need their own collection and must never appear as restricted airspace.
- **`Boundary_Airspace`: load it, but only its 40 `SATA` records. [Client]** They are the 14 CFR Part 93 areas, including Washington DC's Flight Restricted Zone (FRZ) and the Grand Canyon. The class and special use layers hold neither. Without them, an answer near Washington outlines P-56 but not the much larger area where the FAA bars drones without authorization.
- **The bead's main premise is out of date.** Policy Memorandum 14-05 has been rescinded. The closure itself stands.

### The park rule

**Source of the rule now:** [NPS Reference Manual 60, Chapter 12](https://www.nps.gov/subjects/aviation/upload/RM60_Chapter-12_Uncrewed-Aircraft-Systems-508-signed.pdf), signed September 2024. It says 14-05 "has been rescinded" and is incorporated into the manual. It is linked from the [RM-60 page](https://www.nps.gov/subjects/aviation/rm-60.htm), last updated 2025-06-17.

- **The text every park must adopt** (12.1.2): "Launching, landing, or operating an uncrewed or remotely piloted aircraft from or on lands and waters administered by the National Park Service within the boundaries of [park] is prohibited except as approved in writing by the superintendent."
- **Authority:** 36 CFR 1.5, or 36 CFR 13.50 in Alaska.
- **It doesn't close the air above.** It covers operating "from or on" park land and waters. The NPS says it doesn't modify any FAA requirement, and that its jurisdiction ends at the park boundary ([NPS drone page](https://www.nps.gov/articles/uncrewed-aircraft-in-the-national-parks.htm), 2025-05-22). That page and some park pages still call 14-05 in force. Cite the signed manual instead.
- **No service-wide regulation turned up** in two searches. That isn't proof there is none.

**Compendiums sampled.** All seven carry the closure:

| Unit | Dated | Difference |
|---|---|---|
| [Glen Canyon and Rainbow Bridge](https://www.nps.gov/glca/learn/management/upload/2026-01-01-Compendium_508.pdf) | approved 2026-01-01 | none |
| [Gateway Arch](https://www.nps.gov/jeff/learn/management/superintendent-s-compendium-for-2026.htm) | approved 2026-05-28 | none |
| [Shiloh](https://www.nps.gov/shil/learn/superintendent-s-compendium.htm) | signed 2026-06-04 | none |
| [Obed](https://www.nps.gov/obed/learn/management/superintendents-compendium.htm) | signed 2026-06-04 | none |
| [Yellowstone](https://www.nps.gov/yell/learn/management/lawsandpolicies.htm) | page updated 2026-12-17 | none |
| [National Mall](https://www.nps.gov/nama/learn/management/superintendent-s-compendium.htm) | approved 2026-11-05 | also cites P-56, and extends its ban south of it |
| [Gateway, NY–NJ](https://www.nps.gov/gate/learn/management/superintendent-s-compendium.htm) | page updated 2026-10-22 | allows fixed-wing models, by permit, at one field |

So one blanket statement is nearly right everywhere, and the exceptions can't be loaded.

### AC 91-36

[AC 91-36D](https://www.faa.gov/regulations_policies/advisory_circulars/index.cfm/go/document.information/documentID/23156) (2004-09-17) is listed as Active. It asks VFR pilots to stay 2,000 ft above noise-sensitive areas, parks included. It is voluntary and names no boundaries. [AIM 7-5-6](https://www.faa.gov/air_traffic/publications/atpubs/aim_html/chap7_section_5.html) repeats the request. **Don't serve it as a floor or a restriction.**

AIM 7-5-6 also says federal statutes restrict flight over some areas, naming Boundary Waters, Haleakala, Yosemite and Grand Canyon. The Grand Canyon is in `Boundary_Airspace`. Boundary Waters appears to be P-204, P-205 and P-206 in the special use layer, by their Superior National Forest descriptions. I found no record named for Yosemite or Haleakala. **[Client]** Those two belong in the stated gap.

### `nps_boundary`, if parks are served later

[Layer](https://services1.arcgis.com/fBc8EJBxQRMcHlei/arcgis/rest/services/NPS_Land_Resources_Division_Boundary_and_Tract_Data_Service/FeatureServer/2): 437 records for 429 units, last edited 2026-10-16 as the bead says.

- **It is the legislated boundary, not NPS land.** It includes private and other public land, so it overstates the closure. That is the safe side.
- **`nps_tracts` isn't needed.** The closure applies "within the boundaries", so tracts outside them aren't covered by it.
- **Geometry fails our standard.** 5 of the 48 units I fetched in full are invalid: Antietam, Harpers Ferry, Chickamauga and Chattanooga, Gateway Arch and Yosemite. A strict loader would never load.
- **It is heavy.** Grand Canyon alone is 12 MB and 324,038 points.
- **`UNIT_CODE` isn't unique.** Eight units have a park or monument record and a preserve record. Use `GlobalID`.
- **Keep `Status` = `Legacy`.** Those 16 include Acadia and Fire Island.
- **Trails are mostly missing.** Lewis and Clark is one 0.3 km² site, not the route.
- **It changes slowly.** 39 records were edited in the last year.
- **Terms:** no warranty, "not legal documents", and the NPS strongly recommends taking the data directly from its server, which we would.

### `Boundary_Airspace`

[Layer](https://services6.arcgis.com/ssFJjBXIUyZDrSYZ/ArcGIS/rest/services/Boundary_Airspace/FeatureServer/0): 495 records. Edition 0901Z 29 Oct 2026 to 0901Z 24 Dec 2026, published every eight weeks, "for public use". **The next edition is due today or tomorrow**, so recheck the counts before building.

**The 40 `SATA` records**

| Area | Records |
|---|---|
| Grand Canyon | 13 |
| Anchorage | 7 |
| Luke AFB | 7 |
| Valparaiso, FL | 4 |
| New York, Hudson and East River | 3 |
| Washington DC: SFRA and FRZ | 2 |
| Reagan National, Niagara Falls, Ketchikan, Pearson Field | 1 each |

36 of the 40 start at the surface, where drones fly. All 40 polygons are valid, and each has its own `GLOBAL_ID`.

**Why load them**
- **They are rules, not advice.** [AIM 3-5-7](https://www.faa.gov/air_traffic/publications/atpubs/aim_html/chap3_section_5.html) says each person operating an aircraft in one must follow Part 93.
- **Washington matters most.** The FAA says drones within the 15-mile inner ring are "prohibited without specific FAA authorization" ([DC page](https://www.faa.gov/uas/resources/community_engagement/no_drone_zone/dc), 2026-09-16). air-1md.2 found that the DC TFRs either have no shape or understate it. This layer has both rings.
- **Being inside one doesn't always bar a drone.** Serve the area and its rule's name, not a verdict (R23).

**Traps**
- **Grand Canyon ceilings are too low. [Client]** The layer gives 8,000 to 14,500 ft MSL by sector. § 93.301 runs the whole area from the surface up to, but not including, 18,000 ft MSL. Served as published, the area would shrink. I read § 93.301 only as a search extract, so check it first.
- **Luke AFB's 7 records have a schedule in text, cut off mid-word:** "daylight hours Monday through Friday while Luke pilot flight training is underway". Serve them as possibly in effect. **[Client]**
- **`TNI` and `TI`** in `UPPER_DESC` read as "to but not including" and "to and including". I inferred that from the values.
- **DC's ceiling is `180`, `FL`, `STD`:** a flight level, not 180 ft.
- **The new edition appeared 3 h 33 min after it took effect** (12:33 UTC against 0901Z).

**The other 455 records**
- **102 are class airspace: 24 offshore Class A and 78 `CLASS_E7`.** `Class_Airspace` has no `CLASS_E7` and none of the 12 offshore Class A names I looked up. air-1md.6 would miss these. **[Client]** See the last bead below.
- **16 are National Security Areas.** Pilots are asked to avoid them voluntarily (AIM 3-4-8). Leave them out and name them in the gap. **[Client]**
- **8 are national defense TFR areas with no vertical limits** (`-9998`). Leave them to the TFR work.
- **The rest** are control, flight information, air defense and radar service areas, plus foreign airspace. Leave them out.

### Text for the gap (air-ja0.1, Q4)

> This answer doesn't cover rules about land. Launching, landing or operating a drone is prohibited in most US national park units without written approval, and other land managers have their own rules. It also doesn't cover National Security Areas, or flight limits set by statute over some parks, such as Yosemite and Haleakala.

Until the `SATA` records load, add: "or special flight rules areas, including Washington DC and the Grand Canyon."

### Owner's ruling and what's still open

**Ruled 2026-12-23.** Asked on a decision card what the first release says about parks and special flight rules areas, the owner chose "Load flight rules areas, not parks": "The 40 areas, Washington DC and Grand Canyon included, get their own collection. Every answer says park rules aren't covered." So bead 5 below isn't filed.

**Still for the owner to confirm,** in the scenarios session (bead 1):

1. **Grand Canyon's ceiling comes from § 93.301,** not the layer.
2. **National Security Areas stay out,** named in the gap.

### Beads to file

**1. Scenarios: special air traffic rule areas** (P2, parent air-1md). Settle with the owner: the collection's name, the Grand Canyon ceiling, Luke AFB as possibly in effect, and an answer over the DC FRZ.

**2. Step the special air traffic rule scenarios** (P2, parent air-1md, depends on 1 and air-ja0.1).

**3. Load special air traffic rule areas** (P2, parent air-1md; depends on 2, air-1md.3, air-1md.4, air-1md.5, air-lny.5)

> `Boundary_Airspace`, `TYPE_CODE='SATA'`: 40 records in the 29 Oct 2026 edition, from 14 CFR Part 93.
>
> **Maximum age:** 57 days from the edition's effective date. That is the 56-day cycle plus a day, because the FAA publishes a few hours late. Settle it with the class and special use layers in air-1md.4.
> **Coverage:** the Part 93 areas the FAA charts in the United States. Not every Part 93 rule has a record.
> **Minimum count:** 40. Fail the load below it.
>
> Acceptance criteria:
> - Only `SATA` records load, and a failed or empty filter fails the load.
> - `GLOBAL_ID` is the source's identifier, and the edition comes from the item's effective dates.
> - `STD` with `FL` becomes a flight level, and `TNI` and `TI` are kept apart.
> - Grand Canyon ceilings follow the owner's ruling.
> - A `RMK` schedule is possibly in effect, with its text.
> - Wired into cmd/air, asserts the exact coordinates of a captured record, and has a fuzz target on each decoder.

**4. Decide where offshore Class A and `CLASS_E7` load from** (P1, parent air-1md, blocks air-1md.6, discovered from air-1md.16)

> `Boundary_Airspace` has 24 `CLASS_A_OFFSHORE` and 78 `CLASS_E7` records that `Class_Airspace` doesn't appear to hold. Compare the two layers by name and shape, then load them or state the gap.

**5. Only if the owner wants parks: Load national park units** (parent air-1md; needs its own scenarios, steps and glossary term first)

> `nps_boundary`: 437 records.
>
> **Maximum age:** 30 days since we last confirmed the layer's edit date. The NPS publishes no edition or schedule, and checking costs one small request.
> **Coverage:** units of the National Park System in the states, Puerto Rico, the Virgin Islands, Guam and the Northern Marianas. Most national trails' routes are missing.
> **Minimum count:** 430.
>
> Acceptance criteria:
> - Served in its own collection, as a rule about launching, landing and operating from park land, with no vertical limits.
> - Each record says that a park's compendium may allow exceptions.
> - Invalid geometry is repaired by a named rule that never shrinks a unit, and the count of repairs is visible.
> - `Legacy` records are kept, and `GlobalID` is the identifier.
> - Wired into cmd/air, asserts the exact coordinates of a captured record, and has a fuzz target on each decoder.

### Not verified

- **Policy Memorandum 14-05 itself.** Its page on www.nps.gov answered 502 each time. I relied on RM-60, which quotes its status.
- **14 CFR Part 93 in full.** `www.ecfr.gov` is blocked in this environment. That includes whether the reported stay of § 93.305(a) and (b) still stands, and so whether the layer's Grand Canyon zones match the rule.
- **An Alaska or Grand Canyon compendium.** Those pages timed out or failed.
- **Most park geometry in full detail.** I fetched 48 of the 429 units, to go easy on the server, so expect more invalid ones.
