#!/usr/bin/env python3
"""Generate the SIH26056 IAPI presenter brief PDF (idea-PPT speaking notes)."""

from pathlib import Path

from reportlab.lib.colors import Color, HexColor, white
from reportlab.lib.enums import TA_CENTER, TA_JUSTIFY, TA_LEFT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    BaseDocTemplate,
    Frame,
    KeepTogether,
    NextPageTemplate,
    PageBreak,
    PageTemplate,
    Paragraph,
    Spacer,
    Table,
    TableStyle,
    Flowable,
)

FONT_DIR = Path("/System/Library/Fonts/Supplemental")
pdfmetrics.registerFont(TTFont("Georgia", str(FONT_DIR / "Georgia.ttf")))
pdfmetrics.registerFont(TTFont("Georgia-Bold", str(FONT_DIR / "Georgia Bold.ttf")))
pdfmetrics.registerFont(TTFont("Arial", str(FONT_DIR / "Arial.ttf")))
pdfmetrics.registerFont(TTFont("Arial-Bold", str(FONT_DIR / "Arial Bold.ttf")))
pdfmetrics.registerFont(TTFont("Arial-Italic", str(FONT_DIR / "Arial Italic.ttf")))
pdfmetrics.registerFont(TTFont("Arial-BoldItalic", str(FONT_DIR / "Arial Bold Italic.ttf")))

NAVY = HexColor("#0F2744")
NAVY_MID = HexColor("#1A3A5C")
TEAL = HexColor("#0F766E")
TEAL_SOFT = HexColor("#CCFBF1")
SLATE = HexColor("#334155")
MUTED = HexColor("#64748B")
LINE = HexColor("#CBD5E1")
PAPER = HexColor("#F8FAFC")
AMBER = HexColor("#9A3412")
AMBER_BG = HexColor("#FFF7ED")
RED_SOFT = HexColor("#FEF2F2")
RED_ACCENT = HexColor("#991B1B")

PAGE_W, PAGE_H = A4
MARGIN_L = 18 * mm
MARGIN_R = 18 * mm
MARGIN_T = 22 * mm
MARGIN_B = 18 * mm


class HLine(Flowable):
    def __init__(self, color=TEAL, thickness=1.2, width=None, space_before=2, space_after=8):
        super().__init__()
        self.color = color
        self.thickness = thickness
        self._width = width
        self.space_before = space_before
        self.space_after = space_after
        self.height = thickness + space_before + space_after
        self.keepWithNext = 1

    def wrap(self, aw, ah):
        self.width = self._width or aw
        return self.width, self.height

    def draw(self):
        self.canv.setStrokeColor(self.color)
        self.canv.setLineWidth(self.thickness)
        y = self.space_after
        self.canv.line(0, y, self.width, y)


class Callout(Flowable):
    def __init__(self, title, body, width, kind="info"):
        super().__init__()
        self.title = title
        self.body = body
        self.box_width = width
        self.kind = kind
        if kind == "warn":
            self.bg, self.accent, self.title_c = AMBER_BG, AMBER, AMBER
        elif kind == "stop":
            self.bg, self.accent, self.title_c = RED_SOFT, RED_ACCENT, RED_ACCENT
        else:
            self.bg, self.accent, self.title_c = TEAL_SOFT, TEAL, NAVY

    def _inner(self, w):
        styles = build_styles()
        title = Paragraph(
            f"<b>{self.title}</b>",
            ParagraphStyle(
                "call_t",
                parent=styles["body"],
                textColor=self.title_c,
                fontName="Arial-Bold",
                fontSize=9,
                leading=12,
                spaceAfter=3,
            ),
        )
        body = Paragraph(
            self.body,
            ParagraphStyle(
                "call_b",
                parent=styles["body"],
                fontSize=9,
                leading=12.5,
                textColor=SLATE,
            ),
        )
        t = Table([[title], [body]], colWidths=[w - 10])
        t.setStyle(
            TableStyle(
                [
                    ("LEFTPADDING", (0, 0), (-1, -1), 0),
                    ("RIGHTPADDING", (0, 0), (-1, -1), 0),
                    ("TOPPADDING", (0, 0), (-1, -1), 0),
                    ("BOTTOMPADDING", (0, 0), (-1, -1), 0),
                    ("VALIGN", (0, 0), (-1, -1), "TOP"),
                ]
            )
        )
        return t

    def wrap(self, aw, ah):
        inner_w = self.box_width or aw
        inner = self._inner(inner_w - 16)
        iw, ih = inner.wrap(inner_w - 16, ah)
        self._inner_flow = inner
        self.width = inner_w
        self.height = ih + 16
        return self.width, self.height

    def draw(self):
        self.canv.setFillColor(self.bg)
        self.canv.setStrokeColor(self.accent)
        self.canv.setLineWidth(0.6)
        self.canv.roundRect(0, 0, self.width, self.height, 4, fill=1, stroke=1)
        self.canv.setFillColor(self.accent)
        self.canv.rect(0, 0, 3.2, self.height, fill=1, stroke=0)
        self._inner_flow.drawOn(self.canv, 10, 8)


