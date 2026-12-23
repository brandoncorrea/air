## Findings

Sampled 2026-12-23 00:35–00:36 UTC: the list once, then each of its 49 details once, all answered 200. Counts below are of those 49 TFRs (64 areas). I also fetched four details that have left the list (6/9978, 6/3002, 6/4140, 6/4200) to check this bead's examples. **[Client]** marks what changes what a client is told, for the owner to confirm.

### Answers

- **Stadium events can be loaded.** SEAMS has a public ArcGIS feature service that needs no account. Its terms call it informational and not a sole source, and they grant no explicit reuse right. See SEAMS below.
- **TFR details can't be trusted on XML alone.** One TFR has its full polygon only in the NOTAM text (6/0543), and another leaves its outer ring out of the XML (4/9383).
- **Being served isn't being in effect.** All four details that had left the list still answered 200, and 6/9978's end is 2027-10-19. Only the list says which TFRs stand.

### Count per item

| Item | 2026-12-23 | 2026-10-31 | Which |
|---|---|---|---|
| TFRs on the list | 49 | 73 | 39 security, 5 hazards, 3 VIP, 2 special |
| No lateral boundary | 17 | 15 | listed below |
| No end | 14 | 14 | 13 say PERM; 9/2934 says UNTIL FURTHER NOTICE |
| No start | 7 | 9 | 4/9383, 6/2520, 6/3909, 6/5945, 6/6924, 6/6925, 9/2934 |
| Neither start nor end | 4 | – | 4/9383, 6/6924, 6/6925, 9/2934 |
| More than one area | 8 | – | 6/2481 has 5, 6/4823 4, 6/4143 and 6/4932 3; 4/9383, 6/3909, 6/4116, 6/4538 2 |
| More than one schedule group in an area | 0 | – | 6/4140, off the list, has 3 |
| Recurring schedule | 3 | – | 6/2481 Area E, 6/4538 Area A, 6/9800 |
| Estimated end | 0 | – | no `EST` in any text |

**Shapes.** 47 areas have one, built from 49 parts. Points by kind, with the TFRs that use them: GRC 210 (16), CIR 22 (17), CWA 12 (5), CCA 6 (2). Operators: BASE 47 (32), SUBTR 2 (1, 6/3909).

### No lateral boundary (17)

- **The polygon is in the text (1):** 6/0543, McGregor TX, all aircraft, SFC–2000 ft AGL, 10 corners. **[Client]**
- **A line and a distance in the text (3):** 6/1205, 6/1206, 6/1207, within 1 NM inland of the US–Mexico border, UAS only, SFC–400 ft AGL.
- **A shape the text says is on udds-faa.opendata.arcgis.com (4):** 5/3402, 5/6379, 5/6874, 6/3366, all UAS only.
- **Washington, DC, by regulation or description (4):** 4/1789, 4/2565, 4/9433, 5/7224.
- **Qualifying venues (1):** 0/0367, stadiums.
- **Nationwide notices and advisories (4):** 1/5060, 2/8783, 6/3083, 6/8818.

15 of them write `HEI 0 FT` for both vertical limits; 1/5060 and 6/3083 write `FL 999` as the ceiling. The text gives real limits for at least eight, 0/0367 and the first two groups and three of the third. **[Client]** An unlocated TFR should carry its text, and never a 0 ft ceiling.

### Where XML and NOTAM text disagree

The text ends with a `YYMMDDHHMM-YYMMDDHHMM` or `-PERM` window in 48 of 49 (not 9/2934). It is the best check on the XML:

- **41 match exactly.** So XML times are UTC, though 22 are labelled with another zone and all 64 areas say `codeLclTime` TRUE.
- **6 have no XML start, but the text's window gives one.** 6/6924's is 2026-11-10 17:40. This is better than "since issue", which is minutes later: 17:43:43. **[Client]**
- **6/3083 writes 2400.** The text starts at 2612172400, the end of 17 December; the XML starts at 2026-12-17T00:01, a day earlier.
- **Take the window from `txtDescrUSNS`.** The last window in `txtDescrTraditional` differs in many TFRs. In 0/0367 it is the date the file was regenerated.
- **Don't read any other window in the text.** 6/3909 also lists TSA screening hours in the same form.

