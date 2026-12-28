#!/usr/bin/env python3
"""
Generate StratEdge Algo branded client deliverables for Vaidya Nidhi:
  1. Vaidya_Nidhi_Client_Quotation.pdf  (A4, 4-page executive quotation & comparison)
  2. Vaidya_Nidhi_Client_Proposal.pptx  (16:9 widescreen, 15-slide executive deck)

Usage:
    pip install reportlab python-pptx
    python client-docs/generate_client_docs.py

Edit the COMMERCIALS / PROVIDER / CLIENT constants below before re-generating
for a specific hospital proposal.
"""

from pathlib import Path
from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.enum.shapes import MSO_SHAPE
from pptx.enum.text import PP_ALIGN, MSO_ANCHOR
from pptx.util import Inches, Pt

from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER, TA_LEFT, TA_RIGHT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    HRFlowable,
    PageBreak,
    Paragraph,
    SimpleDocTemplate,
    Spacer,
    Table,
    TableStyle,
)

# ---------------------------------------------------------------------------
# EDITABLE BRAND & PROPOSAL CONFIGURATION
# ---------------------------------------------------------------------------
OUT_DIR = Path(__file__).resolve().parent

PROVIDER = {
    "name": "StratEdge Algo",
    "tagline": "A Next-Gen IT Services Company  |  Software Development",
    "contact": "Mr. Vijay Palaskar",
    "address": "Shop No. C-17, 2nd Floor, Bizz Tower, Chikalthana MIDC, Chhatrapati Sambhajinagar",
    "phone": "9767952409 / 8208485411",
    "email": "stratedgealgo@gmail.com",
    "web": "www.stratedgealgo.com",
}

CLIENT = {
    "name": "Endoworld Hospital & Khandagle Hospital & Maternity",
    "city": "Chhatrapati Sambhajinagar, Maharashtra",
    "scope_line": "Multi-Specialty Hospital OS  |  Web Portal · 18 Specialty Packs · 3 Mobile Apps · WhatsApp Bot",
    "subject": "Hospital Operating System (Vaidya Nidhi) Proposal & Quotation",
}

META = {
    "ref": "SEA/VN/2026/001",
    "date": "28 Dec 2026",
    "valid_days": "30 Days",
    "valid_until": "27 January 2027",
}

COMMERCIALS = {
    "standard_price": 450000,
    "discount_pct": 30,
    "discount_amount": 135000,
    "final_price": 315000,
    "final_words": "Rupees Three Lakh Fifteen Thousand Only",
    "amc_annual": 48000,
    "saas_starter_mo": 7500,
    "saas_pro_mo": 14500,
}

# Brand Palette (Matches Vaidya Nidhi v16 + StratEdge Algo identity)
HEX_SLATE = "#0F172A"
HEX_SLATE_SOFT = "#1E293B"
HEX_TEAL = "#0F766E"
HEX_TEAL_BRIGHT = "#14B8A6"
HEX_TEAL_SOFT = "#E6F6F4"
HEX_CRIMSON = "#B91C1C"
HEX_CRIMSON_SOFT = "#FEF2F2"
HEX_ACCENT = "#0284C7"
HEX_BG = "#F4F6F9"
HEX_BORDER = "#CBD5E1"
HEX_BORDER_LIGHT = "#E2E8F0"
HEX_MUTED = "#64748B"
HEX_INK = "#0F172A"
HEX_GREEN = "#15803D"
HEX_GREEN_BG = "#DCFCE7"
HEX_AMBER = "#B45309"


def rgb(hex_str: str) -> RGBColor:
    h = hex_str.lstrip("#")
    return RGBColor(int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16))


def inr(val: int) -> str:
    s = str(int(val))
    if len(s) <= 3:
        return f"₹{s}"
    last3 = s[-3:]
    rest = s[:-3]
    groups = []
    while len(rest) > 2:
        groups.insert(0, rest[-2:])
        rest = rest[:-2]
    if rest:
        groups.insert(0, rest)
    return f"₹{','.join(groups)},{last3}"


def _register_unicode_fonts():
    candidates = [
        ("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSans-Oblique.ttf"),
        ("/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf", "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf", "/usr/share/fonts/truetype/liberation/LiberationSans-Italic.ttf"),
    ]
    for reg, bold, italic in candidates:
        if Path(reg).exists() and Path(bold).exists():
            pdfmetrics.registerFont(TTFont("VNSans", reg))
            pdfmetrics.registerFont(TTFont("VNSans-Bold", bold))
            if Path(italic).exists():
                pdfmetrics.registerFont(TTFont("VNSans-Italic", italic))
            else:
                pdfmetrics.registerFont(TTFont("VNSans-Italic", reg))
            pdfmetrics.registerFontFamily("VNSans", normal="VNSans", bold="VNSans-Bold", italic="VNSans-Italic", boldItalic="VNSans-Bold")
            return "VNSans", "VNSans-Bold"
    return "Helvetica", "Helvetica-Bold"