class QuoteBar(Flowable):
    def __init__(self, text, width):
        super().__init__()
        self.text = text
        self.box_width = width

    def wrap(self, aw, ah):
        inner_w = (self.box_width or aw) - 16
        body = Paragraph(
            self.text,
            ParagraphStyle(
                "quote",
                fontName="Georgia",
                fontSize=9.5,
                leading=13.6,
                textColor=NAVY,
                alignment=TA_LEFT,
            ),
        )
        self._p = body
        iw, ih = body.wrap(inner_w, ah)
        self.width = self.box_width or aw
        self.height = ih + 16
        return self.width, self.height

    def draw(self):
        self.canv.setFillColor(PAPER)
        self.canv.setStrokeColor(TEAL)
        self.canv.setLineWidth(0.4)
        self.canv.roundRect(0, 0, self.width, self.height, 3, fill=1, stroke=1)
        self.canv.setFillColor(TEAL)
        self.canv.rect(0, 0, 4, self.height, fill=1, stroke=0)
        self._p.drawOn(self.canv, 12, 8)


def build_styles():
    getSampleStyleSheet()
    return {
        "cover_kicker": ParagraphStyle(
            "cover_kicker",
            fontName="Arial-Bold",
            fontSize=9,
            leading=12,
            textColor=TEAL,
            alignment=TA_LEFT,
            spaceAfter=6,
        ),
        "cover_title": ParagraphStyle(
            "cover_title",
            fontName="Georgia-Bold",
            fontSize=26,
            leading=31,
            textColor=white,
            alignment=TA_LEFT,
            spaceAfter=8,
        ),
        "cover_sub": ParagraphStyle(
            "cover_sub",
            fontName="Arial",
            fontSize=11,
            leading=16,
            textColor=HexColor("#CBD5E1"),
            alignment=TA_LEFT,
        ),
        "h1": ParagraphStyle(
            "h1",
            fontName="Georgia-Bold",
            fontSize=15,
            leading=19,
            textColor=NAVY,
            spaceBefore=4,
            spaceAfter=4,
            keepWithNext=True,
        ),
        "h2": ParagraphStyle(
            "h2",
            fontName="Arial-Bold",
            fontSize=11,
            leading=14,
            textColor=TEAL,
            spaceBefore=9,
            spaceAfter=3,
            keepWithNext=True,
        ),
        "h3": ParagraphStyle(
            "h3",
            fontName="Arial-Bold",
            fontSize=10,
            leading=13,
            textColor=NAVY,
            spaceBefore=7,
            spaceAfter=2,
            keepWithNext=True,
        ),
        "body": ParagraphStyle(
            "body",
            fontName="Arial",
            fontSize=9.5,
            leading=13.3,
            textColor=SLATE,
            alignment=TA_JUSTIFY,
            spaceAfter=5,
        ),
        "body_left": ParagraphStyle(
            "body_left",
            fontName="Arial",
            fontSize=9.5,
            leading=13.3,
            textColor=SLATE,
            alignment=TA_LEFT,
            spaceAfter=5,
        ),
        "bullet": ParagraphStyle(
            "bullet",
            fontName="Arial",
            fontSize=9.5,
            leading=13.1,
            textColor=SLATE,
            leftIndent=12,
            spaceAfter=2,
        ),
        "script": ParagraphStyle(
            "script",
            fontName="Arial-Italic",
            fontSize=9.5,
            leading=13.4,
            textColor=NAVY,
            alignment=TA_LEFT,
            spaceAfter=4,
            leftIndent=4,
        ),
        "caption": ParagraphStyle(
            "caption",
            fontName="Arial-Italic",
            fontSize=8,
            leading=11,
            textColor=MUTED,
            spaceBefore=1,
            spaceAfter=6,
            alignment=TA_CENTER,
        ),
        "th": ParagraphStyle(
            "th",
            fontName="Arial-Bold",
            fontSize=8,
            leading=11,
            textColor=white,
            alignment=TA_LEFT,
        ),
        "td": ParagraphStyle(
            "td",
            fontName="Arial",
            fontSize=8,
            leading=11,
            textColor=SLATE,
            alignment=TA_LEFT,
        ),
        "td_b": ParagraphStyle(
            "td_b",
            fontName="Arial-Bold",
            fontSize=8,
            leading=11,
            textColor=NAVY,
            alignment=TA_LEFT,
        ),
        "small": ParagraphStyle(
            "small",
            fontName="Arial",
            fontSize=8.5,
            leading=12,
            textColor=MUTED,
            alignment=TA_LEFT,
            spaceAfter=4,
        ),
        "toc_item": ParagraphStyle(
            "toc_item",
            fontName="Arial",
            fontSize=10,
            leading=15,
            textColor=SLATE,
        ),
    }


