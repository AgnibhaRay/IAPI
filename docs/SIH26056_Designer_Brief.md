# Designer brief — SIH 2026 Idea PPT

**Send this whole file to the designer.**  
**Do not redesign the official SIH chrome.** Fill the official template only.

---

## Hard rules (from SIH)

- **Exactly 6 slides**, including title. Delete the “Important Instructions” slide.
- **Do not change** slide titles / required pointers. Only replace placeholder body text.
- **No paragraphs.** Points, cards, diagrams, infographics only.
- Canvas: **16:9** (960 × 540 pt). Keep SIH header, logo, purple team-name oval, blue footer, slide numbers.
- Team name oval: use the **registered portal name** (placeholder below until confirmed).
- Final delivery: **PDF** (portal does not accept PPT/DOC). Also send editable PPTX to the team.
- Tone: **Price Statistics / MoSPI**, not a travel-booking app. No “cheap flights”, no airplane-ticket marketplace look. No LLM / chatbot imagery.

**Placeholders to confirm with the team before lock:**

| Field | Value |
|---|---|
| Team name | `[TEAM NAME]` |
| Team ID | `[TEAM ID]` |
| Idea title (short, slide 2) | **IAPI — India Airfare Price Index** |

**Colour hint (content cards only; do not restyle SIH bars):** navy `#0F2744`, teal `#0F766E`, slate `#334155`. White cards, thin teal rules. Orange only as a small accent (matches SIH logo), not for body text.

**Icon style:** simple line icons (government / chart / database). Not 3D travel clipart.

---

## SLIDE 1 — TITLE PAGE

**Keep heading:** SMART INDIA HACKATHON 2026 / TITLE PAGE  
**Keep right-side SIH logo.**  
**Left column — fill these lines (bold labels, regular values):**

- **Problem Statement ID –** SIH26056
- **Problem Statement Title –** Development of a Real-time Airfare Price Index for India through Automated Web Scraping of Airline and Online Travel Aggregator Portals for Augmentation of the Consumer Price Index (CPI)
- **Theme –** Travel & Tourism
- **PS Category –** Software
- **Team ID –** `[TEAM ID]`
- **Team Name (Registered on portal) –** `[TEAM NAME]`

**Designer note:** Official title is long. Use 2–3 wrapped lines, 16–18 pt, not a paragraph block. Do not shorten the official PS title on this slide.

---

## SLIDE 2 — PROPOSED SOLUTION

**Top:** `[TEAM NAME]` oval · **IDEA TITLE:** IAPI — India Airfare Price Index  
**Required heading (keep wording):** Proposed Solution (Describe your Idea/Solution/Prototype)

**Layout:** 3 equal cards across the middle + 1 thin pipeline strip at the bottom. No dense text.

### Card A — What we build
**Label:** Detailed explanation  
**Bullets (max 5):**
- Automated **Airfare Price Index** for India (IAPI)
- Collects **airline-direct + OTA** fares on a locked sample
- Same “item” every day: route × cabin × lead time × weekday
- Compiles **daily / monthly** index (base = 100)
- Exports a **CPI-shaped CSV** for MoSPI (augment, not replace CPI)

### Card B — How it addresses the problem
**Label:** How it addresses the problem  
**Bullets:**
- Today: field offices copy fares **by hand**, monthly
- Fares move daily (festivals, fuel, demand) → CPI lags
- IAPI: scheduled collection, validation, audit trail
- Follows CPI 2024 rules: **21-day domestic / 60-day international**, DGCA routes
- Officers can drill **index point → quotes** (lineage)

### Card C — Innovation
**Label:** Innovation and uniqueness  
**Bullets:**
- **Index, not a fare finder** (not MakeMyTrip)
- **Jevons** (route) + **Laspeyres** (national, DGCA passenger weights)
- CPI price **excludes** OTA convenience fee (stored separately)
- Adapter pattern: scrape is prototype; production path = airline/GDS APIs
- Outliers go to **REVIEW**, not silent delete

### Bottom strip (infographic, 5 boxes, arrows):

`Lock spec` → `Collect airline + OTA` → `Clean & audit` → `Compile index` → `CPI CSV + dashboard`

**Tiny caption under strip:** Price Statistics Division tool · public list prices only · no passenger PII

---

## SLIDE 3 — TECHNICAL APPROACH

**Required heading:** TECHNICAL APPROACH  
**Keep the two official pointers as section labels.**

**Layout:** top = tech chips; bottom = 4-layer architecture diagram (this is the HLD). Do not paste the full LLD ER diagram — too small to read.

### Section 1 — Technologies to be used

**Chip row (icons + short labels):**

| Chip | Text |
|---|---|
| Go | API, jobs, index engine |
| Python + Playwright | live source adapters only |
| PostgreSQL | quotes, weights, lineage |
| Redis | jobs, rate limits |
| Next.js | officer dashboard |
| Docker Compose | one-command demo |

**Caption under chips:** Backend and index engine in Go. Live airline/OTA adapters in Python.

No hardware.

### Section 2 — Methodology and process

**Draw this 4-layer HLD (horizontal, equal boxes):**

```
1. COLLECT          2. CLEAN            3. STORE             4. PUBLISH
Scheduler           Spec mapper         Quotes (immutable)   Jevons (route)
Adapters:           Validator           Raw payload hash     Laspeyres (national)
 airline | OTA      Outlier → REVIEW    DGCA weights         API + dashboard
 GDS | mock         Missing → 7-day CF  Audit log            CPI CSV
```