**This bead's 6/3002 example is wrong.** Its XML has no start, matching EFFECTIVE IMMEDIATELY. The 2026-07-07T10:00:00 belongs to Area E, whose text says EFFECTIVE 2607071000. Of the 7 TFRs that say EFFECTIVE IMMEDIATELY, 6 have no XML start, and 6/0543's matches its window.

Geometry and limits, all positions within 0.05 NM of the text except:

- **4/9383 (DC) leaves out airspace.** The text sets speed limits within 30 NM and from 30 to 60 NM. The XML has the 30 NM circle and a predefined shape named SFRA that reaches only about 15 NM. Nothing in it covers 30 to 60 NM. **[Client]**
- **4/9383's ceiling** is 17,999 ft MSL in XML and "up to but not including FL180" in text.
- **6/4971's floor** is `ALT 0` (0 ft MSL) in XML and SFC in text. Read it as the surface.
- **6/4971 and 6/2520** give a ceiling of 6000FT with no reference in text; the XML says MSL.

### Traps this bead misses

**Reading the shape**
- **Parts aren't in operator order.** 6/3909 lists its shapes SUBTR, SUBTR, BASE but its operators BASE, SUBTR, SUBTR. Join them on `codeId`; by position, a 2 NM circle becomes the base of a 30 NM TFR.
- **A subtraction can cross the edge.** 6/3909's 2 NM circles are centred 29.5 and 31.3 NM out, so they aren't holes.
- **An arc row has no point of its own,** only a centre and radius. It runs from the row before to the row after. Radii miss those points by up to 0.09 NM (6/4143).
- **One ring isn't closed:** 6/4971. Its text says TO POINT OF ORIGIN.
- **Merged circles fall short by 0.38% of the radius** (37 points; 0.10% for the 73-point one in 4/9383): 69 ft at 3 NM, 232 ft at 10 NM.
- **Exclusions live only in text:** Mexican airspace in 8 TFRs, and R-2206 when active in 6/2481. Leaving them in is the safe side.

**Reading limits and times**
- **Flight levels** are the ceiling of 10 areas and the floor of 1, written as `ALT` with unit `FL`.
- **`startTime` and `endTime` hold a date to ignore.** They mean a daily time of day. 6/3002's date falls before its own start, and 6/9800's hours (2030–0200) cross midnight UTC.
- **The local times in text can be wrong.** 5/3678 and 5/3679 use daylight time in January, and 6/2670 uses Eastern time in Puerto Rico. Use the UTC.

**Knowing what it is**
- **UAS only: 10 TFRs, and no XML field says so.** 5/3402, 5/6379, 5/6874, 5/7224, 6/0708, 6/1205, 6/1206, 6/1207, 6/3366, 6/9800. **[Client]**
- **Not every entry prohibits flight.** 1/5060, 2/8783, 6/3083 and 6/8818 are procedures or advice, and 4/9383 is a speed limit and training rule. **[Client]**
- **`txtLocalName` isn't the NOTAM number** in 23, such as "260101-261231 Brownsville Masseys". Use the list's `notam_id`.
- **A NOTAM number can repeat after ten years.** 6/8818 was issued in 2016, but its `dateIndexYear` says 2026. Put the issue date in the ID.
- **Separate TFRs can be identical:** 6/2656 and 6/2657 have the same shape, limits and times.
- **Area names skip letters or are missing.** 6/4823 has A, B, D, E.

**Loading**
- **A detail changes while its list entry doesn't.** 0/0367 was issued in 2020 and regenerated on 2026-10-02. Every detail has an `ETag` and `Last-Modified`; the list has neither, and no edition or time.
- **`created` is US Central time with no zone:** 5 or 6 hours behind `Last-Modified` in all 49.
- **8 details name a contact person and phone number,** and some repeat them in the text. Decide before serving text whole. **[Client]**
- Every file starts with a byte order mark. Go's `encoding/xml` reads it.