def p(text, style="body"):
    return Paragraph(text, build_styles()[style])


def bullets(items):
    style = build_styles()["bullet"]
    return [Paragraph(f"•  {item}", style) for item in items]


def make_table(headers, rows, col_widths, bold_first=True):
    th, td, td_b = build_styles()["th"], build_styles()["td"], build_styles()["td_b"]
    data = [[Paragraph(h, th) for h in headers]]
    for row in rows:
        cells = []
        for j, val in enumerate(row):
            cells.append(Paragraph(str(val), td_b if (bold_first and j == 0) else td))
        data.append(cells)
    t = Table(data, colWidths=col_widths, repeatRows=1)
    style_cmds = [
        ("BACKGROUND", (0, 0), (-1, 0), NAVY),
        ("TEXTCOLOR", (0, 0), (-1, 0), white),
        ("FONTNAME", (0, 0), (-1, 0), "Arial-Bold"),
        ("FONTSIZE", (0, 0), (-1, -1), 8),
        ("ALIGN", (0, 0), (-1, 0), "LEFT"),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("LEFTPADDING", (0, 0), (-1, -1), 6),
        ("RIGHTPADDING", (0, 0), (-1, -1), 6),
        ("TOPPADDING", (0, 0), (-1, -1), 5),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 5),
        ("GRID", (0, 0), (-1, -1), 0.3, LINE),
        ("BACKGROUND", (0, 1), (-1, -1), white),
    ]
    for i in range(1, len(data)):
        if i % 2 == 0:
            style_cmds.append(("BACKGROUND", (0, i), (-1, i), PAPER))
    t.setStyle(TableStyle(style_cmds))
    return t


def cover_page(canvas, doc):
    canvas.saveState()
    canvas.setFillColor(NAVY)
    canvas.rect(0, 0, PAGE_W, PAGE_H, fill=1, stroke=0)
    canvas.setFillColor(TEAL)
    canvas.rect(0, 0, 8, PAGE_H, fill=1, stroke=0)
    canvas.setFillColor(HexColor("#164E63"))
    canvas.rect(0, PAGE_H - 28, PAGE_W, 28, fill=1, stroke=0)
    canvas.setFillColor(white)
    canvas.setFont("Arial-Bold", 8)
    canvas.drawString(22 * mm, PAGE_H - 17, "SMART INDIA HACKATHON  2026")
    canvas.setFont("Arial", 8)
    canvas.drawRightString(PAGE_W - 18 * mm, PAGE_H - 17, "SOFTWARE  ·  TRAVEL & TOURISM")
    canvas.setFillColor(TEAL)
    canvas.rect(0, 42, PAGE_W, 28, fill=1, stroke=0)
    canvas.setFillColor(white)
    canvas.setFont("Arial", 8)
    canvas.drawString(
        22 * mm,
        53,
        "Internal presenter brief  ·  Not an official MoSPI document  ·  For the pitch teammate",
    )
    canvas.restoreState()