**Right mini-card (formula, 3 lines only):**
- Elementary: **Jevons** (geometric mean of price relatives)
- Aggregate: **Laspeyres** with DGCA passenger shares
- CPI price = base + taxes + fuel + airport · **not** OTA fee

**Footer micro-line:** Official cells: domestic 21 days · international 60 days, direct · sample ~20 domestic + 5 international city-pairs

---

## SLIDE 4 — FEASIBILITY AND VIABILITY

**Required heading:** FEASIBILITY AND VIABILITY  
**Layout:** 3 columns matching the 3 official pointers. Traffic-light or teal check / amber warn icons.

### Column 1 — Feasibility of the idea
- CPI already includes airfares — we **automate an existing item**
- Spec is published (Expert Group, CPI 2024)
- Weights are **public DGCA** city-pair traffic
- Demo does not need ministry login or live bookings
- 6-person split: stats · backend · collectors · UI · data · pitch
- Mock 60–90 day fixtures + **2–3 live cells** is enough for SIH

### Column 2 — Challenges and risks
- OTA bot-walls / ToS / captcha on demo day
- Jury may see a **travel app**, not a statistical product
- Fares are unstable products (baggage, branded fares)
- Scraping is not a national-scale production design
- Thin route sample if poorly weighted

### Column 3 — How we overcome them
- **Mock-first:** fixtures are system of record; live fetch is bonus
- Locked spec + PSD labelling + CPI CSV on every demo
- Economy one-way only; reject promo / spec mismatch
- Adapters now; write-up proposes **licensed airline/GDS APIs**
- Weight by DGCA; top corridors (e.g. DEL–BOM) dominate honestly
- Carry-forward max 7 days; coverage flag if &lt; 85%

**Bottom one-liner bar:** Feasible as a MoSPI **pilot**. Not a claim to replace official CPI compilation.

---

## SLIDE 5 — IMPACT AND BENEFITS

**Required heading:** IMPACT AND BENEFITS  
**Layout:** left = target audience (4 small cards); right = benefits stacked as Social / Economic / Institutional.

### Left — Potential impact on the target audience

| Who | Impact |
|---|---|
| **MoSPI Price Statistics Division** | High-frequency airfare series + ingest file |
| **Field enumerators / SROs** | Less manual website copy-paste; review queue instead |
| **RBI / policy users of CPI** | Faster read on a volatile CPI item (air travel) |
| **Researchers / public** | Transparent aggregate index (not live OTA dumps) |

### Right — Benefits of the solution

**Social**
- Fairer inflation picture for a service households actually buy
- Same ticket spec for everyone — no hidden promo mix

**Economic**
- Earlier signal of fare spikes (festivals, disruptions)
- Airline vs OTA **spread** visible for market transparency
- Better input for a service that now **moves headline CPI**

**Institutional / environmental (light)**
- Audit trail: every index point is reproducible
- Digital collection reduces repeated field lookups
- Aligns India with BLS / Statistics Canada airfare practice

**Do not claim:** we will change national CPI next month; we book tickets; we predict the cheapest day to fly.

---

## SLIDE 6 — RESEARCH AND REFERENCES

**Required heading:** RESEARCH AND REFERENCES  
**Layout:** 2 columns of short citations (title + org + what we took). URLs in 9–10 pt, clickable in PDF.

**Left**
1. **MoSPI** — *Report of the Expert Group on Comprehensive Updation of the CPI* (CPI 2024). Airfare from online platforms; **21-day domestic / 60-day international**; DGCA popular routes.  
   `https://www.mospi.gov.in`
2. **MoSPI** — CPI 2024 metadata / FAQs: airfares collected from well-known online platforms.  
   `https://www.mospi.gov.in`
3. **DGCA** — City-pair domestic passenger statistics (index **weights**).  
   `https://www.dgca.gov.in`

**Right**
4. **ILO / IMF** — *Consumer Price Index Manual: Concepts and Methods* (2020). **Jevons** at elementary level; Laspeyres-type CPI.  
   `https://www.ilo.org`
5. **U.S. BLS** — *Measuring Price Change in the CPI: Airline Fares*. Fixed lead time + **day of week**.  
   `https://www.bls.gov/cpi/factsheets/airline-fares.htm`
6. **Statistics Canada** — Air transportation index: web collection, then **daily API** (production path we propose).  
   `https://www150.statcan.gc.ca`

**Bottom caption:** IAPI follows published official-statistics practice. Scraping is the SIH prototype collector, not the long-term MoSPI architecture.

---

## What NOT to put on any slide

- Full LLD ER diagram, API route table, or 10-box mermaid
- Screenshots of MakeMyTrip / booking UIs
- “AI/ML powered” as the headline (optional nowcast only if space — **omit on idea PPT**)
- Palantir or unrelated vendors
- Team photos (not required for idea round)
- Slide 7 instructions

## Handoff checklist for designer

1. Start from official `SIH2026-IDEA-Presentation` template (not a blank deck).
2. Fill slides 1–6 only using copy above.
3. Slide 3 diagram = 4 layers (Collect → Clean → Store → Publish).
4. Slide 2 bottom pipeline = 5 steps.
5. Export **PDF + PPTX**. PDF is what goes on sih.gov.in.
6. Send a proof before lock so the team can drop in Team ID / Team Name.