### Typical count, for air-1md.4

49 in December, 73 in October. A search result quotes a 28,701-byte list on 2026-07-28, about 138 TFRs at this list's bytes per entry; that is an estimate.

**Suggested minimum: 20.** 26 of the 49 are long-standing: 14 have no end, and 12 end more than three months out. A list below 20 would have lost standing TFRs. Three points can't support a shrink threshold; record the count on each load first.

### SEAMS

**It can be loaded, without an account:**
`https://services1.arcgis.com/n4Ot9Qz0t5espY4s/ArcGIS/rest/services/SEAMS_Production_View/FeatureServer/0`

It is query-only and writes GeoJSON. Its data had changed seconds before I read it. The FAA's LAANC rules (v9) tell drone service suppliers to use the SEAMS dataset for stadium times; I read those rules only as search extracts.

**Terms** (the service's own `licenseInfo`):
- It is "informational in nature", may be used with other pre-flight sources, and "is not to be considered as a sole source of information".
- The leagues own the APIs behind it, and it doesn't cover TFRs for concerts or other events.
- It has no "for public use" grant, which the FAA's Stadiums layer does have. **Whether air may republish it isn't stated.** The contact is SEAMS-Feedback@faa.gov; I haven't written to it.

**What it held:** 75 events at 54 venues, all within 0.2 NM of one of the 205 Stadiums points.

| League | Events | First and last TFR start (UTC) |
|---|---|---|
| NCAA | 34 | 2026-12-21 to 2027-01-25 |
| NFL | 29 | 2026-12-22 to 2027-01-05 |
| IndyCar | 12 | 2027-03-14 to 2027-09-05 |
| MLB, NASCAR | 0 | – |

**Its traps**
- **No event isn't no TFR.** There is no MLB, NASCAR or NFL postseason yet, so a missing event may only be unpublished. **[Client]**
- **`GAME_DATE` and `END_DATE` are the TFR's start and end,** by their aliases, not the game's.
- **The end is a placeholder until the event finishes:** 7 hours after the start, or 6 for IndyCar. The finished NFL event had 5 h 10 min.
- **`NOT SCHEDULED` appears to mean finished.** Both such events had ended.
- **Its circles have 33 points and fall up to 176 ft inside 3 NM.** Build the circle from the centre instead.
- **`latitude` and `longitude` are strings** like `94 49 51 45W`: degrees, minutes, seconds, hundredths, not padded.
- **It has no vertical limits.** 0/0367 gives up to and including 3000 ft AGL.
- **It is in a different ArcGIS organization** from the layers in air-1md.5.

### For the owner to confirm

1. **Stadiums (air-1md.13).** Recommended: serve each SEAMS event as in effect for its window, and every other Stadiums point as possibly in effect. Never read a missing event as clear.
2. **SEAMS terms.** Recommended: ask the FAA whether air may republish it before release.
3. **6/0543 and any TFR like it.** Recommended: when the text has coordinates and the XML has no shape, return it unlocated with its text and flag it. Parse the polygon from text only as its own bead.
4. **4/9383.** Recommended: possibly in effect, with its text, since its shape understates it.
5. **UAS-only and advisory TFRs.** Recommended: say so only where the text matches a named rule, and otherwise treat the TFR as applying to every aircraft.
6. **Contact names and phone numbers in the text.** Recommended: serve the text, which the FAA already publishes, and leave out the separate contact fields.

### Not verified

- **The SEAMS website and the FAA's pages about it.** `www.faa.gov` is blocked from the cloud environment. Loading doesn't need it, but reading the LAANC rules in full does. One third-party guide gives the site as `faaseams.faa.gov`.
- **How SEAMS handles a delay, a cancellation or an overrun.** I read it once.
- **Airshow, space and UAS public gathering TFRs.** The site documents them, but none was listed.
- **Whether `codeGUID` and area `codeId` survive a regenerated file.** That needs two samples.
- **The AIXM and shapefile downloads,** which may hold shapes the XML lacks.
