# Presenter brief — SIH 2026 Idea PPT

**Who this is for:** the person who will present the 6-slide idea deck (SIH26056).  
**How to use:** read once the night before; keep this open for Q&A. Do not read slides aloud.

**Problem:** SIH26056 — Real-time Airfare Price Index for India (airline + OTA) to **augment CPI**  
**Sponsor:** MoSPI, Price Statistics Division  
**Idea title:** IAPI — India Airfare Price Index  
**Theme / category:** Travel & Tourism · Software

---

## 1. The story in 20 seconds

Open with this, then click to slide 2:

> CPI already prices airfares — but field offices copy them by hand, once a month, while fares move every day. **IAPI is an official-statistics pipeline**, not a booking app. We lock the same ticket spec every day, collect airline-direct and OTA list prices, compile a Jevons + Laspeyres index, and give MoSPI a CPI-shaped CSV they can use to **augment** the airfare item — not replace CPI.

If you remember only three things: **index, not MakeMyTrip** · **augment, not replace** · **scrape is prototype, APIs are production**.

---

## 2. Who you are talking to

Jury is SIH + a MoSPI-shaped problem. They care whether this looks like **Price Statistics**, not a travel startup.

| They want to hear | They do not want to hear |
|---|---|
| CPI 2024 already has this item | “Cheap flights” / “best time to book” |
| 21-day domestic / 60-day international | “AI/ML powered” as the headline |
| DGCA passenger weights | We will change national CPI next month |
| Audit trail: index point → raw quotes | Screenshots of MakeMyTrip checkout |
| Feasible MoSPI **pilot** | We scrape every OTA at national scale |

Tone: calm, statistical, government. Speak like a PSD briefing, not a product pitch.

---

## 3. Timing (aim 4–5 minutes, 6 slides)

| Slide | Time | Job |
|---|---|---|
| 1 Title | 15–20 s | ID, title, team. Do not read the long PS title word-for-word. |
| 2 Proposed solution | ~70 s | What it is, why it exists, why it is not a fare finder. |
| 3 Technical approach | ~70 s | Stack in one breath; walk Collect → Clean → Store → Publish. |
| 4 Feasibility | ~50 s | Mock-first demo; risks named; mitigations. |
| 5 Impact | ~40 s | MoSPI / enumerators / RBI — then social / economic / institutional. |
| 6 References | ~25 s | “We followed published practice.” Name 2–3 sources. Stop. |

**If you are cut at 3 minutes:** skip slide 6 citations (they can read them) and compress slide 5 to one sentence. Do not skip slide 2 or 3.

**Close (10 s):** *IAPI is a MoSPI pilot tool: high-frequency, specification-locked airfares, with a path from prototype collectors to licensed airline/GDS APIs.*

---

## 4. Slide-by-slide — what to *say*

### Slide 1 — Title

“Problem SIH26056, Travel and Tourism, software. We propose **IAPI, the India Airfare Price Index**, for MoSPI’s Price Statistics Division.”

Do not recite the full official title. Point at it: “That’s the official statement — real-time airfare index to **augment CPI**.”

---

### Slide 2 — Proposed solution

**Card A — What we build**  
We collect airline-direct and OTA fares on a **locked sample**. Same item every day: route × cabin × lead time × weekday. We compile a daily and monthly index, base 100, and export a **CPI-shaped CSV**.

**Card B — Why it matters**  
Today SROs copy fares by hand, monthly. Fares jump on festivals, fuel, and demand — so CPI lags. We follow the published CPI 2024 rules: **21-day domestic, 60-day international**, DGCA popular routes. An officer can drill **any index point back to the quotes**.

**Card C — Innovation**  
This is an **index, not a fare finder**. Jevons at route level, Laspeyres nationally with DGCA passenger weights. CPI price is base + taxes + fuel + airport — **OTA convenience fee is stored separately, not in the CPI price**. Scraping is the SIH collector; production is adapters onto airline/GDS APIs. Outliers go to **REVIEW**, we do not silently drop them.