# ===========================================================================
# 1. A4 4-PAGE CLIENT QUOTATION PDF (ReportLab)
# ===========================================================================
def build_quotation_pdf(pdf_path: Path):
    fn_reg, fn_bold = _register_unicode_fonts()
    c_slate = colors.HexColor(HEX_SLATE)
    c_teal = colors.HexColor(HEX_TEAL)
    c_teal_soft = colors.HexColor(HEX_TEAL_SOFT)
    c_crimson = colors.HexColor(HEX_CRIMSON)
    c_bg = colors.HexColor(HEX_BG)
    c_border = colors.HexColor(HEX_BORDER_LIGHT)
    c_muted = colors.HexColor(HEX_MUTED)
    c_ink = colors.HexColor(HEX_INK)
    c_green = colors.HexColor(HEX_GREEN)
    c_green_bg = colors.HexColor(HEX_GREEN_BG)
    c_white = colors.white

    doc = SimpleDocTemplate(
        str(pdf_path),
        pagesize=A4,
        leftMargin=13 * mm,
        rightMargin=13 * mm,
        topMargin=14 * mm,
        bottomMargin=15 * mm,
        title="Vaidya Nidhi — Client Quotation (StratEdge Algo)",
        author=PROVIDER["name"],
    )

    page_w = A4[0] - 26 * mm
    styles = getSampleStyleSheet()

    def st(name, **kw):
        base = ParagraphStyle(name, parent=styles["Normal"], fontName=fn_reg, fontSize=7.8, leading=10.2, textColor=c_ink)
        for k, v in kw.items():
            setattr(base, k, v)
        return base

    s_body = st("body", fontSize=7.1, leading=9.3)
    s_small = st("small", fontSize=6.4, leading=8.4, textColor=c_muted)
    s_bold = st("bold", fontName=fn_bold, fontSize=7.1, leading=9.3)
    s_cell = st("cell", fontSize=6.45, leading=8.4)
    s_cell_b = st("cellb", fontName=fn_bold, fontSize=6.45, leading=8.4)
    s_th = st("th", fontName=fn_bold, fontSize=6.2, leading=8.0, textColor=c_white)
    s_label = st("lbl", fontName=fn_bold, fontSize=6.1, leading=7.8, textColor=c_teal)
    s_note = st("note", fontSize=6.7, leading=9.1, textColor=colors.HexColor("#064E3B"))

    def section_bar(num: str, title: str):
        t = Table(
            [[
                Paragraph(f"<b>{num}</b>", st("sn", fontName=fn_bold, fontSize=7.8, textColor=c_white, alignment=TA_CENTER)),
                Paragraph(f"<b>{title}</b>", st("st", fontName=fn_bold, fontSize=8.4, textColor=c_slate)),
            ]],
            colWidths=[8.5 * mm, page_w - 8.5 * mm],
        )
        t.setStyle(TableStyle([
            ("BACKGROUND", (0, 0), (0, 0), c_slate),
            ("BACKGROUND", (1, 0), (1, 0), c_bg),
            ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
            ("LEFTPADDING", (0, 0), (0, 0), 2),
            ("RIGHTPADDING", (0, 0), (0, 0), 2),
            ("LEFTPADDING", (1, 0), (1, 0), 6),
            ("TOPPADDING", (0, 0), (-1, -1), 3.4),
            ("BOTTOMPADDING", (0, 0), (-1, -1), 3.4),
            ("LINEBELOW", (1, 0), (1, 0), 1.0, c_teal),
        ]))
        return t

    def draw_header_footer(canvas, doc_obj):
        canvas.saveState()
        w, h = A4
        page_num = doc_obj.page

        # Top thin brand bar
        canvas.setFillColor(c_slate)
        canvas.rect(0, h - 3.5 * mm, w * 0.68, 3.5 * mm, fill=1, stroke=0)
        canvas.setFillColor(c_teal)
        canvas.rect(w * 0.68, h - 3.5 * mm, w * 0.32, 3.5 * mm, fill=1, stroke=0)

        if page_num > 1:
            canvas.setFont(fn_bold, 9)
            canvas.setFillColor(c_crimson)
            canvas.drawString(13 * mm, h - 10 * mm, "Strat")
            sw = canvas.stringWidth("Strat", fn_bold, 9)
            canvas.setFillColor(c_slate)
            canvas.drawString(13 * mm + sw, h - 10 * mm, "Edge Algo")
            canvas.setFont(fn_reg, 6.5)
            canvas.setFillColor(c_muted)
            canvas.drawRightString(w - 13 * mm, h - 10 * mm, f"QUOTATION  |  {META['ref']}  |  VAIDYA NIDHI HOSPITAL OS")
            canvas.setStrokeColor(c_border)
            canvas.setLineWidth(0.5)
            canvas.line(13 * mm, h - 11.8 * mm, w - 13 * mm, h - 11.8 * mm)

        # Footer
        canvas.setStrokeColor(c_border)
        canvas.setLineWidth(0.5)
        canvas.line(13 * mm, 11.5 * mm, w - 13 * mm, 11.5 * mm)
        canvas.setFont(fn_reg, 5.5)
        canvas.setFillColor(c_muted)
        canvas.drawString(13 * mm, 8 * mm, f"{PROVIDER['name']}  |  C-17, Bizz Tower, Chikalthana MIDC, Chhatrapati Sambhajinagar  |  {PROVIDER['phone']}  |  {PROVIDER['web']}")
        canvas.setFont(fn_bold, 6.2)
        canvas.setFillColor(c_slate)
        canvas.drawRightString(w - 13 * mm, 8 * mm, f"Page {page_num} of 4")
        canvas.restoreState()

    story = []

    # ---- PAGE 1: BRAND HEADER, PARTIES, KPI STRIP, SCOPE, COMMERCIALS ----
    header_tbl = Table(
        [[
            Paragraph(
                f'<font color="{HEX_CRIMSON}"><b>Strat</b></font><font color="{HEX_SLATE}"><b>Edge Algo</b></font><br/>'
                f'<font size="7" color="{HEX_TEAL}"><b>{PROVIDER["tagline"]}</b></font>',
                st("logo", fontName=fn_bold, fontSize=18, leading=20),
            ),
            Table(
                [[
                    Paragraph(
                        f'<font size="11.5" color="#FFFFFF"><b>CLIENT QUOTATION</b></font><br/>'
                        f'<font size="7" color="#CBD5E1">Ref: {META["ref"]}</font><br/>'
                        f'<font size="6.6" color="#99F6E4">Date: {META["date"]}  |  Valid: {META["valid_days"]}</font>',
                        st("qb", alignment=TA_RIGHT, leading=11),
                    )
                ]],
                colWidths=[64 * mm],
                style=TableStyle([
                    ("BACKGROUND", (0, 0), (-1, -1), c_slate),
                    ("TOPPADDING", (0, 0), (-1, -1), 7),
                    ("BOTTOMPADDING", (0, 0), (-1, -1), 7),
                    ("RIGHTPADDING", (0, 0), (-1, -1), 9),
                    ("LEFTPADDING", (0, 0), (-1, -1), 7),
                    ("LINEBEFORE", (0, 0), (0, -1), 3, c_teal),
                ]),
            ),
        ]],
        colWidths=[page_w - 64 * mm, 64 * mm],
    )
    header_tbl.setStyle(TableStyle([("VALIGN", (0, 0), (-1, -1), "MIDDLE"), ("LEFTPADDING", (0, 0), (-1, -1), 0), ("RIGHTPADDING", (0, 0), (-1, -1), 0)]))
    story.append(header_tbl)
    story.append(Spacer(1, 3 * mm))

    # Parties card
    parties = Table(
        [[
            Paragraph(
                f'<font size="6.2" color="{HEX_TEAL}"><b>FROM (SERVICE PROVIDER)</b></font><br/>'
                f'<font size="8.4" color="{HEX_SLATE}"><b>{PROVIDER["name"]}</b></font><br/>'
                f'<b>{PROVIDER["contact"]}</b><br/>'
                f'{PROVIDER["address"]}<br/>'
                f'Ph: {PROVIDER["phone"]}<br/>'
                f'{PROVIDER["email"]}  |  {PROVIDER["web"]}',
                st("pf", fontSize=6.8, leading=9.3),
            ),
            Paragraph(
                f'<font size="6.2" color="{HEX_TEAL}"><b>PREPARED FOR (CLIENT)</b></font><br/>'
                f'<font size="8.4" color="{HEX_SLATE}"><b>{CLIENT["name"]}</b></font><br/>'
                f'{CLIENT["city"]}<br/><br/>'
                f'<b>Scope:</b> {CLIENT["scope_line"]}<br/>'
                f'<i>Subject: {CLIENT["subject"]}</i>',
                st("pt", fontSize=6.8, leading=9.3),
            ),
        ]],
        colWidths=[page_w / 2 - 1.5 * mm, page_w / 2 + 1.5 * mm],
    )
    parties.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_bg),
        ("BOX", (0, 0), (-1, -1), 0.6, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.6, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 7),
        ("RIGHTPADDING", (0, 0), (-1, -1), 7),
    ]))
    story.append(parties)
    story.append(Spacer(1, 3 * mm))

    # 4 KPI Cards
    kpi_w = page_w / 4
    kpi_data = [[
        Paragraph(f'<font size="5.8" color="{HEX_MUTED}"><b>STANDARD DEV. PRICE</b></font><br/><font size="11.5" color="{HEX_SLATE}"><b>{inr(COMMERCIALS["standard_price"])}</b></font><br/><font size="5.8" color="{HEX_GREEN}"><b>Save {inr(COMMERCIALS["discount_amount"])} ({COMMERCIALS["discount_pct"]}% OFF)</b></font>', st("k1", leading=11.8)),
        Paragraph(f'<font size="5.8" color="{HEX_TEAL}"><b>LAUNCH PROPOSAL PRICE</b></font><br/><font size="11.5" color="{HEX_TEAL}"><b>{inr(COMMERCIALS["final_price"])}</b></font><br/><font size="5.8" color="{HEX_MUTED}">Excl. GST &amp; charges (One-Time)</font>', st("k2", leading=11.8)),
        Paragraph(f'<font size="5.8" color="{HEX_MUTED}"><b>DEFECT SUPPORT</b></font><br/><font size="11.5" color="{HEX_SLATE}"><b>3 Months FREE</b></font><br/><font size="5.8" color="{HEX_MUTED}">Post Go-Live Bug-Fix Warranty</font>', st("k3", leading=11.8)),
        Paragraph(f'<font size="5.8" color="{HEX_MUTED}"><b>AMC (YR 2+) / SAAS OPT.</b></font><br/><font size="11.5" color="{HEX_SLATE}"><b>{inr(COMMERCIALS["amc_annual"])} / yr</b></font><br/><font size="5.8" color="{HEX_MUTED}">Or SaaS from {inr(COMMERCIALS["saas_starter_mo"])}/mo</font>', st("k4", leading=11.8)),
    ]]
    kpi_tbl = Table(kpi_data, colWidths=[kpi_w] * 4)
    kpi_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_white),
        ("BACKGROUND", (1, 0), (1, 0), c_teal_soft),
        ("BOX", (0, 0), (0, 0), 0.6, c_border),
        ("BOX", (1, 0), (1, 0), 1.0, c_teal),
        ("BOX", (2, 0), (2, 0), 0.6, c_border),
        ("BOX", (3, 0), (3, 0), 0.6, c_border),
        ("TOPPADDING", (0, 0), (-1, -1), 6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 7),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5),
    ]))
    story.append(kpi_tbl)
    story.append(Spacer(1, 3.5 * mm))

    # 01 Scope of Delivery
    story.append(section_bar("01", "Scope of Delivery — Vaidya Nidhi Multi-Tenant Hospital OS"))
    story.append(Spacer(1, 1.5 * mm))
    story.append(Paragraph("Complete, production-hardened healthcare platform: responsive Web Portal (desktop, tablet &amp; mobile browser), 30+ department-wise roles, 18 built-in specialty packs, automated HR/biometric payroll, and 3 native Flutter mobile apps (Android &amp; iOS).", s_body))
    story.append(Spacer(1, 1.8 * mm))

    scope_rows = [
        [Paragraph("MODULE GROUP", s_th), Paragraph("INCLUDED CAPABILITIES", s_th)],
        [Paragraph("Clinical Core (OPD, EMR, IPD)", s_cell_b), Paragraph("1-screen OPD registration with instant UHID, ABHA Scan &amp; Share, Waiting-Room TV Queue casting, 3-column Doctor EMR with Marathi/Hindi/English AI voice notes, keyboard e-Rx PDFs, visual IPD floor/bed map, nursing vitals/fluid I/O &amp; MAR, Admit &amp; 5-Dept Discharge Checklists locking Gate-Pass, AI discharge summaries &amp; QR wristbands.", s_cell)],
        [Paragraph("OT, ICU, Lab &amp; Radiology", s_cell_b), Paragraph("Surgery calendar, WHO Pre-Op Surgical Safety Checklist, anesthesia notes, CSSD sterile tray tracking, ICU ventilator logs, Blood Bank, Emergency/MLC register, LIS barcode tracking with HL7/ASTM analyzer bridge, browser DICOM/OHIF viewer &amp; auto-verified PDF reports.", s_cell)],
        [Paragraph("18 Built-In Specialty Packs", s_cell_b), Paragraph("Toggleable per hospital: Cardiology &amp; Cath Lab, Pathology B2B &amp; QC, Dental 32-Tooth Odontogram, Psychiatry (PIN vault, PHQ-9/GAD-7/MMSE), Pediatrics/NICU, IVF/Gynec (ART Act 2021 PDF), Ortho/Physio ROM, Ophthalmology OD/OS &amp; IOL, Oncology/Dialysis, Ayurveda, Neurology/Stroke, Maternity WHO Partograph, Endocrinology, Dermatology, ENT Audiogram, Gastro, Pulmonology &amp; Urology.", s_cell)],
        [Paragraph("Pharmacy, Store &amp; Billing", s_cell_b), Paragraph("FIFO batch/expiry pharmacy POS, Rx orders CRUD &amp; patient prescription upload, Short-Book, Schedule H/H1/X narcotics register, Central Store &amp; Linen, double-entry billing ledger, cash shifts, TPA/MJPJAY claim tracker, split bills, doctor payouts, Razorpay Route split settlements &amp; 1-click Tally Prime / Zoho Books export.", s_cell)],
        [Paragraph("HR, Biometric &amp; Unit Payroll", s_cell_b), Paragraph("Separate or combined payroll for Hospital, Canteen, Pathology &amp; Pharmacy (auto-synced staff directory), formula-driven PF/ESIC/MH PT/Doctor TDS 194J, double-shift/OT/night rules, biometric ADMS push &amp; Excel import/export, shift roster, holidays, salary history, advances/loans, F&amp;F settlements &amp; downloadable salary slip PDFs.", s_cell)],
        [Paragraph("Canteen, Vendors &amp; Ops Plus", s_cell_b), Paragraph("IPD diet sheets (Diabetic/Renal/Soft/NPO), visitor POS, wastage log, outsourced contractor tracking (Security, Housekeeping, Laundry, BMW) w/ penalties, plus 12 Command Plus modules: MGPS O₂ gas logs, Statutory License Vault, On-Call Board, HICC/HAI, SBAR handover, Porter dispatch, RFQ 3-Quote, Mortuary/MCCD, CRM, NPS feedback, PMJAY Charity &amp; Ambulance Fleet.", s_cell)],
        [Paragraph("3 Mobile Apps &amp; Channels", s_cell_b), Paragraph("Single Flutter codebase powering: (1) Patient Health Locker + QR Hospital Mode + ABHA trackers, (2) Doctor Companion (queue, voice rounds, remote lab approvals, payouts), and (3) Field Ops App (adaptive RBAC for Security + Code Violet SOS, Housekeeping, Canteen &amp; Phlebotomist w/ offline queue). Plus WhatsApp Business Bot, Lobby Kiosk &amp; 2-line website booking/report widgets.", s_cell)],
        [Paragraph("Security, Compliance &amp; AI", s_cell_b), Paragraph("Strict per-hospital data isolation, 30+ customizable role templates, immutable audit logs, 10 MB private document vault, 16-rule drug-interaction safety alerts, ICD-10/11 &amp; SNOMED-CT lookup, FHIR R4 patient bundles, 1-click NABH Audit Dossier PDF, Light/Dark mode, EN/MR/HI language switcher &amp; bring-your-own Gemini/OpenAI key controls.", s_cell)],
        [Paragraph("Deployment &amp; Training", s_cell_b), Paragraph("Cloud deployment on AWS/GCP (Mumbai region), legacy Palash / CSV data migration assistance, department-wise walkthrough &amp; staff onboarding documentation.", s_cell)],
    ]
    scope_tbl = Table(scope_rows, colWidths=[41 * mm, page_w - 41 * mm], repeatRows=1)
    scope_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 2.7),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 2.7),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(scope_tbl)
    story.append(Spacer(1, 2.5 * mm))

    # 02 Commercial Summary
    story.append(section_bar("02", "Commercial Summary (Dedicated Hospital Launch Quotation)"))
    story.append(Spacer(1, 1.4 * mm))
    comm_rows = [
        [Paragraph("DESCRIPTION", s_th), Paragraph("COVERAGE", s_th), Paragraph("AMOUNT (INR)", st("thr", fontName=fn_bold, fontSize=6.2, textColor=c_white, alignment=TA_RIGHT))],
        [Paragraph("Standard Development &amp; Licensing — Vaidya Nidhi Hospital OS (Web + 3 Mobile Apps)", s_cell_b), Paragraph("Full Suite + 18 Specialties", s_cell), Paragraph(f"{inr(COMMERCIALS['standard_price'])}.00", st("r1", fontSize=6.9, alignment=TA_RIGHT))],
        [Paragraph(f"Less: Chhatrapati Sambhajinagar Launch Partner Discount ({COMMERCIALS['discount_pct']}% OFF)", s_cell), Paragraph("One-Time Launch Offer", s_cell), Paragraph(f"− {inr(COMMERCIALS['discount_amount'])}.00", st("r2", fontSize=6.9, textColor=c_green, alignment=TA_RIGHT))],
        [Paragraph("FINAL DEDICATED DEPLOYMENT PRICE (EXCL. GST &amp; CHARGES)", st("fb", fontName=fn_bold, fontSize=6.9, textColor=c_white)), Paragraph("Includes 3-Mo Free Warranty", st("fc", fontSize=6.5, textColor=colors.HexColor("#CCFBF1"))), Paragraph(f"{inr(COMMERCIALS['final_price'])}.00", st("fr", fontName=fn_bold, fontSize=7.7, textColor=c_white, alignment=TA_RIGHT))],
    ]
    comm_tbl = Table(comm_rows, colWidths=[page_w - 69 * mm, 39 * mm, 30 * mm])
    comm_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("BACKGROUND", (0, 1), (-1, 1), c_white),
        ("BACKGROUND", (0, 2), (-1, 2), c_bg),
        ("BACKGROUND", (0, 3), (-1, 3), c_teal),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
        ("TOPPADDING", (0, 0), (-1, -1), 3.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 6),
        ("RIGHTPADDING", (0, 0), (-1, -1), 6),
    ]))
    story.append(comm_tbl)
    story.append(Spacer(1, 2 * mm))

    savings_box = Table(
        [[Paragraph(f"<b>✓ You Save {inr(COMMERCIALS['discount_amount'])} ({COMMERCIALS['discount_pct']}% OFF)</b>  |  Includes 3 Months FREE Go-Live Defect Support  |  Optional SaaS Model: Starter {inr(COMMERCIALS['saas_starter_mo'])}/mo · Multi-Specialty Pro {inr(COMMERCIALS['saas_pro_mo'])}/mo", st("sb", fontName=fn_bold, fontSize=6.4, textColor=c_green, alignment=TA_CENTER))]],
        colWidths=[page_w],
    )
    savings_box.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_green_bg),
        ("BOX", (0, 0), (-1, -1), 0.6, colors.HexColor("#86EFAC")),
        ("TOPPADDING", (0, 0), (-1, -1), 4),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 4),
    ]))
    story.append(savings_box)
    story.append(Spacer(1, 1.5 * mm))
    story.append(Paragraph(f"<b>Amount in Words:</b> {COMMERCIALS['final_words']} (one-time dedicated deployment price, exclusive of GST and applicable charges).", s_small))

    # ---- PAGE 2: PAYMENT SCHEDULE & THIRD-PARTY RUNNING COSTS ----
    story.append(PageBreak())
    story.append(Spacer(1, 2 * mm))
    story.append(section_bar("03", "Payment Schedule (40% / 30% / 30% Milestone Plan)"))
    story.append(Spacer(1, 2 * mm))
    m1 = int(COMMERCIALS["final_price"] * 0.40)
    m2 = int(COMMERCIALS["final_price"] * 0.30)
    m3 = COMMERCIALS["final_price"] - m1 - m2
    pay_rows = [
        [Paragraph("MILESTONE", s_th), Paragraph("SHARE", s_th), Paragraph("TRIGGER", s_th), Paragraph("AMOUNT (EXCL. GST)", st("tr", fontName=fn_bold, fontSize=6.2, textColor=c_white, alignment=TA_RIGHT))],
        [Paragraph("Milestone 1 — Kick-Off", s_cell_b), Paragraph("40%", s_cell_b), Paragraph("Upon quotation confirmation, server provisioning &amp; data import kick-off", s_cell), Paragraph(f"{inr(m1)}.00", st("p1", fontSize=7.2, alignment=TA_RIGHT))],
        [Paragraph("Milestone 2 — UAT Demo", s_cell_b), Paragraph("30%", s_cell_b), Paragraph("Upon staging / UAT acceptance &amp; department-wise walkthrough", s_cell), Paragraph(f"{inr(m2)}.00", st("p2", fontSize=7.2, alignment=TA_RIGHT))],
        [Paragraph("Milestone 3 — Go-Live", s_cell_b), Paragraph("30%", s_cell_b), Paragraph("Upon production Go-Live, mobile app handover &amp; staff training", s_cell), Paragraph(f"{inr(m3)}.00", st("p3", fontSize=7.2, alignment=TA_RIGHT))],
        [Paragraph("TOTAL (EXCL. GST &amp; CHARGES)", s_cell_b), Paragraph("100%", s_cell_b), Paragraph("Complete Vaidya Nidhi Platform Delivery", s_cell_b), Paragraph(f"<b>{inr(COMMERCIALS['final_price'])}.00</b>", st("p4", fontSize=7.6, alignment=TA_RIGHT))],
    ]
    pay_tbl = Table(pay_rows, colWidths=[42 * mm, 16 * mm, page_w - 88 * mm, 30 * mm])
    pay_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, 3), [c_white, c_bg]),
        ("BACKGROUND", (0, 4), (-1, 4), c_teal_soft),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
        ("TOPPADDING", (0, 0), (-1, -1), 5),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 5),
        ("LEFTPADDING", (0, 0), (-1, -1), 6),
        ("RIGHTPADDING", (0, 0), (-1, -1), 6),
    ]))
    story.append(pay_tbl)
    story.append(Spacer(1, 5 * mm))

    story.append(section_bar("04", "Cloud Hosting & Third-Party Running Costs (At Actuals)"))
    story.append(Spacer(1, 1.8 * mm))
    story.append(Paragraph("All cloud, payment gateway, messaging, AI, domain, and app-store charges are billed directly by the respective providers to the hospital with <b>zero vendor markup</b> from StratEdge Algo.", s_body))
    story.append(Spacer(1, 2 * mm))
    cost_rows = [
        [Paragraph("SERVICE", s_th), Paragraph("BILLING CYCLE", s_th), Paragraph("ESTIMATED RATE", s_th), Paragraph("HOW IT WORKS / NOTES", s_th)],
        [Paragraph("Cloud Server Hosting<br/>(AWS / GCP – Mumbai)", s_cell_b), Paragraph("Monthly invoice<br/>(AWS / Google)", s_cell), Paragraph("~₹1,800 – ₹3,500 / mo<br/>(excl. GST &amp; charges)", s_cell_b), Paragraph("2 vCPU / 4 GB RAM Docker VM (API + PostgreSQL 17 + Redis + DICOM viewer + daily backups). Scalable for 50–300+ beds.", s_cell)],
        [Paragraph("Domain Name &amp; SSL<br/>(HTTPS Certificate)", s_cell_b), Paragraph("Annual renewal", s_cell), Paragraph("~₹800 – ₹1,500 / yr", s_cell_b), Paragraph("Custom hospital domain (e.g. app.hospital.com) with free auto-renewing Let's Encrypt HTTPS.", s_cell)],
        [Paragraph("Firebase Cloud Messaging<br/>(FCM Push Alerts)", s_cell_b), Paragraph("NO BILL<br/>(Unlimited Push)", s_cell), Paragraph("₹0 / FREE<br/>(Spark &amp; Blaze plans)", s_cell_b), Paragraph("Instant push alerts for OPD queue turns, lab approvals, housekeeping turnaround &amp; Code Violet SOS.", s_cell)],
        [Paragraph("Razorpay Route Gateway<br/>(Split Settlements)", s_cell_b), Paragraph("Per-transaction fee<br/>(NO monthly bill)", s_cell), Paragraph("~2% per online txn<br/>(Setup &amp; AMC: ₹0)", s_cell_b), Paragraph("Direct bank split settlements across Hospital, Pharmacy &amp; Labs. Fee auto-deducted only on online payments.", s_cell)],
        [Paragraph("WhatsApp Business API<br/>(Meta — Optional)", s_cell_b), Paragraph("Monthly invoice<br/>(Per delivered msg)", s_cell), Paragraph("Utility/OTP: ~₹0.115<br/>Mktg: ~₹0.8631", s_cell_b), Paragraph("OPD booking confirmations, PDF bills/lab reports &amp; vaccine reminders. First 1,000 service replies/mo FREE.", s_cell)],
        [Paragraph("AI API — Gemini / OpenAI<br/>(Optional Voice &amp; SOAP)", s_cell_b), Paragraph("Pay-as-you-go<br/>token usage", s_cell), Paragraph("~₹0 – ₹1,200 / mo<br/>(Free tier available)", s_cell_b), Paragraph("Hospital controls its own API key &amp; monthly quota inside Settings. Powers Marathi/Hindi/English voice notes &amp; discharge summaries.", s_cell)],
        [Paragraph("SMS Backup (Optional)<br/>MSG91 / Twilio", s_cell_b), Paragraph("Prepaid credits<br/>+ DLT registration", s_cell), Paragraph("~₹0.15 – ₹0.25 / SMS", s_cell_b), Paragraph("Optional fallback OTP/alerts if WhatsApp/push is unreachable. Requires Indian DLT template registration.", s_cell)],
        [Paragraph("App Store Accounts<br/>(Play Store &amp; App Store)", s_cell_b), Paragraph("One-time (Google)<br/>Annual (Apple)", s_cell), Paragraph("Google: $25 one-time<br/>Apple: $99 / year", s_cell_b), Paragraph("Paid directly to Google/Apple only if publishing white-labeled apps under hospital's own store account.", s_cell)],
    ]
    cost_tbl = Table(cost_rows, colWidths=[37 * mm, 28 * mm, 32 * mm, page_w - 97 * mm], repeatRows=1)
    cost_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 3.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(cost_tbl)
    story.append(Spacer(1, 3.5 * mm))

    qs = Table(
        [[Paragraph(
            "<b>QUICK SUMMARY — HOW BILLS ARRIVE EACH MONTH</b><br/>"
            "Mandatory recurring bills: <b>Cloud Hosting (~₹1,800–₹3,500/mo excl. GST &amp; charges)</b> plus annual domain renewal (~₹800–₹1,500/yr). "
            "FCM Push notifications are <b>FREE</b>. Razorpay has zero monthly fee. WhatsApp, AI Voice Notes &amp; SMS are strictly optional — <b>₹0 if turned off</b>.",
            s_note,
        )]],
        colWidths=[page_w],
    )
    qs.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_teal_soft),
        ("BOX", (0, 0), (-1, -1), 0.7, c_teal),
        ("TOPPADDING", (0, 0), (-1, -1), 6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 8),
        ("RIGHTPADDING", (0, 0), (-1, -1), 8),
    ]))
    story.append(qs)

    # ---- PAGE 3: HOSTING ARCHITECTURE & COMPETITIVE COMPARISON ----
    story.append(PageBreak())
    story.append(Spacer(1, 2 * mm))
    story.append(section_bar("05", "Hosting Architecture — Docker on AWS vs. GCP (Mumbai Region)"))
    story.append(Spacer(1, 1.8 * mm))
    story.append(Paragraph("Vaidya Nidhi ships as a streamlined Docker stack (High-speed Go API + PostgreSQL 17 + Redis + React Offline-First PWA + Orthanc DICOM + automated daily backups). One Mumbai VM handles hundreds of daily OPD/IPD transactions at a fraction of legacy server costs.", s_body))
    story.append(Spacer(1, 2 * mm))
    host_rows = [
        [Paragraph("HOSTING OPTION", s_th), Paragraph("SPECS", s_th), Paragraph("EST. MONTHLY TOTAL", s_th), Paragraph("BEST FIT FOR", s_th)],
        [Paragraph("AWS Lightsail 4 GB<br/>(Recommended Baseline)", s_cell_b), Paragraph("2 vCPU / 4 GB RAM<br/>80 GB SSD + Static IP", s_cell), Paragraph("~₹2,100 – ₹2,500 / mo", s_cell_b), Paragraph("Best predictable bill for 25–75 bed multi-specialty hospitals with pharmacy, lab &amp; canteen.", s_cell)],
        [Paragraph("GCP Compute Engine<br/>e2-medium (asia-south1)", s_cell_b), Paragraph("2 vCPU / 4 GB RAM<br/>+ Persistent Disk", s_cell), Paragraph("~₹2,400 – ₹3,200 / mo", s_cell_b), Paragraph("Great if the hospital prefers Google Cloud credits and integrated Drive/Workspace billing.", s_cell)],
        [Paragraph("AWS EC2 t3.medium<br/>(High-Load / DICOM)", s_cell_b), Paragraph("2 vCPU / 4 GB RAM<br/>+ S3 DICOM Archive", s_cell), Paragraph("~₹3,200 – ₹4,500 / mo", s_cell_b), Paragraph("Recommended for 100+ beds, heavy CT/MRI archives, or multi-branch hospital groups.", s_cell)],
        [Paragraph("Managed HA Cluster<br/>(Multi-Branch SaaS)", s_cell_b), Paragraph("Managed PostgreSQL<br/>+ Auto-Scaled API", s_cell), Paragraph("~₹8,000 – ₹15,000+ / mo", s_cell_b), Paragraph("Enterprise 3+ hospital networks needing multi-AZ high availability &amp; SLA.", s_cell)],
    ]
    host_tbl = Table(host_rows, colWidths=[39 * mm, 32 * mm, 32 * mm, page_w - 103 * mm])
    host_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 3.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(host_tbl)
    story.append(Paragraph("<i>Note: USD-to-INR equivalents vary with exchange rates and exclude GST / heavy radiology archive egress.</i>", s_small))
    story.append(Spacer(1, 5 * mm))

    story.append(section_bar("06", "Platform & Cost Comparison — Vaidya Nidhi vs. Palash & Akhil Miracle HIS"))
    story.append(Spacer(1, 1.8 * mm))
    story.append(Paragraph("Typical regional Indian HMIS benchmarks range from ₹3.5L–₹8L+ upfront plus heavy per-module, per-bed, or annual renewal fees. Below is a practical capability and ownership comparison for a growing multi-specialty hospital.", s_body))
    story.append(Spacer(1, 2 * mm))
    cmp_rows = [
        [Paragraph("COMPARISON CRITERIA", s_th), Paragraph("VAIDYA NIDHI (STRATEDGE ALGO)", s_th), Paragraph("PALASH / AKHIL MIRACLE HIS (TYPICAL)", s_th)],
        [Paragraph("User Experience &amp; Devices", s_cell_b), Paragraph("Modern responsive web app (desktop, tablet &amp; mobile browser) + Dark/Light + EN/MR/HI", s_cell), Paragraph("Desktop-heavy legacy screens; limited mobile-browser ergonomics", s_cell)],
        [Paragraph("Offline-First Resilience", s_cell_b), Paragraph("Built-in local sync for Reception/OPD — keeps running during internet drops", s_cell), Paragraph("Often requires on-prem LAN server or stops when connectivity drops", s_cell)],
        [Paragraph("30+ Role-Specific Workspaces", s_cell_b), Paragraph("Each department sees its own tailored software app (7–8+ focused screens per role)", s_cell), Paragraph("Cluttered generic menus requiring extensive user training", s_cell)],
        [Paragraph("18 Specialty Packs Built In", s_cell_b), Paragraph("Dental, IVF, Cardio, Neuro, Maternity Partograph, ENT, Gastro, Ayurveda &amp; more included", s_cell), Paragraph("Specialty modules usually sold separately as paid add-ons", s_cell)],
        [Paragraph("Formula HR &amp; Biometric Payroll", s_cell_b), Paragraph("Separate/combined unit payroll (Hospital/Canteen/Lab/Pharma) + ADMS biometric push + Excel", s_cell), Paragraph("Basic attendance only or requires separate third-party HR software", s_cell)],
        [Paragraph("Canteen, Vendors &amp; Ops Plus", s_cell_b), Paragraph("Full Kitchen P&amp;L, BMW/Security penalties, MGPS O₂, SBAR, Mortuary, RFQ &amp; Fleet built in", s_cell), Paragraph("Rarely bundled together; managed on spreadsheets &amp; paper registers", s_cell)],
        [Paragraph("AI Voice Notes (MR / HI / EN)", s_cell_b), Paragraph("Hospital-owned Gemini/OpenAI key for SOAP notes, discharge summaries &amp; drug checks", s_cell), Paragraph("No customizable bring-your-own AI key or regional voice workflow", s_cell)],
        [Paragraph("3 Native Mobile Apps", s_cell_b), Paragraph("Patient Locker, Doctor Companion &amp; Field Ops (incl. Code Violet SOS) from day one", s_cell), Paragraph("Patient/Doctor apps typically billed separately per year", s_cell)],
        [Paragraph("Data Ownership &amp; Lock-In", s_cell_b), Paragraph("100% hospital-owned cloud server, database &amp; backups — zero vendor lock-in", s_cell), Paragraph("Proprietary formats; costly migration or ongoing seat renewals", s_cell)],
        [Paragraph("3-Year Est. TCO (Dedicated)", s_cell_b), Paragraph(f"<b>~{inr(COMMERCIALS['final_price'] + 2*COMMERCIALS['amc_annual'] + 3*26400)}</b> (incl. est. ₹2.2K/mo hosting &amp; Yr 2–3 AMC)", s_cell), Paragraph("Often ₹5.5L – ₹10L+ across base license, add-on packs, mobile apps &amp; AMC", s_cell)],
    ]
    cmp_tbl = Table(cmp_rows, colWidths=[41 * mm, 73 * mm, page_w - 114 * mm], repeatRows=1)
    cmp_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("BACKGROUND", (1, 0), (1, 0), c_teal),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.0),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 4.0),
        ("LEFTPADDING", (0, 0), (-1, -1), 5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5),
    ]))
    story.append(cmp_tbl)
    story.append(Spacer(1, 3.5 * mm))

    takeaway = Table(
        [[Paragraph(
            "<b>KEY TAKEAWAY FOR HOSPITAL MANAGEMENT</b><br/>"
            "One unified platform replaces separate HMIS, Pathology, Pharmacy, Canteen POS, Biometric Payroll, Asset Register, and Mobile App vendors — saving both recurring software renewals and daily staff coordination time.",
            s_note,
        )]],
        colWidths=[page_w],
    )
    takeaway.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_teal_soft),
        ("BOX", (0, 0), (-1, -1), 0.7, c_teal),
        ("TOPPADDING", (0, 0), (-1, -1), 6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 8),
        ("RIGHTPADDING", (0, 0), (-1, -1), 8),
    ]))
    story.append(takeaway)

    # ---- PAGE 4: WARRANTY, PREREQUISITES, TERMS & SIGNATURE BLOCK ----
    story.append(PageBreak())
    story.append(Spacer(1, 2 * mm))
    story.append(section_bar("07", "Warranty Support & Annual Maintenance Contract (AMC)"))
    story.append(Spacer(1, 1.8 * mm))
    amc_rows = [
        [Paragraph("SUPPORT PLAN", s_th), Paragraph("PERIOD", s_th), Paragraph("FEE", s_th), Paragraph("COVERAGE & INCLUSIONS", s_th)],
        [Paragraph("Go-Live Defect Support<br/>(Included in Dev. Price)", s_cell_b), Paragraph("Months 1 – 3<br/>(Post Go-Live)", s_cell), Paragraph("<b>FREE</b><br/>(Included)", s_cell), Paragraph("Bug fixes, stabilization, deployment tuning, and department-wise support for all delivered features.", s_cell)],
        [Paragraph("Standard Annual AMC<br/>(Recommended)", s_cell_b), Paragraph("Year 2 onwards<br/>(After 3-mo warranty)", s_cell), Paragraph(f"<b>{inr(COMMERCIALS['amc_annual'])} / year</b><br/>EXCL. GST", s_cell), Paragraph(f"{inr(COMMERCIALS['amc_annual']//12)}/mo eq. Covers security/OS patches, database backup checks, uptime monitoring, Razorpay/FCM/ABDM updates &amp; business-hours support.", s_cell)],
        [Paragraph("On-Demand Support<br/>(Optional, without AMC)", s_cell_b), Paragraph("As needed<br/>(Pay per request)", s_cell), Paragraph("₹2,500 – ₹5,000<br/>per minor task", s_cell), Paragraph("Available if the hospital opts out of annual AMC. Major custom feature requests are quoted separately.", s_cell)],
    ]
    amc_tbl = Table(amc_rows, colWidths=[39 * mm, 29 * mm, 29 * mm, page_w - 97 * mm])
    amc_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 3.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(amc_tbl)
    story.append(Spacer(1, 5 * mm))

    story.append(section_bar("08", "Client Prerequisites & Out-of-Scope Exclusions"))
    story.append(Spacer(1, 1.8 * mm))
    pre_tbl = Table(
        [[
            Paragraph(
                f'<font color="{HEX_TEAL}"><b>PREREQUISITES FROM HOSPITAL MANAGEMENT</b></font><br/><br/>'
                "• Master Excel/CSV exports of doctors, wards, beds, tariffs, staff &amp; existing patients (for smooth migration).<br/>"
                "• Hospital logo, GSTIN, registration no., NABH/ABDM HIP ID (if enrolled) &amp; letterhead details.<br/>"
                "• Bank details &amp; Razorpay KYC (for direct Route split settlements).<br/>"
                "• Hospital's own AWS / GCP billing account (100% data ownership).<br/>"
                "• Optional: Biometric device IP/model, Meta WhatsApp Business verification, DLT SMS templates &amp; Gemini/OpenAI API key.",
                st("pl", fontSize=6.8, leading=9.6),
            ),
            Paragraph(
                f'<font color="{HEX_CRIMSON}"><b>EXCLUSIONS (NOT PART OF DEV. PRICE)</b></font><br/><br/>'
                "• Third-party charges: AWS/GCP hosting, domain/SSL, Razorpay fees, WhatsApp, SMS, AI tokens &amp; app-store fees.<br/>"
                "• Physical hardware: barcode printers/scanners, tablets, TV displays, biometric machines &amp; network cabling.<br/>"
                "• Direct physical data entry from paper registers (CSV/SQL migration tools &amp; guidance are included).<br/>"
                "• Major new feature modules outside the documented scope.<br/>"
                "• Legal/statutory CA/NABH auditor certification fees.",
                st("pr", fontSize=6.8, leading=9.6),
            ),
        ]],
        colWidths=[page_w / 2 - 1 * mm, page_w / 2 + 1 * mm],
    )
    pre_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_bg),
        ("BOX", (0, 0), (-1, -1), 0.5, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.5, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 7),
        ("RIGHTPADDING", (0, 0), (-1, -1), 7),
    ]))
    story.append(pre_tbl)
    story.append(Spacer(1, 5 * mm))

    story.append(section_bar("09", "Key Terms & Conditions"))
    story.append(Spacer(1, 1.8 * mm))
    terms = [
        f"<b>1. Quotation Validity:</b> Valid for {META['valid_days']} from {META['date']} (up to {META['valid_until']}).",
        f"<b>2. Taxes &amp; Charges:</b> All prices quoted ({inr(COMMERCIALS['final_price'])} dedicated price, {inr(COMMERCIALS['amc_annual'])}/yr AMC, SaaS options, and third-party estimates) are <b>EXCLUSIVE of GST and applicable charges</b>.",
        "<b>3. Ownership &amp; Data Privacy:</b> All patient, clinical, billing, HR, payroll, and uploaded document records belong solely to the Hospital. Cloud infrastructure and encrypted daily backups remain under hospital control.",
        "<b>4. Multi-Branch / SaaS Option:</b> Hospitals preferring a monthly subscription over one-time dedicated deployment may choose Starter (₹7,500/mo) or Multi-Specialty Pro (₹14,500/mo) excl. GST &amp; third-party usage.",
        "<b>5. Change Requests:</b> Custom workflows requested outside the documented scope will be estimated and approved separately before development.",
        "<b>6. Acceptance:</b> Signed acceptance or Purchase Order together with Milestone 1 (40%) initiates production deployment and onboarding.",
    ]
    for ln in terms:
        story.append(Paragraph(ln, s_body))
        story.append(Spacer(1, 1.4 * mm))

    story.append(Spacer(1, 4 * mm))
    story.append(section_bar("10", "Acceptance & Authorization"))
    story.append(Spacer(1, 2.5 * mm))
    sig_tbl = Table(
        [[
            Paragraph(
                f'<font size="6.1" color="{HEX_TEAL}"><b>FOR STRATEDGE ALGO</b></font><br/>'
                f'<font size="9" color="{HEX_SLATE}"><b>{PROVIDER["contact"]}</b></font><br/>'
                f'<font size="6.7" color="{HEX_MUTED}">Authorized Signatory  |  {PROVIDER["name"]}</font><br/><br/><br/>'
                f'<font size="6.7">Signature &amp; Stamp &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; Date: {META["date"]}</font><br/>'
                f'<font size="6.4" color="{HEX_MUTED}">{PROVIDER["phone"]}  |  {PROVIDER["email"]}</font>',
                st("sf", fontSize=7, leading=10),
            ),
            Paragraph(
                f'<font size="6.1" color="{HEX_TEAL}"><b>ACCEPTED BY — HOSPITAL MANAGEMENT</b></font><br/>'
                f'<font size="9" color="{HEX_SLATE}"><b>Director / Medical Superintendent / Admin</b></font><br/>'
                f'<font size="6.7" color="{HEX_MUTED}">{CLIENT["city"]}</font><br/><br/><br/>'
                f'<font size="6.7">Authorized Signature &amp; Seal &nbsp;&nbsp;&nbsp;&nbsp; Date: ___ / ___ / 202__</font><br/>'
                f'<font size="6.4" color="{HEX_MUTED}">Name &amp; Hospital: __________________________________</font>',
                st("st2", fontSize=7, leading=10),
            ),
        ]],
        colWidths=[page_w / 2 - 1.5 * mm, page_w / 2 + 1.5 * mm],
    )
    sig_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_white),
        ("BOX", (0, 0), (-1, -1), 0.7, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.7, c_border),
        ("TOPPADDING", (0, 0), (-1, -1), 7),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 7),
        ("LEFTPADDING", (0, 0), (-1, -1), 8),
        ("RIGHTPADDING", (0, 0), (-1, -1), 8),
    ]))
    story.append(sig_tbl)
    story.append(Spacer(1, 5 * mm))
    story.append(Paragraph(
        f'<font color="{HEX_TEAL}"><b>Thank you for choosing {PROVIDER["name"]}  |  Modern Software Built for Indian Healthcare!</b></font><br/>'
        f'<font color="{HEX_MUTED}">Office: {PROVIDER["address"]}  |  {PROVIDER["web"]}</font>',
        st("end", fontSize=7.2, leading=10.5, alignment=TA_CENTER),
    ))

    doc.build(story, onFirstPage=draw_header_footer, onLaterPages=draw_header_footer)
    print(f"Generated PDF: {pdf_path} ({pdf_path.stat().st_size:,} bytes)")