def inner_page(canvas, doc):
    canvas.saveState()
    canvas.setFillColor(NAVY)
    canvas.rect(0, PAGE_H - 12 * mm, PAGE_W, 12 * mm, fill=1, stroke=0)
    canvas.setFillColor(TEAL)
    canvas.rect(0, PAGE_H - 12 * mm, PAGE_W, 1.4, fill=1, stroke=0)
    canvas.setFillColor(white)
    canvas.setFont("Arial", 7.5)
    canvas.drawString(MARGIN_L, PAGE_H - 7.5 * mm, "SIH26056  ·  India Airfare Price Index (IAPI)")
    canvas.drawRightString(PAGE_W - MARGIN_R, PAGE_H - 7.5 * mm, "Presenter brief")
    canvas.setFillColor(PAPER)
    canvas.rect(0, 0, PAGE_W, 12 * mm, fill=1, stroke=0)
    canvas.setStrokeColor(LINE)
    canvas.setLineWidth(0.4)
    canvas.line(MARGIN_L, 12 * mm, PAGE_W - MARGIN_R, 12 * mm)
    canvas.setFillColor(MUTED)
    canvas.setFont("Arial", 7.5)
    canvas.drawString(MARGIN_L, 5.5 * mm, "6-slide idea PPT  ·  Speak this, do not read the slides")
    canvas.drawRightString(PAGE_W - MARGIN_R, 5.5 * mm, f"{doc.page}")
    canvas.restoreState()


