#!/usr/bin/env python3
"""Generate the SIH26056 IAPI team plan PDF."""

from pathlib import Path

from reportlab.lib.colors import Color, HexColor, white
from reportlab.lib.enums import TA_CENTER, TA_JUSTIFY, TA_LEFT, TA_RIGHT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    BaseDocTemplate,
    Frame,
    KeepTogether,
    ListFlowable,
    ListItem,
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
BOX_BG = HexColor("#F1F5F9")

PAGE_W, PAGE_H = A4
MARGIN_L = 18 * mm
MARGIN_R = 18 * mm
MARGIN_T = 22 * mm
MARGIN_B = 18 * mm


def rgb(c: Color):
    return (c.red, c.green, c.blue)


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
        else:
            self.bg, self.accent, self.title_c = TEAL_SOFT, TEAL, NAVY
        self._built = None

    def _inner(self, w):
        styles = build_styles()
        title = Paragraph(f"<b>{self.title}</b>", ParagraphStyle(
            "call_t", parent=styles["body"], textColor=self.title_c, fontName="Arial-Bold", fontSize=9, leading=12,
            spaceAfter=3,
        ))
        body = Paragraph(self.body, ParagraphStyle(
            "call_b", parent=styles["body"], fontSize=9, leading=12.5, textColor=SLATE,
        ))
        data = [[title], [body]]
        t = Table(data, colWidths=[w - 10])
        t.setStyle(TableStyle([
            ("LEFTPADDING", (0, 0), (-1, -1), 0),
            ("RIGHTPADDING", (0, 0), (-1, -1), 0),
            ("TOPPADDING", (0, 0), (-1, -1), 0),
            ("BOTTOMPADDING", (0, 0), (-1, -1), 0),
            ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ]))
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


class ArchBoxes(Flowable):
    """Simple four-layer architecture strip."""

    def __init__(self, width):
        super().__init__()
        self.box_width = width
        self.height = 78

    def wrap(self, aw, ah):
        self.width = self.box_width or aw
        return self.width, self.height

    def draw(self):
        layers = [
            ("1. Collect", "Scheduler + adapters\nAirline / OTA / mock"),
            ("2. Clean", "Normalise to CPI spec\nValidate + outliers"),
            ("3. Store", "Quotes, weights,\nraw payloads, audit"),
            ("4. Publish", "Jevons + Laspeyres\nAPI, CSV, dashboard"),
        ]
        gap = 8
        n = 4
        bw = (self.width - gap * (n - 1)) / n
        h = 62
        y = 8
        for i, (title, body) in enumerate(layers):
            x = i * (bw + gap)
            self.canv.setFillColor(NAVY if i % 2 == 0 else NAVY_MID)
            self.canv.roundRect(x, y, bw, h, 5, fill=1, stroke=0)
            self.canv.setFillColor(TEAL)
            self.canv.rect(x, y + h - 4, bw, 4, fill=1, stroke=0)
            self.canv.setFillColor(white)
            self.canv.setFont("Arial-Bold", 8.5)
            self.canv.drawString(x + 8, y + h - 18, title)
            self.canv.setFont("Arial", 7)
            self.canv.setFillColor(HexColor("#E2E8F0"))
            ty = y + h - 34
            for line in body.split("\n"):
                self.canv.drawString(x + 8, ty, line)
                ty -= 10
            if i < n - 1:
                self.canv.setFillColor(TEAL)
                self.canv.setFont("Arial-Bold", 11)
                self.canv.drawCentredString(x + bw + gap / 2, y + h / 2 - 3, ">")