# ===========================================================================
# 2. 16:9 WIDESCREEN CLIENT PROPOSAL PPTX (15 Slides)
# ===========================================================================
def add_rect(slide, x, y, w, h, fill_hex, line_hex=None, radius=False, line_pt=0.75):
    shape_type = MSO_SHAPE.ROUNDED_RECTANGLE if radius else MSO_SHAPE.RECTANGLE
    shp = slide.shapes.add_shape(shape_type, Inches(x), Inches(y), Inches(w), Inches(h))
    if radius:
        try:
            shp.adjustments[0] = 0.06
        except Exception:
            pass
    shp.fill.solid()
    shp.fill.fore_color.rgb = rgb(fill_hex)
    if line_hex:
        shp.line.color.rgb = rgb(line_hex)
        shp.line.width = Pt(line_pt)
    else:
        shp.line.fill.background()
    return shp


def add_text(slide, x, y, w, h, text, size=12, color=HEX_INK, bold=False, align=PP_ALIGN.LEFT, valign=MSO_ANCHOR.TOP, font="Calibri", line_spacing=1.18):
    tb = slide.shapes.add_textbox(Inches(x), Inches(y), Inches(w), Inches(h))
    tf = tb.text_frame
    tf.word_wrap = True
    tf.vertical_anchor = valign
    tf.margin_left = Inches(0.02)
    tf.margin_right = Inches(0.02)
    tf.margin_top = Inches(0.02)
    tf.margin_bottom = Inches(0.02)
    lines = text.split("\n")
    for idx, ln in enumerate(lines):
        p = tf.paragraphs[0] if idx == 0 else tf.add_paragraph()
        p.alignment = align
        p.line_spacing = line_spacing
        r = p.add_run()
        r.text = ln
        r.font.name = font
        r.font.size = Pt(size)
        r.font.bold = bold
        r.font.color.rgb = rgb(color)
    return tb