def build_story():
    s = build_styles()
    content_w = PAGE_W - MARGIN_L - MARGIN_R
    story = []

    story.append(Spacer(1, 38 * mm))
    story.append(Paragraph("PROBLEM STATEMENT  SIH26056", s["cover_kicker"]))
    story.append(Spacer(1, 4 * mm))
    story.append(Paragraph("Presenter brief<br/>for the idea PPT", s["cover_title"]))
    story.append(Spacer(1, 3 * mm))
    story.append(
        Paragraph(
            "Speaking notes, timing, and jury Q&amp;A for the teammate<br/>"
            "who will present IAPI — India Airfare Price Index.",
            s["cover_sub"],
        )
    )
    story.append(Spacer(1, 14 * mm))

    meta = [
        ["Sponsor", "MoSPI  ·  Price Statistics Division"],
        ["Idea title", "IAPI — India Airfare Price Index"],
        ["Deck", "Official 6-slide SIH idea template (PDF on portal)"],
        ["How to use", "Read once the night before. Keep this open for Q&amp;A."],
        ["Document", "Presenter brief  ·  v1.0  ·  28 August 2026"],
    ]
    meta_l = ParagraphStyle("ml", fontName="Arial-Bold", fontSize=8.5, leading=12, textColor=TEAL)
    meta_r = ParagraphStyle("mr", fontName="Arial", fontSize=8.5, leading=12, textColor=white)
    meta_data = [[Paragraph(a, meta_l), Paragraph(b, meta_r)] for a, b in meta]
    mt = Table(meta_data, colWidths=[38 * mm, content_w - 38 * mm])
    mt.setStyle(
        TableStyle(
            [
                ("VALIGN", (0, 0), (-1, -1), "TOP"),
                ("LEFTPADDING", (0, 0), (-1, -1), 0),
                ("RIGHTPADDING", (0, 0), (-1, -1), 0),
                ("TOPPADDING", (0, 0), (-1, -1), 3),
                ("BOTTOMPADDING", (0, 0), (-1, -1), 3),
                ("LINEBELOW", (0, 0), (-1, -2), 0.25, HexColor("#2A4A6A")),
            ]
        )
    )
    story.append(mt)
    story.append(NextPageTemplate("inner"))
    story.append(PageBreak())

    # ----- How to use -----
    story.append(Paragraph("How to use this note", s["h1"]))
    story.append(HLine())
    story.append(
        p(
            "This is for the person walking the 6-slide idea deck. It is not a redesign of the PPT. "
            "Do not read slides aloud. Speak the lines below, then take questions from section 6."
        )
    )
    story.append(
        Callout(
            "If you remember only three things",
            "<b>Index, not MakeMyTrip</b>  ·  <b>Augment CPI, not replace it</b>  ·  "
            "<b>Scraping is the SIH prototype; licensed airline/GDS APIs are production.</b>",
            content_w,
        )
    )
    story.append(Spacer(1, 3 * mm))
    story.append(
        p(
            "Jury is SIH plus a MoSPI-shaped problem. They care whether this looks like "
            "<b>Price Statistics</b>, not a travel startup. Tone: calm, statistical, government."
        )
    )

    # ----- 1 Opening -----
    story.append(Paragraph("1.  The 20-second open", s["h1"]))
    story.append(HLine())
    story.append(p("Say this on slide 1, then click to slide 2."))
    story.append(
        QuoteBar(
            "CPI already prices airfares — but field offices copy them by hand, once a month, "
            "while fares move every day. IAPI is an official-statistics pipeline, not a booking app. "
            "We lock the same ticket spec every day, collect airline-direct and OTA list prices, "
            "compile a Jevons + Laspeyres index, and give MoSPI a CPI-shaped CSV they can use to "
            "<b>augment</b> the airfare item — not replace CPI.",
            content_w,
        )
    )
    story.append(Spacer(1, 3 * mm))
    story.append(
        Callout(
            "30-second backup (if you only get a wrap-up slot)",
            "IAPI automates the airfare item already in CPI 2024. Same spec every day — 21-day domestic, "
            "60-day international — airline and OTA list prices, Jevons at route level, Laspeyres with "
            "DGCA weights, CSV for MoSPI. Prototype collectors for SIH; licensed APIs for production. "
            "We augment CPI. We do not replace it.",
            content_w,
        )
    )

    # ----- 2 Audience -----
    story.append(Paragraph("2.  Who you are talking to", s["h1"]))
    story.append(HLine())
    story.append(
        make_table(
            ["They want to hear", "They do not want to hear"],
            [
                ["CPI 2024 already has this item", "“Cheap flights” / “best time to book”"],
                ["21-day domestic / 60-day international", "“AI/ML powered” as the headline"],
                ["DGCA passenger weights", "We will change national CPI next month"],
                ["Audit trail: index point → raw quotes", "Screenshots of MakeMyTrip checkout"],
                ["Feasible MoSPI <b>pilot</b>", "We scrape every OTA at national scale"],
            ],
            [content_w * 0.50, content_w * 0.50],
            bold_first=False,
        )
    )

    # ----- 3 Timing -----
    story.append(Paragraph("3.  Timing — aim 4–5 minutes", s["h1"]))
    story.append(HLine())
    story.append(
        make_table(
            ["Slide", "Time", "Your job"],
            [
                ["1 Title", "15–20 s", "ID, title, team. Do <b>not</b> read the long PS title word-for-word."],
                ["2 Proposed solution", "~70 s", "What it is, why it exists, why it is not a fare finder."],
                ["3 Technical approach", "~70 s", "Stack in one breath; walk Collect → Clean → Store → Publish."],
                ["4 Feasibility", "~50 s", "Mock-first demo; name risks before they do."],
                ["5 Impact", "~40 s", "MoSPI / enumerators / RBI, then social / economic / institutional."],
                ["6 References", "~25 s", "“We followed published practice.” Name 2–3 sources. Stop."],
            ],
            [content_w * 0.26, content_w * 0.14, content_w * 0.60],
        )
    )
    story.append(Spacer(1, 2 * mm))
    story.append(
        p(
            "<b>If you are cut at 3 minutes:</b> skip slide 6 (they can read citations) and compress "
            "slide 5 to one sentence. Do not skip slide 2 or 3."
        )
    )
    story.append(
        p(
            "<b>Close (10 s):</b> <i>IAPI is a MoSPI pilot tool: high-frequency, specification-locked "
            "airfares, with a path from prototype collectors to licensed airline/GDS APIs.</i>"
        )
    )

    # ----- 4 Script -----
    story.append(Paragraph("4.  Slide-by-slide — what to say", s["h1"]))
    story.append(HLine())

    story.append(Paragraph("Slide 1 — Title", s["h2"]))
    story.append(
        p(
            "“Problem SIH26056, Travel and Tourism, software. We propose <b>IAPI, the India Airfare "
            "Price Index</b>, for MoSPI’s Price Statistics Division.”",
            "script",
        )
    )
    story.append(
        p(
            "Do not recite the full official title. Point at it: “That’s the official statement — "
            "real-time airfare index to <b>augment CPI</b>.”"
        )
    )

    story.append(Paragraph("Slide 2 — Proposed solution", s["h2"]))
    story.append(Paragraph("Card A — What we build", s["h3"]))
    story.append(
        p(
            "We collect airline-direct and OTA fares on a <b>locked sample</b>. Same item every day: "
            "route × cabin × lead time × weekday. We compile a daily and monthly index, base 100, "
            "and export a <b>CPI-shaped CSV</b>."
        )
    )
    story.append(Paragraph("Card B — Why it matters", s["h3"]))
    story.append(
        p(
            "Today SROs copy fares by hand, monthly. Fares jump on festivals, fuel, and demand — so CPI lags. "
            "We follow CPI 2024: <b>21-day domestic, 60-day international</b>, DGCA popular routes. "
            "An officer can drill <b>any index point back to the quotes</b>."
        )
    )
    story.append(Paragraph("Card C — Innovation", s["h3"]))
    story.append(
        p(
            "This is an <b>index, not a fare finder</b>. Jevons at route level, Laspeyres nationally with "
            "DGCA passenger weights. CPI price is base + taxes + fuel + airport — <b>OTA convenience fee "
            "is stored separately, not in the CPI price</b>. Scraping is the SIH collector; production is "
            "adapters onto airline/GDS APIs. Outliers go to <b>REVIEW</b>; we do not silently drop them."
        )
    )
    story.append(
        p(
            "<b>Pipeline:</b> Lock spec → collect → clean and audit → compile → CPI CSV and dashboard. "
            "Public list prices only. No passenger PII."
        )
    )

    story.append(Paragraph("Slide 3 — Technical approach", s["h2"]))
    story.append(
        p(
            "<b>Stack (do not list every chip slowly):</b> Go owns the API, jobs, and <b>index engine</b>. "
            "Python + Playwright only for live airline/OTA adapters. PostgreSQL for quotes and lineage, "
            "Redis for jobs, Next.js for the officer dashboard, Docker Compose for a one-command demo. "
            "<b>The index engine never talks to a website.</b>"
        )
    )
    story.append(p("Walk the four layers left to right:"))
    story.extend(
        bullets(
            [
                "<b>Collect</b> — scheduler + adapters (airline, OTA, GDS, or mock).",
                "<b>Clean</b> — map to the locked spec; validate; outliers to REVIEW; missing cells use a <b>7-day carry-forward</b>.",
                "<b>Store</b> — quotes are immutable; raw payload is hashed; DGCA weights; audit log.",
                "<b>Publish</b> — Jevons per route, Laspeyres national, API + dashboard + CPI CSV.",
            ]
        )
    )
    story.append(Spacer(1, 2 * mm))
    story.append(
        make_table(
            ["Formula, in plain language", "What you say"],
            [
                ["Jevons", "Geometric mean of price relatives — the ILO elementary formula when there are no expenditure weights below the route."],
                ["Laspeyres", "National aggregate using DGCA passenger shares, so Delhi–Mumbai counts more than a thin spoke."],
                ["Official cells", "Domestic <b>21 days</b>, international <b>60 days</b>, direct, economy one-way. Sample ~20 domestic + 5 international city-pairs."],
            ],
            [content_w * 0.22, content_w * 0.78],
        )
    )

    story.append(Paragraph("Slide 4 — Feasibility and viability", s["h2"]))
    story.append(
        p(
            "<b>Feasible because</b> we automate an item <b>already in CPI</b>, not a new one. Spec is published. "
            "Weights are public DGCA traffic. Demo does not need ministry login. Fixtures for 60–90 days plus "
            "<b>2–3 live cells</b> is enough for SIH."
        )
    )
    story.append(
        p(
            "<b>Risks — name them first:</b> bot-walls and ToS on demo day; jury may think this is a travel app; "
            "fares are messy products (baggage, branded fares); scraping is not a national production design."
        )
    )
    story.append(
        p(
            "<b>How we handle that:</b> mock is the system of record; live fetch is bonus. Locked spec, PSD labelling, "
            "CPI CSV on every demo. Economy one-way only; reject promo and spec mismatch. Write-up proposes "
            "<b>licensed APIs</b>. Coverage flag if under 85%. Carry-forward capped at 7 days."
        )
    )
    story.append(
        p(
            "<b>Bottom line:</b> feasible as a MoSPI <b>pilot</b>. We are not claiming to replace official CPI compilation."
        )
    )

    story.append(Paragraph("Slide 5 — Impact and benefits", s["h2"]))
    story.append(
        make_table(
            ["Who", "Impact to say"],
            [
                ["MoSPI PSD", "High-frequency airfare series + ingest file"],
                ["Enumerators / SROs", "Review queue instead of copy-paste from websites"],
                ["RBI / CPI users", "Faster read on a volatile CPI item (air travel)"],
                ["Researchers / public", "Transparent aggregate index — not live OTA dumps"],
            ],
            [content_w * 0.28, content_w * 0.72],
        )
    )
    story.append(Spacer(1, 2 * mm))
    story.extend(
        bullets(
            [
                "<b>Social:</b> fairer inflation picture for a service households actually buy; same ticket spec for everyone.",
                "<b>Economic:</b> earlier signal of fare spikes; airline vs OTA <b>spread</b> for transparency.",
                "<b>Institutional:</b> every index point is reproducible; aligns with BLS and Statistics Canada practice.",
            ]
        )
    )
    story.append(
        p(
            "<b>Do not claim:</b> we book tickets; we predict the cheapest day to fly; we change national CPI next month."
        )
    )

    story.append(Paragraph("Slide 6 — Research and references", s["h2"]))
    story.append(p("“We did not invent the rules. We followed them.”", "script"))
    story.append(p("Pick <b>three</b> out loud:"))
    story.extend(
        bullets(
            [
                "<b>MoSPI Expert Group / CPI 2024</b> — online platforms, 21 / 60 day lead times, DGCA routes.",
                "<b>ILO / IMF CPI Manual 2020</b> — Jevons elementary, Laspeyres-type CPI.",
                "<b>U.S. BLS airline fares</b> — fixed lead time and day of week.",
            ]
        )
    )
    story.append(
        p(
            "If asked: Statistics Canada moved from web collection to a <b>daily API</b> — that is our production path. "
            "Close: <i>Scraping is the SIH prototype collector, not the long-term MoSPI architecture.</i>"
        )
    )

    # ----- 5 Phrases -----
    story.append(Paragraph("5.  Phrases to use vs never use", s["h1"]))
    story.append(HLine())
    story.append(
        make_table(
            ["Use these", "Never use these"],
            [
                ["Augment CPI / sit beside the official airfare item", "Cheap flights, deals, “when should I book”"],
                ["Locked specification / comparable item", "We replace CPI"],
                ["Price Statistics Division / officers / enumerators", "AI-powered / chatbot / LLM"],
                ["Public list prices / no PII", "We scrape India at production scale"],
                ["Pilot / prototype collectors / licensed APIs", "MakeMyTrip competitor / travel marketplace"],
                ["Lineage / audit / REVIEW queue", "Calling it a travel app — even as a joke"],
            ],
            [content_w * 0.50, content_w * 0.50],
            bold_first=False,
        )
    )

    # ----- 6 Q&A -----
    story.append(Paragraph("6.  Likely jury questions", s["h1"]))
    story.append(HLine())
    story.append(p("Answer in two or three sentences. Do not invent numbers."))
    story.append(
        make_table(
            ["If they ask", "You say"],
            [
                [
                    "Isn’t this just scraping MakeMyTrip?",
                    "Scraping is only the SIH collector. The product is the locked spec, validation, Jevons/Laspeyres engine, and CPI CSV. Production path is airline/GDS APIs with the <b>same quote schema</b>. The index engine never parses HTML.",
                ],
                [
                    "Will this go into official CPI?",
                    "No. We <b>augment</b>. IAPI does not write into MoSPI’s CPI database. PSD can ingest the file or use it as a high-frequency check.",
                ],
                [
                    "Why 21 and 60 days?",
                    "Those are <b>CPI 2024</b> official cells from the Expert Group — not our invention. Extra lead times (7/14/30) can exist for research; they stay out of official AAPI-D / AAPI-I.",
                ],
                [
                    "Why Jevons then Laspeyres?",
                    "Below the route we do not have expenditure weights, so ILO recommends Jevons (geometric mean of price relatives). Nationally we have DGCA passenger shares, so Laspeyres — Delhi–Mumbai is not treated equal to a thin route.",
                ],
                [
                    "What if the website is down on demo day?",
                    "Mock fixtures are the system of record. Charts run on 60–90 days of fixtures. Live fetch on 2–3 cells is a bonus, not a dependency.",
                ],
                [
                    "How do you stop comparing different products?",
                    "Economy, adult, one-way, fixed lead time and weekday. Reject student / defence / corporate / promo. OTA convenience fee stored separately, excluded from the CPI price.",
                ],
                [
                    "Sample too small?",
                    "Top metro corridors dominate DGCA traffic. A 15–25 route sample is statistically honest for a pilot. Nationwide 3,000-route coverage is <b>out of SIH scope</b> — we describe it, we do not claim we built it.",
                ],
                [
                    "Legal / ToS?",
                    "Rate limits, backoff, research UA. We state clearly that scraping is prototype. Long-term: licensed APIs, as Statistics Canada did.",
                ],
                [
                    "Do you store passenger data?",
                    "No. Public list prices only. No names, cards, emails.",
                ],
                [
                    "Airline vs OTA — which price is CPI?",
                    "CPI-style price is all-in fare without the OTA convenience fee. We still publish airline-only, OTA-only, and a <b>spread</b> series so the fee is visible, not hidden.",
                ],
            ],
            [content_w * 0.32, content_w * 0.68],
        )
    )

    # ----- 7 Demo -----
    story.append(Paragraph("7.  If they ask for a demo", s["h1"]))
    story.append(HLine())
    story.append(
        p(
            "Idea round may not have a live demo. If they ask, show in this order — then stop."
        )
    )
    story.append(
        make_table(
            ["#", "Show", "Say"],
            [
                ["1", "Locked spec card", "21-day DEL–BOM economy, Tuesday. This item does not change."],
                ["2", "Airline + OTA for the same cell", "Fee split. CPI price excludes OTA convenience fee."],
                ["3", "Index on a known event", "e.g. Diwali fixture. Spikes are reviewed, not deleted."],
                ["4", "Monthly CPI-like CSV", "This is how we augment — an ingest file, not an app."],
                ["5", "Click an index point → quotes", "Lineage. A statistician can defend the number."],
            ],
            [content_w * 0.08, content_w * 0.36, content_w * 0.56],
        )
    )
    story.append(Spacer(1, 2 * mm))
    story.append(
        Callout(
            "If live fetch fails",
            "Stay on fixtures. Say it out loud: “Fixtures are the compilation source; live is a health-check.”",
            content_w,
            kind="warn",
        )
    )

    # ----- 8 Numbers -----
    story.append(Paragraph("8.  Numbers you can safely say", s["h1"]))
    story.append(HLine())
    story.append(
        make_table(
            ["Fact", "Number"],
            [
                ["Official domestic lead", "21 days"],
                ["Official international lead", "60 days"],
                ["Demo sample", "~20 domestic + 5 international city-pairs"],
                ["Carry-forward cap", "7 days"],
                ["Coverage flag", "&lt; 85% cells accepted"],
                ["SIH demo data", "60–90 days fixtures + 2–3 live cells"],
                ["CPI price", "base + taxes + fuel + airport · <b>not</b> OTA fee"],
            ],
            [content_w * 0.40, content_w * 0.60],
        )
    )
    story.append(Spacer(1, 2 * mm))
    story.append(
        p(
            "Do not invent other statistics. If you do not know, say “that is in the methodology note / HLD.”"
        )
    )

    # ----- 9 Checklist -----
    story.append(Paragraph("9.  Night-before checklist", s["h1"]))
    story.append(HLine())
    story.extend(
        bullets(
            [
                "Team name and Team ID on slide 1 match the portal.",
                "You can say Jevons vs Laspeyres without looking at the formula.",
                "You can say why 21 / 60 exist (MoSPI, not us).",
                "You can name three references: CPI 2024, ILO manual, BLS.",
                "Opening line rehearsed once out loud.",
                "You will not call it a travel app, even as a joke.",
            ]
        )
    )
    story.append(Spacer(1, 5 * mm))
    story.append(
        Callout(
            "Locked line for every answer",
            "IAPI is a Price Statistics tool. We automate the airfare item already in CPI 2024. "
            "We augment. We do not replace.",
            content_w,
        )
    )
    story.append(Spacer(1, 6 * mm))
    story.append(HLine(NAVY, 0.6))
    story.append(
        Paragraph(
            "Companion files: docs/SIH26056_Designer_Brief.md (slide copy) · docs/HLD.md (architecture) · "
            "docs/SIH26056_IAPI_Team_Plan.pdf (full team plan). This brief is speaking notes only.",
            s["small"],
        )
    )
    return story


def main():
    out = Path("/Users/agnibharay/Developer/SIH/docs/SIH26056_Presenter_Brief.pdf")
    out.parent.mkdir(parents=True, exist_ok=True)

    frame_cover = Frame(
        MARGIN_L,
        55 * mm,
        PAGE_W - MARGIN_L - MARGIN_R,
        PAGE_H - 70 * mm,
        id="cover",
    )
    frame_inner = Frame(
        MARGIN_L,
        MARGIN_B,
        PAGE_W - MARGIN_L - MARGIN_R,
        PAGE_H - MARGIN_T - MARGIN_B,
        id="inner",
    )
    doc = BaseDocTemplate(
        str(out),
        pagesize=A4,
        title="SIH26056 — IAPI Presenter Brief (Idea PPT)",
        author="SIH Team (internal)",
        subject="Speaking notes for the 6-slide SIH idea presentation",
    )
    doc.addPageTemplates(
        [
            PageTemplate(id="cover", frames=frame_cover, onPage=cover_page),
            PageTemplate(id="inner", frames=frame_inner, onPage=inner_page),
        ]
    )
    doc.build(build_story())
    print(f"Wrote {out} ({out.stat().st_size} bytes)")


if __name__ == "__main__":
    main()