def build_styles():
    ss = getSampleStyleSheet()
    styles = {
        "cover_kicker": ParagraphStyle(
            "cover_kicker", fontName="Arial-Bold", fontSize=9, leading=12,
            textColor=TEAL, tracking=1.2, alignment=TA_LEFT, spaceAfter=6,
        ),
        "cover_title": ParagraphStyle(
            "cover_title", fontName="Georgia-Bold", fontSize=26, leading=31,
            textColor=white, alignment=TA_LEFT, spaceAfter=8,
        ),
        "cover_sub": ParagraphStyle(
            "cover_sub", fontName="Arial", fontSize=11, leading=16,
            textColor=HexColor("#CBD5E1"), alignment=TA_LEFT,
        ),
        "h1": ParagraphStyle(
            "h1", fontName="Georgia-Bold", fontSize=16, leading=20,
            textColor=NAVY, spaceBefore=4, spaceAfter=4, keepWithNext=True,
        ),
        "h2": ParagraphStyle(
            "h2", fontName="Arial-Bold", fontSize=11.5, leading=15,
            textColor=TEAL, spaceBefore=10, spaceAfter=4, keepWithNext=True,
        ),
        "h3": ParagraphStyle(
            "h3", fontName="Arial-Bold", fontSize=10, leading=13,
            textColor=NAVY, spaceBefore=8, spaceAfter=3, keepWithNext=True,
        ),
        "body": ParagraphStyle(
            "body", fontName="Arial", fontSize=9.5, leading=13.4,
            textColor=SLATE, alignment=TA_JUSTIFY, spaceAfter=6,
        ),
        "body_left": ParagraphStyle(
            "body_left", fontName="Arial", fontSize=9.5, leading=13.4,
            textColor=SLATE, alignment=TA_LEFT, spaceAfter=6,
        ),
        "bullet": ParagraphStyle(
            "bullet", fontName="Arial", fontSize=9.5, leading=13.2,
            textColor=SLATE, leftIndent=12, spaceAfter=2,
        ),
        "caption": ParagraphStyle(
            "caption", fontName="Arial-Italic", fontSize=8, leading=11,
            textColor=MUTED, spaceBefore=2, spaceAfter=8, alignment=TA_CENTER,
        ),
        "toc_item": ParagraphStyle(
            "toc_item", fontName="Arial", fontSize=10, leading=16,
            textColor=SLATE,
        ),
        "th": ParagraphStyle(
            "th", fontName="Arial-Bold", fontSize=8, leading=11,
            textColor=white, alignment=TA_LEFT,
        ),
        "td": ParagraphStyle(
            "td", fontName="Arial", fontSize=8, leading=11,
            textColor=SLATE, alignment=TA_LEFT,
        ),
        "td_b": ParagraphStyle(
            "td_b", fontName="Arial-Bold", fontSize=8, leading=11,
            textColor=NAVY, alignment=TA_LEFT,
        ),
        "footer": ParagraphStyle(
            "footer", fontName="Arial", fontSize=8, textColor=MUTED,
        ),
        "small": ParagraphStyle(
            "small", fontName="Arial", fontSize=8.5, leading=12,
            textColor=MUTED, alignment=TA_LEFT, spaceAfter=4,
        ),
    }
    return styles


def p(text, style="body"):
    return Paragraph(text, build_styles()[style])


def bullets(items):
    style = build_styles()["bullet"]
    flow = []
    for item in items:
        flow.append(Paragraph(f"•  {item}", style))
    return flow


def make_table(headers, rows, col_widths):
    th, td, td_b = build_styles()["th"], build_styles()["td"], build_styles()["td_b"]
    data = [[Paragraph(h, th) for h in headers]]
    for i, row in enumerate(rows):
        cells = []
        for j, val in enumerate(row):
            cells.append(Paragraph(str(val), td_b if j == 0 else td))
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
    canvas.drawString(22 * mm, 53, "Internal team plan  ·  Not an official MoSPI document  ·  For team circulation only")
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
    canvas.drawRightString(PAGE_W - MARGIN_R, PAGE_H - 7.5 * mm, "Team plan")
    canvas.setFillColor(PAPER)
    canvas.rect(0, 0, PAGE_W, 12 * mm, fill=1, stroke=0)
    canvas.setStrokeColor(LINE)
    canvas.setLineWidth(0.4)
    canvas.line(MARGIN_L, 12 * mm, PAGE_W - MARGIN_R, 12 * mm)
    canvas.setFillColor(MUTED)
    canvas.setFont("Arial", 7.5)
    canvas.drawString(MARGIN_L, 5.5 * mm, "MoSPI  ·  Augment CPI airfare  ·  August 2026")
    canvas.drawRightString(PAGE_W - MARGIN_R, 5.5 * mm, f"{doc.page}")
    canvas.restoreState()