def slide_chrome(slide, eyebrow: str, title: str, subtitle: str, page_num: int, total: int = 15):
    # Subtle off-white background
    add_rect(slide, 0, 0, 13.333, 7.5, HEX_BG)
    # Top brand strip
    add_rect(slide, 0, 0, 9.2, 0.08, HEX_SLATE)
    add_rect(slide, 9.2, 0, 4.133, 0.08, HEX_TEAL)

    # Eyebrow pill
    add_rect(slide, 0.55, 0.32, 2.75, 0.28, HEX_TEAL_SOFT, radius=True)
    add_text(slide, 0.65, 0.34, 2.55, 0.24, eyebrow, size=9, color=HEX_TEAL, bold=True, valign=MSO_ANCHOR.MIDDLE)

    add_text(slide, 0.55, 0.66, 12.2, 0.52, title, size=26, color=HEX_SLATE, bold=True)
    add_text(slide, 0.55, 1.18, 12.2, 0.34, subtitle, size=12.5, color=HEX_MUTED)

    # Footer bar
    add_rect(slide, 0.55, 7.05, 12.23, 0.015, HEX_BORDER)
    add_text(slide, 0.55, 7.11, 10.5, 0.28, f"{PROVIDER['name']}  ·  Vaidya Nidhi Hospital OS  ·  Chhatrapati Sambhajinagar  ·  {META['date']}  ·  9767952409", size=9, color=HEX_MUTED)
    add_text(slide, 11.7, 7.11, 1.08, 0.28, f"{page_num} / {total}", size=9, color=HEX_SLATE, bold=True, align=PP_ALIGN.RIGHT)