**Pipeline strip:** Lock spec → collect → clean and audit → compile → CPI CSV and dashboard.

**One line under it:** Public list prices only. No passenger PII.

---

### Slide 3 — Technical approach

**Stack (do not list every chip slowly):**  
Go owns the API, jobs, and **index engine**. Python + Playwright only for live airline/OTA adapters. PostgreSQL for quotes and lineage, Redis for jobs, Next.js for the officer dashboard, Docker Compose for a one-command demo. **The index engine never talks to a website.**

**Walk the four layers left to right:**

1. **Collect** — scheduler + adapters (airline, OTA, GDS, or mock).  
2. **Clean** — map to the locked spec; validate; outliers to REVIEW; missing cells use a **7-day carry-forward**.  
3. **Store** — quotes are immutable; raw payload is hashed; DGCA weights; audit log.  
4. **Publish** — Jevons per route, Laspeyres national, API + dashboard + CPI CSV.

**Formula card, in plain language:**  
- **Jevons** = geometric mean of price relatives — the ILO elementary formula when you do not have expenditure weights below the route.  
- **Laspeyres** = national aggregate using DGCA passenger shares, so Delhi–Mumbai counts more than a thin spoke.  
- Official cells: domestic **21 days**, international **60 days**, direct, economy one-way. Sample about **20 domestic + 5 international** city-pairs.

---

### Slide 4 — Feasibility and viability

**Feasible because** we are automating an item **already in CPI**, not inventing a new one. Spec is published. Weights are public DGCA traffic. Demo does not need ministry login. Fixtures for 60–90 days plus **2–3 live cells** is enough for SIH.

**Risks — name them before they do:** bot-walls and ToS on demo day; jury may think this is a travel app; fares are messy products (baggage, branded fares); scraping is not a national production design.

**How we handle that:** mock is the system of record; live fetch is bonus. Locked spec, PSD labelling, CPI CSV on every demo. Economy one-way only; reject promo and spec mismatch. Write-up proposes **licensed APIs**. Coverage flag if we are under 85%. Carry-forward capped at 7 days.

**Bottom line:** feasible as a MoSPI **pilot**. We are not claiming to replace official CPI compilation.

---

### Slide 5 — Impact and benefits

**Who:** PSD gets a high-frequency series and an ingest file. Enumerators stop copy-pasting websites and work a review queue. RBI and other CPI users get a faster read on a volatile item. Researchers get an aggregate index — not live OTA dumps.

**Social:** a fairer inflation picture for a service households actually buy; same ticket spec for everyone.  
**Economic:** earlier signal of fare spikes; airline vs OTA **spread** for transparency.  
**Institutional:** every index point is reproducible; aligns with BLS and Statistics Canada practice.

**Do not claim:** we book tickets; we predict the cheapest day to fly; we change national CPI next month.

---

### Slide 6 — Research and references

“We did not invent the rules. We followed them.”

Pick **three** out loud:

1. **MoSPI Expert Group / CPI 2024** — online platforms, 21 / 60 day lead times, DGCA routes.  
2. **ILO / IMF CPI Manual 2020** — Jevons elementary, Laspeyres-type CPI.  
3. **U.S. BLS airline fares** — fixed lead time and day of week.  
   (If asked: Statistics Canada moved from web collection to a **daily API** — that is our production path.)

Close: *Scraping is the SIH prototype collector, not the long-term MoSPI architecture.*

---

## 5. Phrases to use vs never use

**Use**

- Augment CPI / sit beside the official airfare item  
- Locked specification / comparable item  
- Price Statistics Division / officers / enumerators  
- Public list prices / no PII  
- Pilot / prototype collectors / licensed APIs  
- Lineage / audit / REVIEW queue  

**Never use**

- Cheap flights, deals, “when should I book”  
- We replace CPI  
- AI-powered / chatbot / LLM (not this product)  
- We scrape India at production scale  
- MakeMyTrip competitor / travel marketplace  