def build_story():
    s = build_styles()
    content_w = PAGE_W - MARGIN_L - MARGIN_R
    story = []

    # ----- COVER CONTENT (drawn on navy; need light text in a frame) -----
    story.append(Spacer(1, 38 * mm))
    story.append(Paragraph("PROBLEM STATEMENT  SIH26056", s["cover_kicker"]))
    story.append(Spacer(1, 4 * mm))
    story.append(Paragraph("Real-time Airfare Price Index<br/>for India", s["cover_title"]))
    story.append(Spacer(1, 3 * mm))
    story.append(Paragraph(
        "Airline-direct and OTA fares, compiled as an official-statistics index<br/>"
        "to augment the Consumer Price Index (CPI).",
        s["cover_sub"],
    ))
    story.append(Spacer(1, 14 * mm))

    meta = [
        ["Sponsor", "Ministry of Statistics and Programme Implementation (MoSPI)"],
        ["Division", "Price Statistics Division / National Statistics Office"],
        ["Theme / track", "Travel &amp; Tourism  ·  Software"],
        ["Idea deadline", "20 September 2026"],
        ["Document", "Team plan  ·  HLD + LLD + delivery  ·  v1.0  ·  27 August 2026"],
    ]
    meta_style_l = ParagraphStyle("ml", fontName="Arial-Bold", fontSize=8.5, leading=12, textColor=TEAL)
    meta_style_r = ParagraphStyle("mr", fontName="Arial", fontSize=8.5, leading=12, textColor=white)
    meta_data = [[Paragraph(a, meta_style_l), Paragraph(b, meta_style_r)] for a, b in meta]
    mt = Table(meta_data, colWidths=[38 * mm, content_w - 38 * mm])
    mt.setStyle(TableStyle([
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("LEFTPADDING", (0, 0), (-1, -1), 0),
        ("RIGHTPADDING", (0, 0), (-1, -1), 0),
        ("TOPPADDING", (0, 0), (-1, -1), 3),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3),
        ("LINEBELOW", (0, 0), (-1, -2), 0.25, HexColor("#2A4A6A")),
    ]))
    story.append(mt)
    story.append(NextPageTemplate("inner"))
    story.append(PageBreak())

    # ----- TOC -----
    story.append(Paragraph("Contents", s["h1"]))
    story.append(HLine())
    toc = [
        "1.  The decision in one page",
        "2.  What the problem statement actually asks",
        "3.  How CPI treats airfares today — and the gap",
        "4.  What we will build (and what we will not)",
        "5.  Locked product specification",
        "6.  Index methodology",
        "7.  High-level design",
        "8.  Low-level design",
        "9.  Technology stack",
        "10. Data collection — honest constraints",
        "11. Team roles",
        "12. Delivery plan",
        "13. Finale demo script",
        "14. Risks and how we answer them",
        "15. Work for the next seven days",
    ]
    for line in toc:
        story.append(Paragraph(line, s["toc_item"]))
    story.append(Spacer(1, 6 * mm))
    story.append(Spacer(1, 4 * mm))
    story.append(Callout(
        "How to read this",
        "This is the plan we execute from. Architecture and schema details are summarised here so the whole "
        "team shares one picture. The engineering specs live in <b>docs/HLD.md</b> and <b>docs/LLD.md</b> "
        "if someone needs to implement a module.",
        content_w,
    ))
    story.append(Spacer(1, 4 * mm))
    story.append(Callout(
        "At a glance",
        "Product: a CPI-grade airfare index (IAPI), not a travel app. Spec: economy one-way, 21-day domestic / "
        "60-day international, DGCA-weighted routes, airline + OTA. Maths: Jevons then Laspeyres. Demo: mock "
        "fixtures plus 2–3 live cells. Deadline: idea submission 20 September 2026.",
        content_w,
    ))
    story.append(PageBreak())

    # ----- 1 -----
    story.append(Paragraph("1.  The decision in one page", s["h1"]))
    story.append(HLine())
    story.append(p(
        "We are not building a cheap-flight finder. We are building a <b>price-index system</b> that MoSPI’s "
        "Price Statistics Division could use to collect airfare quotes automatically, keep the priced “item” "
        "stable over time, and publish a daily / monthly Airfare Price Index that can sit next to the official "
        "CPI airfare series."
    ))
    story.append(p(
        "CPI 2024 already includes domestic and international airfares. Field offices still collect them largely "
        "by hand from well-known websites, using a 21-day booking window for domestic travel and a 60-day window "
        "for international travel, on popular routes identified by DGCA. Fares move every day. A monthly manual "
        "quote is too slow and too noisy. That is the problem."
    ))
    story.append(p("<b>Working name:</b> IAPI — India Airfare Price Index."))
    story.append(make_table(
        ["We commit to", "Why it matters to MoSPI judges"],
        [
            ["Fixed CPI product spec (route, cabin, lead time, day of week)", "CPI prices the same item every month, not “whatever is cheapest today”"],
            ["Airline-direct and OTA as two sources", "The problem statement asks for both; convenience fees are separated"],
            ["Jevons elementary + Laspeyres aggregate", "Matches ILO/CPI practice and India’s Young/modified Laspeyres CPI"],
            ["DGCA passenger traffic as route weights", "Busy routes (DEL–BOM, DEL–BLR) must dominate the national index"],
            ["Audit trail: every index point drills to quotes", "Official statistics need lineage, not a pretty chart"],
            ["Monthly CSV in a CPI-like layout", "Augment CPI means an ingestible file, not a consumer app"],
        ],
        [content_w * 0.46, content_w * 0.54],
    ))
    story.append(Paragraph("Figure of merit: a statistician can explain, reproduce, and download the index — not that we scraped the most websites.", s["caption"]))

    # ----- 2 -----
    story.append(Paragraph("2.  What the problem statement actually asks", s["h1"]))
    story.append(HLine())
    story.append(p(
        "<b>Official title:</b> Development of a Real-time Airfare Price Index for India through Automated Web "
        "Scraping of Airline and Online Travel Aggregator Portals for Augmentation of the Consumer Price Index (CPI)."
    ))
    story.append(make_table(
        ["Field", "Value"],
        [
            ["PS code", "SIH26056"],
            ["Organisation", "MoSPI"],
            ["Track / theme", "Software · Travel &amp; Tourism"],
            ["Prize (typical SIH PS)", "₹1 lakh per problem statement"],
            ["Team rules", "Exactly 6 students, same institute, at least one woman teammate"],
        ],
        [content_w * 0.32, content_w * 0.68],
    ))
    story.append(Spacer(1, 3 * mm))
    story.append(p("The title contains three requirements that we must all treat as non-negotiable:"))
    story.extend(bullets([
        "<b>Real-time (high-frequency)</b> — daily or intra-day quotes, not a once-a-month spreadsheet.",
        "<b>Airline + OTA</b> — two source classes, comparable on the same specification.",
        "<b>Augment CPI</b> — we do not replace MoSPI’s compilation. We produce a series and a file they can use.",
    ]))

    # ----- 3 -----
    story.append(Paragraph("3.  How CPI treats airfares today — and the gap", s["h1"]))
    story.append(HLine())
    story.append(p(
        "The CPI 2024 series (base 2024 = 100) expanded the basket and formally put airfares into the index. "
        "The Expert Group on Comprehensive Updation of the CPI recommended the rules below. Our system must "
        "follow them so judges from MoSPI recognise their own methodology."
    ))
    story.append(make_table(
        ["CPI 2024 rule", "What it means for IAPI"],
        [
            ["Prices from well-known online platforms", "Airline sites + major OTAs; not unpublished corporate fares"],
            ["Domestic: 21-day advance purchase", "Official pricing cell uses lead_days = 21"],
            ["International: 60-day advance purchase", "Official pricing cell uses lead_days = 60; direct routes only"],
            ["Popular routes as given by DGCA", "Sample weighted by city-pair passenger traffic, not our favourite cities"],
            ["Young / modified Laspeyres index", "Elementary Jevons, then Laspeyres with fixed weights"],
            ["Collected today by State Regional Offices", "We automate collection and add validation + audit"],
        ],
        [content_w * 0.42, content_w * 0.58],
    ))
    story.append(Spacer(1, 3 * mm))
    story.append(Callout(
        "Gap we are closing",
        "Airfares are dynamic (festivals, fuel, capacity, last-minute demand). Manual monthly collection cannot "
        "represent what households pay, and it is hard to audit. IAPI keeps the same specification MoSPI already "
        "uses, but collects it on a schedule, from two source classes, with lineage.",
        content_w,
    ))

    # ----- 4 -----
    story.append(Paragraph("4.  What we will build (and what we will not)", s["h1"]))
    story.append(HLine())
    story.append(Paragraph("In scope for SIH", s["h2"]))
    story.extend(bullets([
        "A locked, versioned <b>sample</b> of ~20 domestic and ~5 international city-pairs.",
        "Collectors as <b>adapters</b> (mock + at least one airline-shaped source + one OTA-shaped source).",
        "Canonical quotes with CPI price <b>excluding</b> OTA convenience fee (fee stored separately).",
        "Daily index engine (Jevons + Laspeyres) and a monthly series <b>AAPI-M</b> for CPI overlay.",
        "Officer dashboard: national chart, route contributions, review queue, CSV export.",
        "A short methodology note on the UI and in the PPT.",
    ]))
    story.append(Paragraph("Out of scope (say this in the PPT)", s["h2"]))
    story.extend(bullets([
        "Booking, payments, seat maps, or “when should I buy”.",
        "Replacing the official CPI database or writing into CAPI.",
        "Scraping every OTA in India at production scale.",
        "Legal data-sharing agreements with airlines (we <i>propose</i> GDS/airline APIs as the government path).",
    ]))
    story.append(Spacer(1, 2 * mm))
    story.append(make_table(
        ["Published series", "Definition"],
        [
            ["AAPI-D", "Domestic airfare price index (combined sources)"],
            ["AAPI-I", "International direct"],
            ["AAPI-AIR / AAPI-OTA", "Airline-direct only / OTA only"],
            ["AAPI-SPREAD", "OTA index relative to airline-direct (fee-aware)"],
            ["AAPI-M", "Calendar-month average of daily AAPI-D — the CPI overlay"],
        ],
        [content_w * 0.32, content_w * 0.68],
    ))

    # ----- 5 -----
    story.append(Paragraph("5.  Locked product specification", s["h1"]))
    story.append(HLine())
    story.append(p(
        "If this spec drifts, the index is meaningless. Treat it like CPI pricing a 1 kg packet of atta — not "
        "“any flour on offer”. A <b>pricing cell</b> is the unit of collection:"
    ))
    story.append(p(
        "<b>origin × destination × lead days × day of week × source</b>",
        "body_left",
    ))
    story.append(p(
        "Flight numbers change. The cell does not. Departure date is computed so the weekday stays fixed "
        "(same rule the US BLS uses for airline fares)."
    ))
    story.append(make_table(
        ["Dimension", "Domestic", "International"],
        [
            ["Trip / cabin", "One-way, economy, adult", "Same, <b>direct only</b>"],
            ["Official lead time", "21 days", "60 days"],
            ["Optional extra cells", "7 / 14 / 30 days (research only)", "30 / 90 days (research only)"],
            ["CPI price", "Base + taxes + fuel + airport fees", "Same"],
            ["OTA convenience fee", "Stored separately; excluded from CPI price", "Same"],
            ["Exclude", "Student, defence, corporate, promo codes", "Same"],
        ],
        [content_w * 0.28, content_w * 0.36, content_w * 0.36],
    ))
    story.append(Spacer(1, 3 * mm))
    story.append(Paragraph("Starter sample (enough for a serious demo)", s["h2"]))
    story.append(p(
        "<b>Domestic:</b> DEL–BOM, DEL–BLR, BOM–BLR, DEL–HYD, DEL–CCU, DEL–MAA, BOM–MAA, BLR–HYD, plus one or two "
        "RCS/UDAN routes so we are not only metros. <b>International (India-origin, direct):</b> DEL–DXB, BOM–DXB, "
        "DEL–SIN, BOM–LHR, DEL–BKK."
    ))
    story.append(p(
        "This is defensible because DGCA traffic is highly concentrated. DEL–BOM alone carried about 3.2 million "
        "passengers in H1 2026. A 15–25 route sample, weighted correctly, is a pilot MoSPI could actually run — "
        "not a toy, and not a 3,000-route fantasy."
    ))

    # ----- 6 -----
    story.append(Paragraph("6.  Index methodology", s["h1"]))
    story.append(HLine())
    story.append(p(
        "This is the core product. UI is how we show it. Anyone on the team presenting to jury must be able to "
        "say the following out loud."
    ))
    story.append(Paragraph("Step A — Elementary index (per route, per source class)", s["h2"]))
    story.append(p(
        "<b>Jevons formula:</b> geometric mean of price relatives. ILO/CPI Manual prefers this over a simple "
        "average of fares. For each official cell we take today’s accepted CPI price divided by the same cell’s "
        "price on the base date."
    ))
    story.append(p(
        "I<sub>route,source,t</sub>  =  100  ×  (product of p<sub>t</sub>/p<sub>0</sub>)<sup>1/n</sup>",
        "body_left",
    ))
    story.append(Paragraph("Step B — National index", s["h2"]))
    story.append(p(
        "<b>Laspeyres</b> using DGCA city-pair passenger shares as weights (weight year documented, e.g. 2025). "
        "If a route is missing that day, drop it, renormalise remaining weights, and raise a quality flag if more "
        "than 15% of weight is missing."
    ))
    story.append(Paragraph("Step C — Dirty-data rules (locked)", s["h2"]))
    story.extend(bullets([
        "<b>CPI price</b> never includes OTA convenience fee.",
        "<b>Missing quote:</b> carry forward the last accepted price for at most 7 days; never invent a model fare.",
        "<b>Outliers:</b> go to a REVIEW queue (officer), not silent delete — Diwali is a real price, not a bug.",
        "<b>Coverage:</b> if fewer than 85% of official cells have a usable quote, mark the daily index LOW_COVERAGE.",
        "<b>Base:</b> first date with coverage ≥ 85% equals 100. Changing base later requires a linking factor; we do not rewrite history.",
    ]))
    story.append(Callout(
        "Why not “average of cheapest fares on MakeMyTrip”?",
        "That mixes different products (lead times, connecting vs direct, promo fares, fees). CPI would reject it. "
        "Our index only moves when the same specified ticket becomes more or less expensive.",
        content_w,
        kind="warn",
    ))

    # ----- 7 HLD -----
    story.append(KeepTogether([
        Paragraph("7.  High-level design", s["h1"]),
        HLine(),
        p("Four layers. The index engine never talks to a website. If IndiGo’s HTML changes, only one adapter breaks."),
        Spacer(1, 2 * mm),
        ArchBoxes(content_w),
        Paragraph("IAPI logical architecture — collectors are plugins; compilation is deterministic.", s["caption"]),
    ]))
    story.append(make_table(
        ["Component", "Responsibility"],
        [
            ["Sample manager", "Versioned list of pricing cells. Changing the sample is a new version, not a silent mix."],
            ["Job scheduler", "Every 6 hours: collect official cells. Nightly: compile yesterday’s index."],
            ["Source adapters", "Airline / OTA / GDS sandbox / mock. Same output schema."],
            ["Normaliser + quality", "Map vendor mess → canonical quote; spec checks; review queue."],
            ["Quote store", "Immutable fares. A re-fetch is a new row. Raw payload hashed for audit."],
            ["Weight service", "DGCA passengers → route shares."],
            ["Index engine", "Jevons then Laspeyres; writes lineage (which quotes made which index point)."],
            ["API + dashboard", "Public sees aggregates. Officer sees quotes. Admin sees jobs."],
        ],
        [content_w * 0.28, content_w * 0.72],
    ))
    story.append(Spacer(1, 3 * mm))
    story.append(p(
        "<b>Deployment for SIH:</b> one VM / laptop via Docker Compose (Go API, Go worker, Postgres, web). "
        "Three environments: <b>local</b> (mock only), <b>demo</b> (live fetch on 2–3 cells + fixtures for history), "
        "<b>staging</b> (full sample). Finale runs <b>demo</b>."
    ))
    story.append(p(
        "<b>Security:</b> no PII (these are list prices, not bookings). Roles via JWT. Production-at-MoSPI path "
        "is licensed airline/GDS APIs, not scraping. We say that in the write-up so we are not pretending "
        "Playwright is a national statistical system."
    ))

    # ----- 8 LLD -----
    story.append(Paragraph("8.  Low-level design", s["h1"]))
    story.append(HLine())
    story.append(Paragraph("8.1  Canonical quote", s["h2"]))
    story.append(p(
        "Every adapter must emit the same object. CPI price is <b>all_in_cpi</b>. Consumer-facing total is "
        "<b>all_in_consumer = all_in_cpi + conv_fee</b>."
    ))
    story.append(make_table(
        ["Field", "Rule"],
        [
            ["collected_at / collection_date", "UTC in DB; IST calendar date used for the index day"],
            ["departure_date", "collection date + lead days, rolled forward 0–6 days to match cell weekday"],
            ["base, taxes, fuel, airport", "Sum to all_in_cpi; missing parts treated as 0"],
            ["conv_fee", "OTA only; airline = 0"],
            ["airline_iata, is_direct, fare_brand", "For filters and spec checks, not for identifying the cell"],
            ["raw_sha256", "Hash of stored payload so a published number can be defended"],
        ],
        [content_w * 0.34, content_w * 0.66],
    ))
    story.append(Paragraph("8.2  Database (what actually matters)", s["h2"]))
    story.extend(bullets([
        "<b>sample_versions / sample_cells</b> — the locked basket.",
        "<b>sources</b> — indigo, airindia, ota_x, mock; class AIRLINE_DIRECT or OTA.",
        "<b>quotes + raw_payloads</b> — never update fare columns; status may move PENDING → ACCEPTED / REJECTED / REVIEW.",
        "<b>route_weights</b> — DGCA passengers and within-market share.",
        "<b>compile_runs / index_points / index_contributions / quote_lineage</b> — reproducible compilation.",
        "<b>audit_log + event_calendar</b> — who accepted an outlier; Diwali/Holi tags so spikes are not auto-killed.",
    ]))
    story.append(Paragraph("8.3  Jobs", s["h2"]))
    story.append(make_table(
        ["Job", "When", "Does"],
        [
            ["collect_all", "Every 6 hours IST", "Expands current sample; enqueues one job per cell"],
            ["collect_cell", "On queue", "Adapter → raw payload → normalise → quality → insert quote"],
            ["compile_daily", "00:30 IST", "Compile yesterday; Jevons + Laspeyres + lineage"],
            ["seed_fixtures", "Demo setup", "Load 60–90 days of CSV (include a festival spike), then compile"],
        ],
        [content_w * 0.22, content_w * 0.28, content_w * 0.50],
    ))
    story.append(Paragraph("8.4  API the dashboard uses", s["h2"]))
    story.append(make_table(
        ["Endpoint", "Who", "Purpose"],
        [
            ["GET /v1/indices", "Public", "Time series for a code and frequency"],
            ["GET /v1/indices/.../contributions", "Officer", "Per-route elementary index and weights"],
            ["GET /v1/indices/.../quotes", "Officer", "Lineage: quotes inside one index point"],
            ["POST /v1/quotes/{id}/review", "Officer", "Accept or reject a REVIEW fare"],
            ["GET /v1/exports/cpi-airfare.csv", "Officer", "Monthly file shaped for CPI ingest"],
            ["POST /v1/admin/compile", "Admin", "Recompile a date after a review"],
        ],
        [content_w * 0.40, content_w * 0.16, content_w * 0.44],
    ))
    story.append(Paragraph("8.5  Build order (do not invert this)", s["h2"]))
    story.append(p(
        "1. Schema + sample YAML &nbsp; 2. Mock adapter + fixture seeder (Diwali week included) &nbsp; "
        "3. <b>Index engine + unit tests</b> &nbsp; 4. Go API + CSV &nbsp; 5. Dashboard national chart &nbsp; "
        "6. REVIEW queue &nbsp; 7. One live adapter last &nbsp; 8. PPT."
    ))
    story.append(p(
        "A correct index on mock data beats a broken live scrape. Live collection is proof the adapter interface "
        "works — it is not the product."
    ))

    # ----- 9 stack -----
    story.append(Paragraph("9.  Technology stack", s["h1"]))
    story.append(HLine())
    story.append(make_table(
        ["Layer", "Choice", "Reason"],
        [
            ["API, jobs, index engine", "Go (net/http, pgx, goose)", "Index engine never parses HTML"],
            ["Collectors", "Python 3.12 + Playwright (adapters only)", "CanonicalQuote JSON into Go"],
            ["Queue / cron", "Go worker (asynq or in-process)", "Collect/compile; Redis optional"],
            ["Database", "PostgreSQL 16 (Neon)", "Quotes, weights, lineage, audit_log"],
            ["Frontend", "Next.js (React)", "Officer dashboard"],
            ["Auth (v1)", "Shared officer API key on write routes", "JWT roles deferred"],
            ["Packaging", "Docker (Render) + Compose locally", "One-command demo"],
        ],
        [content_w * 0.22, content_w * 0.34, content_w * 0.44],
    ))
    story.append(Spacer(1, 2 * mm))
    story.append(Callout(
        "Machine learning is a footnote, not the architecture",
        "If we have spare time: a simple nowcast from daily AAPI-D to the upcoming monthly CPI airfare print. "
        "If we do not: skip it. Do not pitch IAPI as an LLM app.",
        content_w,
    ))

    # ----- 10 collection -----
    story.append(Paragraph("10.  Data collection — honest constraints", s["h1"]))
    story.append(HLine())
    story.append(p(
        "The problem statement says “web scraping”. For a hackathon prototype that is acceptable. For a ministry "
        "system it is the wrong long-term design (captchas, ToS, layout changes). Our architecture assumes adapters; "
        "scraping is one adapter. Statistics Canada moved airfare CPI collection from websites to daily GDS APIs "
        "for exactly this reason. We will tell that story."
    ))
    story.append(make_table(
        ["Source", "SIH approach"],
        [
            ["Mock adapter", "Primary engine of the demo. Fixture CSV with realistic levels and a festival spike."],
            ["One airline-shaped adapter", "Playwright or public search endpoint if stable — 2–3 cells live on stage."],
            ["One OTA-shaped adapter", "Same. Fail gracefully; never block the index on a captcha."],
            ["GDS test API (optional)", "Amadeus/Duffel sandbox for international reliability."],
            ["DGCA traffic CSVs", "Weights. Public / community dumps of city-pair passengers."],
            ["MoSPI CPI prints", "Validation overlay on AAPI-M — not a scrape target."],
        ],
        [content_w * 0.32, content_w * 0.68],
    ))
    story.append(Spacer(1, 3 * mm))
    story.append(Callout(
        "Legal / ToS line we use",
        "IAPI stores public list prices, not passenger data. Collectors rate-limit and back off on 403/429. "
        "The write-up states that nationwide production should use official airline or GDS feeds under MoSPI "
        "arrangement. We do not bypass captchas, harvest accounts, or republish live OTA result pages.",
        content_w,
        kind="warn",
    ))

    # ----- 11 roles -----
    story.append(Paragraph("11.  Team roles", s["h1"]))
    story.append(HLine())
    story.append(p(
        "SIH teams are six people. Names can be filled in. The functions cannot be vague or everyone will build UI."
    ))
    story.append(make_table(
        ["Seat", "Owns", "Delivers"],
        [
            ["Stats lead", "Spec, Jevons/Laspeyres, weights, missing-price rules", "Methodology page + unit-test cases for the engine"],
            ["Backend A", "Schema, jobs, API, CSV export", "Postgres + Go API + compile job"],
            ["Backend B / collectors", "Adapter protocol, mock, one live source", "collect_cell working in demo env"],
            ["Frontend", "Dashboard, REVIEW queue, charts", "Three screens: public index, routes, quotes"],
            ["Validation + data", "DGCA weights, fixtures, CPI overlay CSV", "90-day fixture including Diwali"],
            ["PPT / pitch", "Story, jury Q&amp;A, legal note, demo timing", "12-slide deck + 3-minute script"],
        ],
        [content_w * 0.22, content_w * 0.38, content_w * 0.40],
    ))
    story.append(Spacer(1, 2 * mm))
    story.append(p(
        "The stats lead and backend A must sit together on day one. If the formula is wrong, the rest is theatre."
    ))

    # ----- 12 delivery -----
    story.append(Paragraph("12.  Delivery plan", s["h1"]))
    story.append(HLine())
    story.append(Paragraph("Idea / internal SPOC round (now → 20 September 2026)", s["h2"]))
    story.extend(bullets([
        "This PDF as the shared plan; freeze the spec and series names.",
        "Idea document: problem, approach, novelty (CPI-grade index, not a scraper), tech, benefits to MoSPI.",
        "4–6 slides + architecture diagram from section 7.",
        "Do <b>not</b> wait for a perfect live scrape before submitting the idea.",
    ]))
    story.append(Paragraph("If shortlisted — build to a finale-ready demo", s["h2"]))
    story.append(make_table(
        ["Week", "Milestone", "Done when"],
        [
            ["1", "Foundations", "DB up, sample YAML loaded, mock quotes seed, empty dashboard"],
            ["2", "Index exists", "Jevons + Laspeyres tests pass; AAPI-D chart from fixtures"],
            ["3", "Officer path", "REVIEW queue, lineage drill-down, CPI CSV download"],
            ["4", "Demo hardening", "One live cell fetch, Docker one-shot, 3-minute script rehearsed"],
        ],
        [content_w * 0.14, content_w * 0.28, content_w * 0.58],
    ))
    story.append(Spacer(1, 2 * mm))
    story.append(p(
        "Finale-day rule: if the network blocks OTAs, fixtures still show a full index. Live fetch is a bonus scene, "
        "not scene one."
    ))

    # ----- 13 demo -----
    story.append(Paragraph("13.  Finale demo script (about 3 minutes)", s["h1"]))
    story.append(HLine())
    story.append(make_table(
        ["#", "What the jury sees", "What we say"],
        [
            ["1", "Spec card: DEL–BOM, economy, 21-day, Tuesday, one-way", "This is the CPI item. It does not change."],
            ["2", "Live (or recorded) fetch: one airline + one OTA", "Same cell, two sources. Fee is split out of CPI price."],
            ["3", "60-day chart with a festival spike, then mean-reversion", "Daily index. Spikes are reviewed, not deleted."],
            ["4", "AAPI-M overlaid on a MoSPI airfare movement CSV", "This is how we augment CPI — monthly, comparable."],
            ["5", "Download cpi-airfare.csv; click a point → quotes", "Lineage. A statistician can defend the number."],
        ],
        [content_w * 0.08, content_w * 0.46, content_w * 0.46],
    ))
    story.append(Spacer(1, 3 * mm))
    story.append(p(
        "UI copy must say <b>Price Statistics Division</b>, not “book cheap flights”. Chart footer (always): "
        "Jevons elementary, Laspeyres aggregate, DGCA weights, base date = 100, CPI price excludes OTA convenience fee."
    ))

    # ----- 14 risks -----
    story.append(Paragraph("14.  Risks and how we answer them", s["h1"]))
    story.append(HLine())
    story.append(make_table(
        ["Risk", "Answer"],
        [
            ["Jury thinks we built MakeMyTrip", "Locked spec, index formula, CPI CSV, PSD labelling"],
            ["OTA blocks bots on demo day", "Mock + fixtures are the system of record; live is optional"],
            ["ToS / legal question", "Prototype adapters; production = ministry API; no PII"],
            ["Fares are not a stable item (baggage, brands)", "Reject spec mismatch; economy one-way only"],
            ["Too few routes", "DGCA concentration: top corridors carry a large share of traffic"],
            ["Engine disagrees with a hand calculation", "Unit tests for Jevons/Laspeyres are mandatory before UI"],
            ["Scope creep (ML, 100 OTAs, mobile app)", "Build order in §8.5; pitch lead has veto"],
        ],
        [content_w * 0.38, content_w * 0.62],
    ))

    # ----- 15 next 7 days -----
    story.append(Paragraph("15.  Work for the next seven days", s["h1"]))
    story.append(HLine())
    story.append(make_table(
        ["Owner (function)", "This week"],
        [
            ["All", "Read this PDF. Confirm roles. Freeze series names (AAPI-*)."],
            ["Stats lead", "Write one page: spec + formulae + base date + weight year. Pick 20+5 routes."],
            ["Validation", "Download DGCA city-pair passengers; draft weights CSV; sketch Diwali fixture."],
            ["Backend A", "Go API + Postgres; audit_log on quote review and compile finish."],
            ["Collectors", "Adapter protocol + mock that reads the fixture CSV."],
            ["Frontend", "Frame three screens; no need for real data yet."],
            ["PPT", "Draft idea-round text from sections 1–4 and 6. Deadline 20 September."],
        ],
        [content_w * 0.28, content_w * 0.72],
    ))
    story.append(Spacer(1, 5 * mm))
    story.append(Callout(
        "Locked decisions (do not reopen unless the whole team agrees)",
        "CPI price excludes OTA convenience fee. Official lead times are 21 / 60 days. Elementary index is Jevons; "
        "aggregate is Laspeyres with DGCA weights. Carry-forward max 7 days. Outliers go to REVIEW. Mock fixtures "
        "drive the demo; live scrape is not the critical path. We augment CPI — we do not replace it.",
        content_w,
    ))
    story.append(Spacer(1, 8 * mm))
    story.append(HLine(NAVY, 0.6))
    story.append(Paragraph(
        "References for the stats lead: MoSPI Expert Group report on CPI 2024 (airfare, 21/60-day windows, DGCA routes); "
        "ILO/IMF CPI Manual 2020 (Jevons at elementary level); US BLS airline-fares factsheet (fixed lead time and weekday); "
        "Statistics Canada air transportation index (web collection, then daily API). Full engineering detail: docs/HLD.md and docs/LLD.md.",
        s["small"],
    ))
    return story


def main():
    out = Path("/Users/agnibharay/Developer/SIH/docs/SIH26056_IAPI_Team_Plan.pdf")
    out.parent.mkdir(parents=True, exist_ok=True)

    frame_cover = Frame(
        MARGIN_L, 55 * mm, PAGE_W - MARGIN_L - MARGIN_R, PAGE_H - 70 * mm,
        id="cover",
    )
    frame_inner = Frame(
        MARGIN_L, MARGIN_B, PAGE_W - MARGIN_L - MARGIN_R, PAGE_H - MARGIN_T - MARGIN_B,
        id="inner",
    )
    doc = BaseDocTemplate(
        str(out),
        pagesize=A4,
        title="SIH26056 — India Airfare Price Index: Team Plan",
        author="SIH Team (internal)",
        subject="Real-time Airfare Price Index for India to augment CPI",
    )
    doc.addPageTemplates([
        PageTemplate(id="cover", frames=frame_cover, onPage=cover_page),
        PageTemplate(id="inner", frames=frame_inner, onPage=inner_page),
    ])
    doc.build(build_story())
    print(f"Wrote {out} ({out.stat().st_size} bytes)")


if __name__ == "__main__":
    main()