def card_with_bullets(slide, x, y, w, h, heading, bullets, accent=HEX_TEAL, badge=""):
    add_rect(slide, x, y, w, h, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
    add_rect(slide, x, y, w, 0.06, accent)
    if badge:
        add_text(slide, x + 0.18, y + 0.14, w - 0.36, 0.2, badge.upper(), size=8, color=accent, bold=True)
        add_text(slide, x + 0.18, y + 0.32, w - 0.36, 0.34, heading, size=14, color=HEX_SLATE, bold=True)
        start_y = y + 0.72
    else:
        add_text(slide, x + 0.18, y + 0.16, w - 0.36, 0.34, heading, size=14, color=HEX_SLATE, bold=True)
        start_y = y + 0.56
    body = "\n".join(f"•  {b}" for b in bullets)
    add_text(slide, x + 0.18, start_y, w - 0.36, h - (start_y - y) - 0.14, body, size=10.6, color="#334155", line_spacing=1.32)


def build_proposal_pptx(pptx_path: Path):
    prs = Presentation()
    prs.slide_width = Inches(13.333)
    prs.slide_height = Inches(7.5)
    blank = prs.slide_layouts[6]

    # ---- SLIDE 1: HERO COVER ----
    s1 = prs.slides.add_slide(blank)
    add_rect(s1, 0, 0, 13.333, 7.5, HEX_SLATE)
    add_rect(s1, 0, 0, 13.333, 0.12, HEX_TEAL_BRIGHT)
    add_rect(s1, 9.6, 1.3, 3.3, 4.9, HEX_SLATE_SOFT, "#334155", radius=True)
    add_text(s1, 9.9, 1.65, 2.7, 0.3, "LIVE DEMO HIGHLIGHTS", size=9.5, color=HEX_TEAL_BRIGHT, bold=True)
    for idx, (num, lbl) in enumerate([
        ("30+", "Role-Specific Workspaces\nAcross 11 Departments"),
        ("18", "Built-In Specialty Packs\nCardio, IVF, Dental & More"),
        ("3 Apps", "Patient, Doctor & Field Ops\nAndroid & iOS (Flutter)"),
        ("100%", "Responsive Web UI\nDesktop · Tablet · Mobile"),
    ]):
        yy = 2.15 + idx * 0.96
        add_text(s1, 9.9, yy, 0.95, 0.55, num, size=19, color=HEX_TEAL_BRIGHT, bold=True, valign=MSO_ANCHOR.MIDDLE)
        add_text(s1, 10.9, yy, 1.75, 0.55, lbl, size=9.8, color="#CBD5E1", valign=MSO_ANCHOR.MIDDLE)

    add_rect(s1, 0.7, 1.0, 3.1, 0.34, "#134E4A", radius=True)
    add_text(s1, 0.85, 1.02, 2.8, 0.3, "CLIENT REVIEW & PROJECT PROPOSAL", size=9.5, color="#5EEAD4", bold=True, valign=MSO_ANCHOR.MIDDLE)

    add_text(s1, 0.7, 1.65, 8.4, 1.45, "Vaidya Nidhi\nComplete Hospital Operating System", size=39, color="#FFFFFF", bold=True, line_spacing=1.08)
    add_text(s1, 0.7, 3.35, 8.2, 0.75, "One calm, offline-first platform connecting OPD, IPD, OT, ICU, Lab/RIS, Pharmacy, Canteen, Formula Payroll, 18 Specialties, 3 Mobile Apps & WhatsApp.", size=15.5, color="#CBD5E1", line_spacing=1.35)

    for i, tag in enumerate(["Smart OPD & EMR", "18 Specialties", "Biometric Payroll", "NABH & ABDM", "3 Mobile Apps"]):
        add_rect(s1, 0.7 + i * 1.68, 4.45, 1.56, 0.38, HEX_SLATE_SOFT, "#334155", radius=True)
        add_text(s1, 0.7 + i * 1.68, 4.47, 1.56, 0.34, tag, size=9.3, color="#E2E8F0", bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)

    add_text(s1, 0.7, 5.45, 8.5, 0.4, f"Prepared for:  {CLIENT['name']}", size=13, color="#FFFFFF", bold=True)
    add_text(s1, 0.7, 5.82, 8.5, 0.35, f"{CLIENT['city']}   ·   Live Demo Ready", size=11.5, color="#94A3B8")

    add_rect(s1, 0.7, 6.65, 11.9, 0.015, "#334155")
    add_text(s1, 0.7, 6.76, 11.9, 0.4, f"{META['date']}   ·   {PROVIDER['name']}   |   {PROVIDER['contact']}   |   {PROVIDER['phone']}   |   {PROVIDER['web']}", size=10.5, color="#94A3B8")

    # ---- SLIDE 2: OVERVIEW ----
    s2 = prs.slides.add_slide(blank)
    slide_chrome(s2, "01 · OVERVIEW", "One Platform for Every Hospital Department", "Replacing fragmented desktop software, paper registers, and disconnected WhatsApp groups.", 2)
    stats = [
        ("30+", "Roles & Sub-Roles", "Dedicated workspace per team"),
        ("18", "Specialty Packs", "Toggleable clinical verticals"),
        ("3 Apps", "Mobile Suite", "Patient, Doctor & Field Ops"),
        ("12", "Ops Plus Modules", "MGPS, HICC, Fleet, RFQ & more"),
        ("24×7", "Offline Resilience", "OPD runs during internet drops"),
    ]
    for i, (num, lbl, sub) in enumerate(stats):
        xx = 0.55 + i * 2.48
        add_rect(s2, xx, 1.82, 2.32, 1.38, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s2, xx, 1.82, 2.32, 0.07, HEX_TEAL if i % 2 == 0 else HEX_ACCENT)
        add_text(s2, xx + 0.16, 1.98, 2.0, 0.52, num, size=27, color=HEX_TEAL, bold=True)
        add_text(s2, xx + 0.16, 2.52, 2.0, 0.3, lbl, size=12, color=HEX_SLATE, bold=True)
        add_text(s2, xx + 0.16, 2.82, 2.0, 0.28, sub, size=9.8, color=HEX_MUTED)

    card_with_bullets(s2, 0.55, 3.55, 3.92, 3.15, "Clinical Excellence", [
        "1-screen OPD registration & TV Queue casting",
        "Marathi, Hindi & English AI voice notes → SOAP",
        "Visual IPD floor/bed map & 5-dept discharge check",
        "WHO OT safety checklist & ICU ventilator charts",
        "16-rule drug interaction alerts & ICD-10/11 lookup",
    ], HEX_TEAL, "Pillar 1")
    card_with_bullets(s2, 4.71, 3.55, 3.92, 3.15, "Business & Operations", [
        "Double-entry billing, TPA/MJPJAY & Tally export",
        "FIFO Pharmacy POS, narcotics & Short-Book",
        "Full Canteen diet sheets, visitor POS & wastage log",
        "Separate or combined payroll with biometric push",
        "Razorpay Route direct split bank settlements",
    ], HEX_ACCENT, "Pillar 2")
    card_with_bullets(s2, 8.87, 3.55, 3.92, 3.15, "Patient Trust & Growth", [
        "Universal Family Health Locker mobile app",
        "Hospital-branded WhatsApp Business OPD bot",
        "2-line booking & report portal website widgets",
        "Public Lobby Check-In Kiosk & QR wristbands",
        "100% responsive across phone, tablet & desktop",
    ], HEX_SLATE, "Pillar 3")

    # ---- SLIDE 3: ROLES & DEPARTMENTS ----
    s3 = prs.slides.add_slide(blank)
    slide_chrome(s3, "02 · PEOPLE & ACCESS", "11 Departments & 30+ Tailored Workspaces", "Every staff member signs into a calm, focused application — not an overwhelming generic ERP.", 3)
    depts = [
        ("Leadership", "Hospital Admin, Med. Superintendent, Super Admin (5 SaaS sub-roles)"),
        ("Doctors & OT", "Senior Consultant, RMO / Asst Doc, Anesthetist, Physiotherapist"),
        ("Nursing", "Matron (Nursing Head), ICU Sister, Ward Brother/Sister"),
        ("Pathology", "Chief Pathologist, Lab Technician, Phlebotomist"),
        ("Radiology", "MD Radiologist, CT/MRI/USG Technician (OHIF DICOM viewer)"),
        ("Pharmacy", "Chief Pharmacist, Medical Store Cashier, Central Store Manager"),
        ("Canteen", "Canteen Manager, Clinical Dietitian, Kitchen & Delivery Staff"),
        ("Front & Billing", "Front Desk Reception, Billing Exec, Shift Cashier, TPA/MJPJAY Desk"),
        ("HR & Accounts", "HR Manager, Accountant (Tally/Zoho), MRD Officer"),
        ("Facility & Ops", "Biomedical Engineer, Security Guard (SOS), Housekeeping, Ambulance"),
        ("Patient & GP", "Patient (Health Locker), Family Caregiver, Referring GP"),
        ("Access Control", "Customizable 30-role permission matrix + Department Quick Demo Login"),
    ]
    for idx, (dname, desc) in enumerate(depts):
        col = idx % 3
        row = idx // 3
        xx = 0.55 + col * 4.15
        yy = 1.78 + row * 1.28
        add_rect(s3, xx, yy, 3.92, 1.12, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s3, xx, yy, 0.08, 1.12, HEX_TEAL if row % 2 == 0 else HEX_ACCENT)
        add_text(s3, xx + 0.2, yy + 0.14, 3.55, 0.3, dname, size=13, color=HEX_SLATE, bold=True)
        add_text(s3, xx + 0.2, yy + 0.46, 3.55, 0.56, desc, size=10.2, color=HEX_MUTED, line_spacing=1.22)

    # ---- SLIDE 4: CLINICAL CORE ----
    s4 = prs.slides.add_slide(blank)
    slide_chrome(s4, "03 · CLINICAL CORE", "OPD Smart Queue, Doctor 3-Column EMR & Live IPD", "Built for high-volume Indian OPDs — reducing consultation & discharge turnaround time.", 4)
    card_with_bullets(s4, 0.55, 1.82, 3.92, 4.85, "Front Desk & OPD Queue", [
        "1-screen registration with instant UHID",
        "ABDM Scan & Share QR check-in",
        "Waiting-room Smart TV queue board",
        "Token call notifications on WhatsApp & app",
        "Works offline during broadband outages",
        "Self-service Lobby Kiosk check-in mode",
        "80mm thermal slip & QR wristband printing",
    ], HEX_TEAL, "Reception")
    card_with_bullets(s4, 4.71, 1.82, 3.92, 4.85, "Doctor 3-Column EMR", [
        "Past visits, labs & allergies side-by-side",
        "Marathi, Hindi & English voice-to-SOAP AI",
        "Keyboard-first rapid e-prescription builder",
        "16-rule drug interaction safety alerts",
        "ICD-10/11 & SNOMED-CT diagnosis lookup",
        "1-click branded prescription PDF share",
        "Referring GP portal for partner clinics",
    ], HEX_ACCENT, "Clinicians")
    card_with_bullets(s4, 8.87, 1.82, 3.92, 4.85, "IPD Wards & Discharge", [
        "Live floor/bed status map (Free/Occupied/Clean)",
        "Nursing vitals, fluid I/O & MAR charting",
        "AI-assisted 1-click Discharge Summaries",
        "5-Dept Discharge Clearance Checklist",
        "Locks Security Exit Gate-Pass until cleared",
        "Auto-alerts Housekeeping for bed turnaround",
        "Digital Consent Signature Pad & Patient 360°",
    ], HEX_SLATE, "In-Patient Care")

    # ---- SLIDE 5: OT, ICU, LAB & PHARMACY ----
    s5 = prs.slides.add_slide(blank)
    slide_chrome(s5, "04 · DIAGNOSTICS & PHARMACY", "OT, ICU, Lab/RIS-PACS & Complete Medical Store", "Closing every clinical & inventory leak between operation theatres, labs, and pharmacy counters.", 5)
    card_with_bullets(s5, 0.55, 1.82, 5.95, 2.35, "OT, CSSD & ICU Critical Care", [
        "Surgery calendar, WHO Pre-Op Surgical Safety Checklist & anesthesia logs",
        "OT consumables billing, sterile CSSD tray tracking & implant serial registry",
        "ICU ventilator flowsheet, Emergency / MLC register & Blood Bank cross-match",
    ], HEX_CRIMSON, "Critical Care")
    card_with_bullets(s5, 6.83, 1.82, 5.95, 2.35, "LIS Pathology & RIS-PACS Radiology", [
        "Barcode sample tracking, home-collection phlebotomist routing & auto-verify rules",
        "Standalone TCP/HL7 analyzer bridge for automated pathology machine ingestion",
        "Built-in browser DICOM / OHIF viewer (Orthanc) + multi-parameter trend PDFs",
    ], HEX_ACCENT, "Diagnostics")
    card_with_bullets(s5, 0.55, 4.42, 5.95, 2.28, "Pharmacy & Attached Medical Store", [
        "FIFO batch/expiry alerts, fast POS billing & generic/salt substitute search",
        "Full Rx order CRUD, order history & direct patient prescription upload",
        "Schedule H/H1/X narcotics register, Short-Book reorder wish-list & GRN POs",
    ], HEX_TEAL, "Pharmacy")
    card_with_bullets(s5, 6.83, 4.42, 5.95, 2.28, "Billing, TPA, MJPJAY & Tally Sync", [
        "Double-entry immutable ledger, cash shift drawers, split bills & advance deposits",
        "Multi-stage cashless TPA / MJPJAY claim tracker & doctor payout engine",
        "1-click Tally Prime XML, Zoho Books CSV & Excel (.xlsx) workbook exports",
    ], HEX_SLATE, "Finance")

    # ---- SLIDE 6: 18 SPECIALTY PACKS ----
    s6 = prs.slides.add_slide(blank)
    slide_chrome(s6, "05 · 18 SPECIALTY PACKS", "Toggleable Clinical Verticals — All Built In", "Enable only the departments your hospital runs; switch on new specialties anytime with zero reinstall.", 6)
    packs = [
        ("Cardiology & Cath Lab", "NPPA stent barcode, 90-min D2B, ECG/Echo/TMT/Holter"),
        ("Dental & Maxillofacial", "32-tooth Odontogram, RCT plans, lab orders, EMIs"),
        ("IVF, Fertility & Gynec", "IUI/IVF/ICSI cycles, cryo-tank, ART Act 2021 PDF"),
        ("Pediatrics & NICU", "IAP growth SVG, incubator logs, vaccine reminders"),
        ("Pathology & Diagnostics", "B2B centers, delta auto-verify, Levey-Jennings QC"),
        ("Psychiatry & Psychology", "PIN-locked vault, PHQ-9/GAD-7/MMSE, tele-video"),
        ("Ortho & Physiotherapy", "Implant serials, physio packages, ROM chart"),
        ("Ophthalmology", "OD/OS refraction grid, IOL calc, optical orders"),
        ("Oncology & Dialysis", "BSA chemo calc, dialyzer reuse & session vitals"),
        ("Ayurveda & Panchakarma", "Prakriti quiz, therapy calendar & herbal indent"),
        ("Neurology & Stroke", "NIHSS, GCS & FAST thrombolysis checklists"),
        ("Maternity & Labor", "Interactive WHO Partograph SVG delivery chart"),
        ("Endocrinology", "HbA1c trends & sliding-scale insulin logs"),
        ("Dermatology", "Body-map lesion tracker & cosmetic sessions"),
        ("ENT & Audiology", "Interactive Pure-Tone Audiogram SVG graph"),
        ("Gastro & Endoscopy", "Endoscopy findings & biopsy sample links"),
        ("Pulmonology / Chest", "Spirometry PFT (FEV1/FVC) & sleep logs"),
        ("Urology & Nephrology", "IPSS symptom score & uroflowmetry tracker"),
    ]
    for idx, (pname, pdesc) in enumerate(packs):
        col = idx % 3
        row = idx // 3
        xx = 0.55 + col * 4.15
        yy = 1.72 + row * 0.85
        add_rect(s6, xx, yy, 3.92, 0.72, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s6, xx, yy, 0.07, 0.72, HEX_TEAL if (idx % 3 == 0) else (HEX_ACCENT if idx % 3 == 1 else HEX_SLATE))
        add_text(s6, xx + 0.16, yy + 0.09, 3.6, 0.25, pname, size=11.2, color=HEX_SLATE, bold=True)
        add_text(s6, xx + 0.16, yy + 0.35, 3.6, 0.28, pdesc, size=9.2, color=HEX_MUTED)

    # ---- SLIDE 7: HR, BIOMETRIC & PAYROLL ----
    s7 = prs.slides.add_slide(blank)
    slide_chrome(s7, "06 · HR, BIOMETRIC & PAYROLL", "Formula-Driven Attendance & Multi-Unit Payroll", "Built specifically for Indian hospitals with separate or combined staff payroll across units.", 7)
    card_with_bullets(s7, 0.55, 1.82, 5.95, 2.35, "Separate OR Combined Unit Payroll", [
        "Hospital Admin chooses Combined or Separate payroll for Hospital, Canteen, Pathology & Pharmacy",
        "Staff directories stay automatically synced across units — zero duplicate entry",
        "Every employee gets their own 'My Space' (attendance, slips, leaves, docs, history)",
    ], HEX_TEAL, "Unit Control")
    card_with_bullets(s7, 6.83, 1.82, 5.95, 2.35, "Formula-Driven Statutory Compliance", [
        "Global & per-employee toggleable PF (12%), ESIC (0.75% ≤ ₹21k), MH PT (₹200) & Doctor TDS 194J (10%)",
        "Staff without PF receive full salary cleanly — zero manual Excel overrides",
        "Generates PF ECR, ESIC CSV, MH PT Form III, Form 16 draft & Bank NEFT payout sheets",
    ], HEX_ACCENT, "Payroll Engine")
    card_with_bullets(s7, 0.55, 4.42, 5.95, 2.28, "Biometric Sync & Shift Management", [
        "Direct ADMS biometric machine push webhook + Excel/CSV punch import & export",
        "Handles double-shifts (16h), late marks, night duty allowance & month-end payroll locking",
        "Weekly duty roster planner, holiday calendar & salary revision history",
    ], HEX_SLATE, "Attendance")
    card_with_bullets(s7, 6.83, 4.42, 5.95, 2.28, "Full Lifecycle & Previous History", [
        "Employee document vault with expiry reminders (licenses, police verification, IDs)",
        "Staff advances, loan EMI deductions & Full-and-Final (F&F) exit settlements",
        "Archive view of previous months' salary slips with instant PDF & WhatsApp sharing",
    ], HEX_CRIMSON, "Staff Self-Service")

    # ---- SLIDE 8: CANTEEN, VENDORS & OPS PLUS ----
    s8 = prs.slides.add_slide(blank)
    slide_chrome(s8, "07 · CANTEEN & COMMAND PLUS", "Kitchen P&L, Outsourced Vendors & 12 Ops Modules", "Complete non-clinical control — zero blind spots across hospital support services.", 8)
    card_with_bullets(s8, 0.55, 1.82, 4.0, 4.85, "Canteen & Dietary Suite", [
        "Live IPD diet sheet (Diabetic, Renal, Soft, NPO)",
        "Visitor counter POS & staff meal coupons",
        "Daily menu planner & room-attendant orders",
        "Grocery/vegetable purchase orders & stock",
        "Daily wastage & spoilage loss tracker",
        "Monthly / yearly collection & P&L analytics",
        "Bedside tray QR delivery confirmation",
    ], HEX_TEAL, "Food Services")
    card_with_bullets(s8, 4.75, 1.82, 4.0, 4.85, "Outsourced Vendor Engine", [
        "Security, Housekeeping, Laundry & BMW",
        "Automated shift attendance vs contract SLA",
        "Shortfall penalty auto-calculation",
        "PF / ESIC / Police Verification vaults",
        "Monthly contractor invoice reconciliation",
        "Biomedical equipment AMC & expiry alerts",
        "Petty cash vouchers w/ dual approval",
    ], HEX_ACCENT, "Contracts & HR")
    card_with_bullets(s8, 8.95, 1.82, 3.83, 4.85, "12 Command Center Plus", [
        "MGPS Oxygen & Gas manifold PSI logs",
        "Statutory License Vault (Fire NOC, AERB)",
        "Live On-Call Doctor Board",
        "HICC / HAI infection surveillance",
        "SBAR nursing shift handover log",
        "Porter & wheelchair dispatch tracker",
        "RFQ 3-Quote, Mortuary/MCCD, CRM, NPS, Charity & Ambulance Fleet",
    ], HEX_SLATE, "Ops Plus")

    # ---- SLIDE 9: 3 MOBILE APPS ----
    s9 = prs.slides.add_slide(blank)
    slide_chrome(s9, "08 · MOBILE SUITE & KIOSK", "3 Native Flutter Apps (Android & iOS) + Lobby Kiosk", "Unified mobile design matching the web brand — complete with dark mode and offline resilience.", 9)
    apps = [
        ("Consumer Health Locker", "Public · Patients & Families", HEX_TEAL, [
            "Chronological family records across partner hospitals",
            "Reception QR Hospital Mode (live queue & doctors)",
            "Synced Vaccination, Pill Reminder & ABHA Cards",
            "Razorpay consultation payment ready",
        ]),
        ("Doctor Companion App", "Public · Consultants & RMOs", HEX_ACCENT, [
            "Live OPD waiting, ward rounds & OT KPIs",
            "Marathi / Hindi / English AI voice round notes",
            "Remote Lab & Radiology report approval",
            "Real-time revenue & payout dashboard",
        ]),
        ("Hospital Field Ops App", "Internal · Role-Adaptive RBAC", HEX_SLATE, [
            "Security: QR passes, gate-pass, NICU match & SOS",
            "Housekeeping: discharge bed-ready & hygiene QR",
            "Canteen: bedside tray QR delivery checklist",
            "Phlebotomist: sample pickup barcode + offline sync",
        ]),
    ]
    for i, (atitle, asub, acolor, abullets) in enumerate(apps):
        xx = 0.55 + i * 4.15
        card_with_bullets(s9, xx, 1.82, 3.92, 3.6, atitle, abullets, acolor, asub)

    add_rect(s9, 0.55, 5.65, 12.23, 1.05, "#FFFFFF", HEX_TEAL, radius=True, line_pt=1.2)
    add_text(s9, 0.85, 5.8, 11.6, 0.3, "PLUS: PUBLIC LOBBY KIOSK & 2-LINE WEBSITE WIDGETS", size=10.5, color=HEX_TEAL, bold=True)
    add_text(s9, 0.85, 6.12, 11.6, 0.45, "Patients can self-check-in on a reception tablet, book OPD appointments directly on endoworldhospital.com via a 2-line JS snippet, and safely download OTP-verified PDF lab reports from the brand-matched Report Portal.", size=11, color="#334155")

    # ---- SLIDE 10: AI, WHATSAPP & PAYMENTS ----
    s10 = prs.slides.add_slide(blank)
    slide_chrome(s10, "09 · SMART AUTOMATION", "WhatsApp Bot, Regional AI & Split Settlements", "Meet patients where they already are — while giving hospitals full control over AI costs.", 10)
    card_with_bullets(s10, 0.55, 1.82, 3.92, 4.85, "Hospital WhatsApp Bot", [
        "Branded under the hospital's own number",
        "Conversational OPD booking & rescheduling",
        "Live token turn alerts before visit",
        "Instant PDF delivery: Rx, Lab Reports, GST Bills",
        "In-room attendant canteen ordering",
        "Automated vaccine & IVF follow-up alerts",
    ], HEX_GREEN, "Messaging")
    card_with_bullets(s10, 4.71, 1.82, 3.92, 4.85, "AI Assistant (BYOK Control)", [
        "Supports Google Gemini or OpenAI keys",
        "Hospital sets monthly quota inside Settings",
        "1-click 'Test Connection' & live usage meter",
        "Voice-to-SOAP notes in MR, HI & EN",
        "Drafts IPD discharge summaries in seconds",
        "₹0 cost whenever AI features are switched off",
    ], HEX_ACCENT, "Intelligence")
    card_with_bullets(s10, 8.87, 1.82, 3.92, 4.85, "Razorpay Route & Tally", [
        "UPI, Cards, Netbanking & QR checkout",
        "Automatic direct bank split settlements",
        "Separate GST account for attached pharmacy",
        "Signed webhook reconciliation prevents errors",
        "Tally Prime XML & Zoho Books CSV exports",
        "Zero monthly gateway fee (pay per txn only)",
    ], HEX_SLATE, "Payments")

    # ---- SLIDE 11: SECURITY & COMPLIANCE ----
    s11 = prs.slides.add_slide(blank)
    slide_chrome(s11, "10 · SECURITY & COMPLIANCE", "Strict Hospital Isolation, ABDM & NABH Readiness", "Engineered from day one for patient privacy, audit clarity, and national healthcare standards.", 11)
    sec_cards = [
        ("Strict Hospital Data Isolation", "Every hospital operates in a logically sealed data vault enforced at the database engine itself — preventing any cross-hospital leak.", HEX_SLATE),
        ("30+ Role Permission Matrix", "Admins control exactly who can view, create, edit, approve, or export across every module with server-side privilege checks.", HEX_TEAL),
        ("1-Click NABH Audit Dossier PDF", "Compiles quality incidents, statutory licenses, HICC logs, MGPS checks & compliance records into an inspection-ready PDF.", HEX_ACCENT),
        ("ABDM M1 / M2 / M3 & FHIR R4", "Supports ABHA numbers, Scan & Share check-in, consent-based record locker, and standard FHIR R4 Patient Bundle exports.", HEX_GREEN),
        ("Encrypted Key & File Vault", "API keys encrypted at rest; 10 MB private uploads validated by file content type (PDF/JPG/PNG) with immutable audit trails.", HEX_CRIMSON),
        ("Daily Automated Backups", "Scheduled PostgreSQL backups + encrypted off-site retention keep hospital records safe from accidental deletion or hardware failure.", HEX_SLATE),
    ]
    for idx, (stitle, sdesc, scolor) in enumerate(sec_cards):
        col = idx % 3
        row = idx // 3
        xx = 0.55 + col * 4.15
        yy = 1.82 + row * 2.45
        add_rect(s11, xx, yy, 3.92, 2.2, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s11, xx, yy, 3.92, 0.08, scolor)
        add_text(s11, xx + 0.22, yy + 0.28, 3.48, 0.45, stitle, size=14, color=HEX_SLATE, bold=True)
        add_text(s11, xx + 0.22, yy + 0.85, 3.48, 1.15, sdesc, size=11, color="#475569", line_spacing=1.35)

    # ---- SLIDE 12: COMPETITIVE COMPARISON ----
    s12 = prs.slides.add_slide(blank)
    slide_chrome(s12, "11 · COMPETITIVE EDGE", "Vaidya Nidhi vs. Palash HMIS & Akhil Miracle HIS", "Built with modern cloud speed, mobile apps, and AI — without legacy licensing lock-in.", 12)
    rows = [
        ("Capability", "Vaidya Nidhi (StratEdge Algo)", "Legacy HMIS (Palash / Akhil)"),
        ("Modern Responsive UI (Mobile Browser)", "✓ Full Desktop, Tablet & Phone", "Desktop-centric; limited mobile UX"),
        ("Offline-First Reception Sync", "✓ Keeps running during internet drops", "Often LAN-dependent or halts"),
        ("18 Specialty Packs Included", "✓ Toggleable, all built in", "Usually billed as paid add-ons"),
        ("Formula HR & Biometric Payroll", "✓ Unit-wise + ADMS push + Excel", "Basic or third-party HR required"),
        ("Canteen P&L + 12 Ops Plus Modules", "✓ MGPS, SBAR, Mortuary, RFQ, Fleet", "Separate spreadsheets / paper"),
        ("Marathi / Hindi / English Voice AI", "✓ BYOK Gemini / OpenAI built in", "Not available natively"),
        ("3 Native Mobile Apps + Kiosk", "✓ Patient, Doctor & Field Ops SOS", "Sold separately per year"),
        ("Data & Cloud Ownership", "✓ 100% Hospital-Owned Server", "Vendor lock-in / seat renewals"),
    ]
    tbl_shape = s12.shapes.add_table(len(rows), 3, Inches(0.55), Inches(1.78), Inches(12.23), Inches(4.95))
    tbl = tbl_shape.table
    tbl.columns[0].width = Inches(4.2)
    tbl.columns[1].width = Inches(4.33)
    tbl.columns[2].width = Inches(3.7)
    for r_idx, row_data in enumerate(rows):
        for c_idx, val in enumerate(row_data):
            cell = tbl.cell(r_idx, c_idx)
            cell.vertical_anchor = MSO_ANCHOR.MIDDLE
            cell.margin_left = Inches(0.14)
            cell.margin_right = Inches(0.1)
            cell.margin_top = Inches(0.06)
            cell.margin_bottom = Inches(0.06)
            p = cell.text_frame.paragraphs[0]
            run = p.add_run()
            run.text = val
            run.font.name = "Calibri"
            if r_idx == 0:
                cell.fill.solid()
                cell.fill.fore_color.rgb = rgb(HEX_TEAL if c_idx == 1 else HEX_SLATE)
                run.font.size = Pt(11.5)
                run.font.bold = True
                run.font.color.rgb = rgb("#FFFFFF")
            else:
                cell.fill.solid()
                cell.fill.fore_color.rgb = rgb("#FFFFFF" if r_idx % 2 == 1 else "#F8FAFC")
                run.font.size = Pt(10.8)
                run.font.bold = c_idx in (0, 1)
                run.font.color.rgb = rgb(HEX_TEAL if c_idx == 1 else (HEX_SLATE if c_idx == 0 else "#475569"))

    # ---- SLIDE 13: ARCHITECTURE & HOSTING ----
    s13 = prs.slides.add_slide(blank)
    slide_chrome(s13, "12 · CLOUD & HOSTING", "Lightweight Mumbai Cloud Stack & Actual Running Costs", "Zero vendor markup — every cloud, messaging, and payment bill goes directly to the hospital.", 13)
    tiers = [
        ("Cloud VM (AWS / GCP Mumbai)", "~₹1,800 – ₹3,500 / mo", "2 vCPU / 4 GB Docker VM (Go API, PostgreSQL 17, Redis, Orthanc DICOM & daily backups)."),
        ("Domain & HTTPS SSL", "~₹800 – ₹1,500 / yr", "Custom hospital domain with auto-renewing Let's Encrypt HTTPS certificate."),
        ("FCM Push Alerts", "₹0 / FREE", "Unlimited push alerts for OPD queue, lab approvals, bed cleaning & SOS."),
        ("Razorpay Route", "~2% per txn (₹0/mo)", "Direct split bank settlements. Zero setup fee, zero monthly rental."),
        ("WhatsApp Cloud API (Opt.)", "~₹0.115 utility msg", "First 1,000 service replies/month FREE. Only pay when enabled."),
        ("Gemini / OpenAI AI (Opt.)", "₹0 – ₹1,200 / mo", "Hospital's own API key & monthly quota limit inside Settings."),
    ]
    for idx, (name, price, note) in enumerate(tiers):
        col = idx % 3
        row = idx // 3
        xx = 0.55 + col * 4.15
        yy = 1.82 + row * 2.15
        add_rect(s13, xx, yy, 3.92, 1.9, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s13, xx, yy, 3.92, 0.06, HEX_TEAL if idx % 2 == 0 else HEX_ACCENT)
        add_text(s13, xx + 0.2, yy + 0.22, 3.52, 0.34, name, size=12.5, color=HEX_SLATE, bold=True)
        add_text(s13, xx + 0.2, yy + 0.62, 3.52, 0.42, price, size=18, color=HEX_TEAL, bold=True)
        add_text(s13, xx + 0.2, yy + 1.12, 3.52, 0.65, note, size=10.2, color=HEX_MUTED, line_spacing=1.25)

    add_rect(s13, 0.55, 6.18, 12.23, 0.62, HEX_TEAL_SOFT, HEX_TEAL, radius=True)
    add_text(s13, 0.85, 6.26, 11.6, 0.45, "Technology Core:  Go High-Speed API  ·  PostgreSQL 17  ·  Redis 7  ·  React Offline-First PWA  ·  Orthanc DICOM  ·  Flutter 3-in-1 Mobile App  ·  Docker Compose", size=11, color=HEX_SLATE, bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)

    # ---- SLIDE 14: COMMERCIALS & ROLLOUT ----
    s14 = prs.slides.add_slide(blank)
    slide_chrome(s14, "13 · COMMERCIALS & ROLLOUT", "Flexible Launch Options & 4-Week Go-Live Plan", "All commercial figures are exclusive of GST and applicable third-party charges.", 14)

    add_rect(s14, 0.55, 1.82, 5.95, 2.35, HEX_SLATE, radius=True)
    add_text(s14, 0.85, 2.02, 5.3, 0.26, "DEDICATED HOSPITAL DEPLOYMENT (RECOMMENDED)", size=9.2, color="#5EEAD4", bold=True)
    add_text(s14, 0.85, 2.35, 3.2, 0.65, inr(COMMERCIALS["final_price"]), size=32, color="#FFFFFF", bold=True)
    add_text(s14, 3.9, 2.52, 2.3, 0.4, f"30% OFF {inr(COMMERCIALS['standard_price'])}\nExcl. GST & charges", size=10, color="#CBD5E1")
    add_text(s14, 0.85, 3.12, 5.3, 0.85, f"•  One-time payment: 40% Kick-Off · 30% UAT · 30% Go-Live\n•  Includes 3 Months FREE Go-Live Defect Warranty\n•  Year 2+ Optional AMC: {inr(COMMERCIALS['amc_annual'])}/yr ({inr(COMMERCIALS['amc_annual']//12)}/mo eq.)", size=10.5, color="#E2E8F0", line_spacing=1.35)

    add_rect(s14, 6.83, 1.82, 5.95, 2.35, "#FFFFFF", HEX_TEAL, radius=True, line_pt=1.5)
    add_text(s14, 7.13, 2.02, 5.3, 0.26, "OPTIONAL MONTHLY SAAS SUBSCRIPTION", size=9.2, color=HEX_TEAL, bold=True)
    add_text(s14, 7.13, 2.35, 5.3, 0.65, f"{inr(COMMERCIALS['saas_starter_mo'])} – {inr(COMMERCIALS['saas_pro_mo'])} / mo", size=24, color=HEX_SLATE, bold=True)
    add_text(s14, 7.13, 3.12, 5.3, 0.85, "•  Starter Clinic / Nursing Home: ₹7,500 / mo (excl. GST)\n•  Multi-Specialty Pro (18 Packs + Payroll + Apps): ₹14,500 / mo\n•  Zero big upfront capex; managed upgrades & backups included", size=10.5, color="#334155", line_spacing=1.35)

    # 4-week roadmap
    weeks = [
        ("Week 1", "Cloud Setup & Import", "Provision Mumbai VM, domain/SSL, wards, beds, tariffs & Palash/CSV migration"),
        ("Week 2", "Department Config", "Configure roles, specialty packs, pharmacy/canteen & biometric payroll rules"),
        ("Week 3", "UAT & Staff Training", "Hands-on walkthroughs for Doctors, Sisters, Front Desk, Lab, HR & Guards"),
        ("Week 4", "Production Go-Live", "Cutover, mobile apps rollout, WhatsApp activation & 3-month free support"),
    ]
    for i, (wk, wt, wd) in enumerate(weeks):
        xx = 0.55 + i * 3.12
        add_rect(s14, xx, 4.55, 2.9, 2.1, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s14, xx, 4.55, 2.9, 0.42, HEX_TEAL if i % 2 == 0 else HEX_ACCENT)
        add_text(s14, xx + 0.15, 4.6, 2.6, 0.32, wk.upper(), size=10.5, color="#FFFFFF", bold=True, valign=MSO_ANCHOR.MIDDLE)
        add_text(s14, xx + 0.15, 5.1, 2.6, 0.36, wt, size=12.5, color=HEX_SLATE, bold=True)
        add_text(s14, xx + 0.15, 5.5, 2.6, 1.0, wd, size=10.2, color=HEX_MUTED, line_spacing=1.28)

    # ---- SLIDE 15: SIGN-OFF & LIVE DEMO ----
    s15 = prs.slides.add_slide(blank)
    add_rect(s15, 0, 0, 13.333, 7.5, HEX_SLATE)
    add_rect(s15, 0, 0, 13.333, 0.12, HEX_TEAL_BRIGHT)
    add_rect(s15, 0.7, 0.55, 2.7, 0.32, "#134E4A", radius=True)
    add_text(s15, 0.85, 0.57, 2.4, 0.28, "14 · NEXT STEPS & DEMO", size=9.2, color="#5EEAD4", bold=True, valign=MSO_ANCHOR.MIDDLE)
    add_text(s15, 0.7, 1.05, 11.8, 0.65, "Ready for Your Live Hospital Walkthrough", size=31, color="#FFFFFF", bold=True)
    add_text(s15, 0.7, 1.68, 11.5, 0.36, "Confirm a few simple kick-off preferences and go live in as little as 4 weeks.", size=13.5, color="#CBD5E1")

    add_rect(s15, 0.7, 2.35, 6.0, 3.65, HEX_SLATE_SOFT, "#334155", radius=True)
    add_text(s15, 1.0, 2.6, 5.4, 0.3, "KEY KICK-OFF DECISIONS TO CONFIRM", size=10, color=HEX_TEAL_BRIGHT, bold=True)
    add_text(s15, 1.0, 3.02, 5.4, 2.7,
             "•  Deployment Mode: Dedicated One-Time vs. Monthly SaaS\n"
             "•  Active Specialty Packs to enable for Day 1\n"
             "•  Payroll Mode: Separate per unit or Combined hospital run\n"
             "•  Attached Pharmacy / Lab: In-house or separate GST/Route account\n"
             "•  Legacy Data: Palash / Excel CSV exports for patient & tariff import\n"
             "•  Optional Add-Ons: WhatsApp Business, Biometric device, Gemini/OpenAI key",
             size=11.4, color="#E2E8F0", line_spacing=1.45)

    add_rect(s15, 7.05, 2.35, 5.58, 3.65, "#FFFFFF", radius=True)
    add_text(s15, 7.38, 2.6, 4.9, 0.35, "LET'S SCHEDULE A LIVE DEMO", size=10.5, color=HEX_TEAL, bold=True)
    add_text(s15, 7.38, 3.02, 4.9, 0.45, f"{PROVIDER['name']}", size=22, color=HEX_SLATE, bold=True)
    add_text(s15, 7.38, 3.55, 4.9, 0.3, PROVIDER["contact"], size=13, color=HEX_SLATE, bold=True)
    add_text(s15, 7.38, 3.92, 4.9, 1.35,
             f"Phone: {PROVIDER['phone']}\n"
             f"Email: {PROVIDER['email']}\n"
             f"Web: {PROVIDER['web']}\n\n"
             f"{PROVIDER['address']}",
             size=11, color="#475569", line_spacing=1.35)
    add_rect(s15, 7.38, 5.32, 4.9, 0.42, HEX_TEAL_SOFT, radius=True)
    add_text(s15, 7.48, 5.34, 4.7, 0.38, "30 Demo Roles Pre-Seeded (Hospital Code: endoworld)", size=10, color=HEX_TEAL, bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)

    add_text(s15, 0.7, 6.55, 11.9, 0.45, f"Thank you for partnering with {PROVIDER['name']}  ·  Vaidya Nidhi — Built for Modern Indian Hospitals", size=11.5, color="#94A3B8", align=PP_ALIGN.CENTER)

    prs.save(str(pptx_path))
    print(f"Generated PPTX: {pptx_path} ({pptx_path.stat().st_size:,} bytes, {len(prs.slides)} slides)")


if __name__ == "__main__":
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    build_quotation_pdf(OUT_DIR / "Vaidya_Nidhi_Client_Quotation.pdf")
    build_proposal_pptx(OUT_DIR / "Vaidya_Nidhi_Client_Proposal.pptx")