---

## 6. Likely jury questions (answer in 2–3 sentences)

**“Isn’t this just scraping MakeMyTrip?”**  
Scraping is only the SIH collector. The product is the locked spec, validation, Jevons/Laspeyres engine, and CPI CSV. Production path is airline/GDS APIs with the **same quote schema**. The index engine never parses HTML.

**“Will this go into official CPI?”**  
No. We **augment**. IAPI does not write into MoSPI’s CPI database. PSD can ingest the file or use it as a high-frequency check.

**“Why 21 and 60 days?”**  
Those are **CPI 2024** official cells from the Expert Group — not our invention. Extra lead times (7/14/30) can exist for research; they stay out of the official AAPI-D / AAPI-I series.

**“Why Jevons then Laspeyres?”**  
Below the route we do not have expenditure weights, so ILO recommends Jevons (geometric mean of price relatives). Nationally we have DGCA passenger shares, so Laspeyres — Delhi–Mumbai is not treated equal to a thin route.

**“What if the website is down on demo day?”**  
Mock fixtures are the system of record. Charts run on 60–90 days of fixtures. Live fetch on 2–3 cells is a bonus, not a dependency.

**“How do you stop comparing different products?”**  
Economy, adult, one-way, fixed lead time and weekday. Reject student/defence/corporate/promo. OTA convenience fee stored separately, excluded from the CPI price.

**“Sample too small?”**  
Top metro corridors dominate DGCA traffic. A 15–25 route sample is statistically honest for a pilot. Nationwide 3,000-route coverage is **out of SIH scope** — we describe it, we do not claim we built it.

**“Legal / ToS?”**  
Rate limits, backoff, research UA. We state clearly that scraping is prototype. Long-term: licensed APIs, as Statistics Canada did.

**“Do you store passenger data?”**  
No. Public list prices only. No names, cards, emails.

**“Airline vs OTA — which price is CPI?”**  
CPI-style price is all-in fare without the OTA convenience fee. We still publish airline-only, OTA-only, and a **spread** series so the fee is visible, not hidden.

---

## 7. If they ask for a demo (idea round may not have one)

Show, in this order:

1. Locked spec visible (21-day DEL–BOM economy, Tuesday).  
2. Airline quote and OTA quote for the **same cell**, fee split.  
3. Index moving on a known event (e.g. Diwali fixture).  
4. Download monthly **CPI-like CSV**.  
5. Click an index point → quotes that produced it.

If live fetch fails: stay on fixtures. Say it out loud: “Fixtures are the compilation source; live is health-check.”

---

## 8. 30-second backup (if you only get a wrap-up slot)

> IAPI automates the airfare item already in CPI 2024. Same spec every day — 21-day domestic, 60-day international — airline and OTA list prices, Jevons at route level, Laspeyres with DGCA weights, CSV for MoSPI. Prototype collectors for SIH; licensed APIs for production. We augment CPI. We do not replace it.

---

## 9. Numbers you can safely say

| Fact | Number |
|---|---|
| Official domestic lead | 21 days |
| Official international lead | 60 days |
| Demo sample | ~20 domestic + 5 international city-pairs |
| Carry-forward cap | 7 days |
| Coverage flag | < 85% cells accepted |
| SIH demo data | 60–90 days fixtures + 2–3 live cells |
| CPI price | base + taxes + fuel + airport · **not** OTA fee |

Do not invent other statistics. If you do not know, say “that is in the methodology note / HLD.”

---

## 10. Night-before checklist

- [ ] Team name and Team ID on slide 1 match the portal  
- [ ] You can say Jevons vs Laspeyres without looking at the formula  
- [ ] You can say why 21 / 60 exist (MoSPI, not us)  
- [ ] You can name three references: CPI 2024, ILO manual, BLS  
- [ ] Opening line rehearsed once out loud  
- [ ] You will not call it a travel app, even as a joke
