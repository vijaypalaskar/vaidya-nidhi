#!/usr/bin/env python3
"""
Generate StratEdge Algo branded client deliverables for Vaidya Nidhi:
  1. Vaidya_Nidhi_Client_Quotation.pdf   (A4, 4-page executive quotation + Appendix A)
  2. Vaidya_Nidhi_Client_Quotation.docx  (Editable Word quotation matching PDF)
  3. Vaidya_Nidhi_Client_Proposal.pptx   (16:9 widescreen, 16-slide deck w/ real UI screenshots)

Usage:
    pip install reportlab python-pptx python-docx
    python client-docs/generate_client_docs.py
"""

from pathlib import Path
from docx import Document
from docx.enum.table import WD_TABLE_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import OxmlElement, parse_xml
from docx.oxml.ns import nsdecls, qn
from docx.shared import Inches as DInches, Mm as DMm, Pt as DPt, RGBColor as DRGBColor

from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.enum.shapes import MSO_SHAPE
from pptx.enum.text import MSO_ANCHOR, PP_ALIGN
from pptx.util import Inches, Pt

from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER, TA_RIGHT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import (
    Image as RLImage,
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
ASSETS = OUT_DIR / "assets"
LOGO_LIGHT = ASSETS / "stratedge_logo_light.png"
LOGO_DARK = ASSETS / "stratedge_logo.png"
SHOT_DASHBOARD = ASSETS / "ui_dashboard_charts.png"
SHOT_OPSPLUS = ASSETS / "ui_opsplus_desktop.png"
SHOT_SAAS = ASSETS / "ui_v15_desktop.png"
SHOT_SETTINGS = ASSETS / "ui_settings_v19.png"
SHOT_ONBOARDING = ASSETS / "ui_onboarding_v20.png"

PROVIDER = {
    "name": "StratEdge Algo",
    "tagline": "A Next-Gen IT Services Company  |  Software Development",
    "contact": "Mr. Vijay Palaskar",
    "address": "Shop No. C-17, 2nd Floor, Bizz Tower, Chikalthana MIDC, Chhatrapati Sambhajinagar",
    "short_address": "C-17, Bizz Tower, Chikalthana MIDC, Chhatrapati Sambhajinagar",
    "phone": "9767952409 / 8208485411",
    "email": "stratedgealgo@gmail.com",
    "web": "www.stratedgealgo.com",
    "gstin": "[To be added at PO / invoice]",
}

CLIENT = {
    "name": "Endoworld Hospital & Khandagle Hospital & Maternity",
    "city": "Chhatrapati Sambhajinagar, Maharashtra",
    "beds": "[Confirm bed count / branch scope]",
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
    "pharmacy_lite_mo": 2999,
    "pharmacy_pro_mo": 4999,
    "lease_hospital_mo": 18000,
    "lease_hospital_dep": 50000,
    "lease_pharmacy_mo": 3500,
    "lease_pharmacy_dep": 10000,
    "hosting_summary": "Monthly Cost: ~₹2,000–₹3,500/mo, Mumbai data residency, daily backups",
}

HEX_SLATE = "#0F172A"
HEX_SLATE_SOFT = "#1E293B"
HEX_TEAL = "#0F766E"
HEX_TEAL_BRIGHT = "#14B8A6"
HEX_TEAL_SOFT = "#E6F6F4"
HEX_CRIMSON = "#B91C1C"
HEX_ACCENT = "#0284C7"
HEX_BG = "#F4F6F9"
HEX_BORDER = "#CBD5E1"
HEX_BORDER_LIGHT = "#E2E8F0"
HEX_MUTED = "#64748B"
HEX_INK = "#0F172A"
HEX_GREEN = "#15803D"
HEX_GREEN_BG = "#DCFCE7"


def rgb(hex_str: str) -> RGBColor:
    h = hex_str.lstrip("#")
    return RGBColor(int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16))


def inr(val: int) -> str:
    s = str(int(val))
    if len(s) <= 3:
        return f"₹{s}"
    last3, rest, groups = s[-3:], s[:-3], []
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
            pdfmetrics.registerFont(TTFont("VNSans-Italic", italic if Path(italic).exists() else reg))
            pdfmetrics.registerFontFamily("VNSans", normal="VNSans", bold="VNSans-Bold", italic="VNSans-Italic", boldItalic="VNSans-Bold")
            return "VNSans", "VNSans-Bold"
    return "Helvetica", "Helvetica-Bold"


# ===========================================================================
# 1. A4 4-PAGE CLIENT QUOTATION PDF (ReportLab + Real StratEdge Algo Logo)
# ===========================================================================
def build_quotation_pdf(pdf_path: Path):
    fn_reg, fn_bold = _register_unicode_fonts()
    c_slate = colors.HexColor(HEX_SLATE)
    c_teal = colors.HexColor(HEX_TEAL)
    c_teal_soft = colors.HexColor(HEX_TEAL_SOFT)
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
        base = ParagraphStyle(name, parent=styles["Normal"], fontName=fn_reg, fontSize=7.4, leading=9.6, textColor=c_ink)
        for k, v in kw.items():
            setattr(base, k, v)
        return base

    s_body = st("body", fontSize=7.1, leading=9.3)
    s_small = st("small", fontSize=6.2, leading=8.2, textColor=c_muted)
    s_cell = st("cell", fontSize=6.4, leading=8.3)
    s_cell_b = st("cellb", fontName=fn_bold, fontSize=6.4, leading=8.3)
    s_th = st("th", fontName=fn_bold, fontSize=6.1, leading=7.8, textColor=c_white)
    s_note = st("note", fontSize=6.7, leading=9.2, textColor=colors.HexColor("#064E3B"))

    def section_bar(num: str, title: str):
        t = Table(
            [[
                Paragraph(f"<b>{num}</b>", st("sn", fontName=fn_bold, fontSize=7.6, textColor=c_white, alignment=TA_CENTER)),
                Paragraph(f"<b>{title}</b>", st("st", fontName=fn_bold, fontSize=8.3, textColor=c_slate)),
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
            ("TOPPADDING", (0, 0), (-1, -1), 3.3),
            ("BOTTOMPADDING", (0, 0), (-1, -1), 3.3),
            ("LINEBELOW", (1, 0), (1, 0), 1.0, c_teal),
        ]))
        return t

    def draw_header_footer(canvas, doc_obj):
        canvas.saveState()
        w, h = A4
        page_num = doc_obj.page
        canvas.setFillColor(c_slate)
        canvas.rect(0, h - 3.5 * mm, w * 0.68, 3.5 * mm, fill=1, stroke=0)
        canvas.setFillColor(c_teal)
        canvas.rect(w * 0.68, h - 3.5 * mm, w * 0.32, 3.5 * mm, fill=1, stroke=0)

        if page_num > 1:
            if LOGO_LIGHT.exists():
                canvas.drawImage(str(LOGO_LIGHT), 13 * mm, h - 11.2 * mm, width=28 * mm, height=5.2 * mm, preserveAspectRatio=True, mask="auto")
            else:
                canvas.setFont(fn_bold, 9)
                canvas.setFillColor(c_slate)
                canvas.drawString(13 * mm, h - 10 * mm, PROVIDER["name"])
            canvas.setFont(fn_reg, 6.4)
            canvas.setFillColor(c_muted)
            canvas.drawRightString(w - 13 * mm, h - 9.8 * mm, f"QUOTATION  |  {META['ref']}  |  VAIDYA NIDHI HOSPITAL OS")
            canvas.setStrokeColor(c_border)
            canvas.setLineWidth(0.5)
            canvas.line(13 * mm, h - 12.2 * mm, w - 13 * mm, h - 12.2 * mm)

        canvas.setStrokeColor(c_border)
        canvas.setLineWidth(0.5)
        canvas.line(13 * mm, 11.5 * mm, w - 13 * mm, 11.5 * mm)
        canvas.setFont(fn_reg, 5.5)
        canvas.setFillColor(c_muted)
        canvas.drawString(13 * mm, 8 * mm, f"{PROVIDER['name']}  |  {PROVIDER['short_address']}  |  {PROVIDER['phone']}  |  {PROVIDER['web']}")
        canvas.setFont(fn_bold, 6.2)
        canvas.setFillColor(c_slate)
        canvas.drawRightString(w - 13 * mm, 8 * mm, f"Page {page_num} of 4")
        canvas.restoreState()

    story = []

    # ---- PAGE 1: REAL LOGO HEADER, PARTIES, KPI, SCOPE, COMMERCIALS ----
    left_header = []
    if LOGO_LIGHT.exists():
        left_header.append(RLImage(str(LOGO_LIGHT), width=56 * mm, height=10.4 * mm))
        left_header.append(Spacer(1, 1.2 * mm))
    else:
        left_header.append(Paragraph(f'<font color="{HEX_CRIMSON}"><b>Strat</b></font><font color="{HEX_SLATE}"><b>Edge Algo</b></font>', st("l1", fontName=fn_bold, fontSize=18)))
    left_header.append(Paragraph(f'<font size="6.7" color="{HEX_TEAL}"><b>{PROVIDER["tagline"]}</b></font>', st("lt", leading=8.5)))

    header_tbl = Table(
        [[
            left_header,
            Table(
                [[
                    Paragraph(
                        f'<font size="11" color="#FFFFFF"><b>CLIENT QUOTATION</b></font><br/>'
                        f'<font size="6.7" color="#CBD5E1">Ref: {META["ref"]}</font><br/>'
                        f'<font size="6.4" color="#99F6E4">Date: {META["date"]}  |  Valid: {META["valid_days"]}</font>',
                        st("qb", alignment=TA_RIGHT, leading=10.8),
                    )
                ]],
                colWidths=[64 * mm],
                style=TableStyle([
                    ("BACKGROUND", (0, 0), (-1, -1), c_slate),
                    ("TOPPADDING", (0, 0), (-1, -1), 6.5),
                    ("BOTTOMPADDING", (0, 0), (-1, -1), 6.5),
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
    story.append(Spacer(1, 2.8 * mm))

    parties = Table(
        [[
            Paragraph(
                f'<font size="6.0" color="{HEX_TEAL}"><b>FROM (SERVICE PROVIDER)</b></font><br/>'
                f'<font size="8.2" color="{HEX_SLATE}"><b>{PROVIDER["name"]}</b></font><br/>'
                f'<b>{PROVIDER["contact"]}</b><br/>'
                f'{PROVIDER["address"]}<br/>'
                f'Ph: {PROVIDER["phone"]}  |  GSTIN: {PROVIDER["gstin"]}<br/>'
                f'{PROVIDER["email"]}  |  {PROVIDER["web"]}',
                st("pf", fontSize=6.6, leading=9.0),
            ),
            Paragraph(
                f'<font size="6.0" color="{HEX_TEAL}"><b>PREPARED FOR (CLIENT)</b></font><br/>'
                f'<font size="8.2" color="{HEX_SLATE}"><b>{CLIENT["name"]}</b></font><br/>'
                f'{CLIENT["city"]}  |  Capacity: {CLIENT["beds"]}<br/><br/>'
                f'<b>Scope:</b> {CLIENT["scope_line"]}<br/>'
                f'<i>Subject: {CLIENT["subject"]}</i>',
                st("pt", fontSize=6.6, leading=9.0),
            ),
        ]],
        colWidths=[page_w / 2 - 1.5 * mm, page_w / 2 + 1.5 * mm],
    )
    parties.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_bg),
        ("BOX", (0, 0), (-1, -1), 0.6, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.6, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 5.5),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 5.5),
        ("LEFTPADDING", (0, 0), (-1, -1), 7),
        ("RIGHTPADDING", (0, 0), (-1, -1), 7),
    ]))
    story.append(parties)
    story.append(Spacer(1, 2.8 * mm))

    kpi_tbl = Table([[
        Paragraph(f'<font size="5.7" color="{HEX_MUTED}"><b>STANDARD DEV. PRICE</b></font><br/><font size="11.2" color="{HEX_SLATE}"><b>{inr(COMMERCIALS["standard_price"])}</b></font><br/><font size="5.7" color="{HEX_GREEN}"><b>Save {inr(COMMERCIALS["discount_amount"])} ({COMMERCIALS["discount_pct"]}% OFF)</b></font>', st("k1", leading=11.4)),
        Paragraph(f'<font size="5.7" color="{HEX_TEAL}"><b>LAUNCH PROPOSAL PRICE*</b></font><br/><font size="11.2" color="{HEX_TEAL}"><b>{inr(COMMERCIALS["final_price"])}</b></font><br/><font size="5.7" color="{HEX_MUTED}">Excl. GST &amp; charges (One-Time)</font>', st("k2", leading=11.4)),
        Paragraph(f'<font size="5.7" color="{HEX_MUTED}"><b>DEFECT SUPPORT</b></font><br/><font size="11.2" color="{HEX_SLATE}"><b>3 Months FREE</b></font><br/><font size="5.7" color="{HEX_MUTED}">Post Go-Live Bug-Fix Warranty</font>', st("k3", leading=11.4)),
        Paragraph(f'<font size="5.7" color="{HEX_MUTED}"><b>AMC (YR 2+) / SAAS OPT.</b></font><br/><font size="11.2" color="{HEX_SLATE}"><b>{inr(COMMERCIALS["amc_annual"])} / yr</b></font><br/><font size="5.7" color="{HEX_MUTED}">Or SaaS from {inr(COMMERCIALS["saas_starter_mo"])}/mo</font>', st("k4", leading=11.4)),
    ]], colWidths=[page_w / 4] * 4)
    kpi_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_white),
        ("BACKGROUND", (1, 0), (1, 0), c_teal_soft),
        ("BOX", (0, 0), (0, 0), 0.6, c_border),
        ("BOX", (1, 0), (1, 0), 1.0, c_teal),
        ("BOX", (2, 0), (2, 0), 0.6, c_border),
        ("BOX", (3, 0), (3, 0), 0.6, c_border),
        ("TOPPADDING", (0, 0), (-1, -1), 5.5),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 5.5),
        ("LEFTPADDING", (0, 0), (-1, -1), 6.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5),
    ]))
    story.append(kpi_tbl)
    story.append(Spacer(1, 3 * mm))

    story.append(section_bar("01", "Scope of Delivery — Vaidya Nidhi Multi-Tenant Hospital OS"))
    story.append(Spacer(1, 1.3 * mm))
    story.append(Paragraph("Complete, production-hardened healthcare platform: responsive Web Portal (desktop, tablet &amp; mobile browser), 30+ department-wise roles, 18 built-in specialty packs, automated HR/biometric payroll, and 3 native Flutter mobile apps synced live to the same database.", s_body))
    story.append(Spacer(1, 1.5 * mm))

    scope_rows = [
        [Paragraph("MODULE GROUP", s_th), Paragraph("INCLUDED CAPABILITIES", s_th)],
        [Paragraph("Clinical Core (OPD, EMR, IPD)", s_cell_b), Paragraph("1-screen OPD registration with instant UHID, ABHA Scan &amp; Share, Waiting-Room TV Queue casting, 3-column Doctor EMR with Marathi/Hindi/English AI voice notes, keyboard e-Rx PDFs, visual IPD floor/bed map, nursing vitals/fluid I/O &amp; MAR, Admit &amp; 5-Dept Discharge Checklists locking Gate-Pass, AI discharge summaries &amp; QR wristbands.", s_cell)],
        [Paragraph("OT, ICU, Lab &amp; Radiology", s_cell_b), Paragraph("Surgery calendar, WHO Pre-Op Surgical Safety Checklist, anesthesia notes, CSSD sterile tray tracking, ICU ventilator logs, Blood Bank, Emergency/MLC register, LIS barcode tracking with HL7/ASTM analyzer bridge, browser DICOM/OHIF viewer &amp; auto-verified PDF reports.", s_cell)],
        [Paragraph("18 Built-In Specialty Packs", s_cell_b), Paragraph("Toggleable per hospital: Cardiology &amp; Cath Lab, Pathology B2B &amp; QC, Dental 32-Tooth Odontogram, Psychiatry (PIN vault, PHQ-9/GAD-7/MMSE), Pediatrics/NICU, IVF/Gynec (ART Act 2021 PDF), Ortho/Physio ROM, Ophthalmology OD/OS &amp; IOL, Oncology/Dialysis, Ayurveda, Neurology/Stroke, Maternity WHO Partograph, Endocrinology, Dermatology, ENT Audiogram, Gastro, Pulmonology &amp; Urology.", s_cell)],
        [Paragraph("Pharmacy, Store &amp; Billing", s_cell_b), Paragraph("FIFO batch/expiry pharmacy POS, Rx orders CRUD &amp; patient prescription upload, Short-Book, Schedule H/H1/X narcotics register, Central Store &amp; Linen, double-entry billing ledger, cash shifts, TPA/MJPJAY claim tracker, split bills, doctor payouts, Razorpay Route split settlements &amp; 1-click Tally Prime / Zoho Books export.", s_cell)],
        [Paragraph("HR, Biometric &amp; Unit Payroll", s_cell_b), Paragraph("Separate or combined payroll for Hospital, Canteen, Pathology &amp; Pharmacy (auto-synced staff directory), formula-driven PF/ESIC/MH PT/Doctor TDS 194J, double-shift/OT/night rules, biometric ADMS push &amp; Excel import/export, shift roster, holidays, salary history, advances/loans, F&amp;F settlements &amp; downloadable salary slip PDFs.", s_cell)],
        [Paragraph("Canteen, Vendors &amp; Ops Plus", s_cell_b), Paragraph("IPD diet sheets (Diabetic/Renal/Soft/NPO), visitor POS, wastage log, outsourced contractor tracking (Security, Housekeeping, Laundry, BMW) w/ penalties, plus 12 Command Plus modules: MGPS O₂ gas logs, Statutory License Vault, On-Call Board, HICC/HAI, SBAR handover, Porter dispatch, RFQ 3-Quote, Mortuary/MCCD, CRM, NPS feedback, PMJAY Charity &amp; Ambulance Fleet.", s_cell)],
        [Paragraph("3 Live-Synced Mobile Apps", s_cell_b), Paragraph("Single Flutter codebase: (1) Patient Health Locker (OPD slot booking, share summary PDF, QR Hospital Mode, ABHA/vaccines/pills), (2) Doctor Companion (KPIs, Patient 360° timeline, MR/HI/EN voice SOAP, lab approvals, My Space), and (3) Field Ops App (live camera QR scanner, Security SOS w/ confirm, Housekeeping, Canteen, Phlebotomist, Porter dispatch &amp; My Space).", s_cell)],
        [Paragraph("Security, Compliance &amp; AI", s_cell_b), Paragraph("Strict per-hospital data isolation, 30+ customizable role templates, immutable audit logs, 10 MB private document vault, 16-rule drug-interaction safety alerts, ICD-10/11 &amp; SNOMED-CT lookup, FHIR R4 patient bundles, 1-click NABH Audit Dossier PDF, Light/Dark mode, EN/MR/HI switcher &amp; bring-your-own Gemini/OpenAI key controls.", s_cell)],
        [Paragraph("Deployment &amp; Training", s_cell_b), Paragraph("Cloud deployment in Mumbai region (India data residency, daily backups), legacy Palash / CSV data migration assistance, department-wise walkthrough &amp; staff onboarding documentation.", s_cell)],
    ]
    scope_tbl = Table(scope_rows, colWidths=[41 * mm, page_w - 41 * mm], repeatRows=1)
    scope_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 2.55),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 2.55),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.2),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.2),
    ]))
    story.append(scope_tbl)
    story.append(Spacer(1, 2.6 * mm))

    story.append(section_bar("02", "Commercial Summary (*Illustrative Draft — Confirm Per Hospital Scope)"))
    story.append(Spacer(1, 1.3 * mm))
    comm_rows = [
        [Paragraph("DESCRIPTION", s_th), Paragraph("COVERAGE", s_th), Paragraph("AMOUNT (INR)", st("thr", fontName=fn_bold, fontSize=6.1, textColor=c_white, alignment=TA_RIGHT))],
        [Paragraph("Standard Development &amp; Licensing — Vaidya Nidhi Hospital OS (Web + 3 Mobile Apps)", s_cell_b), Paragraph("Full Suite + 18 Specialties", s_cell), Paragraph(f"{inr(COMMERCIALS['standard_price'])}.00", st("r1", fontSize=6.8, alignment=TA_RIGHT))],
        [Paragraph(f"Less: Chhatrapati Sambhajinagar Launch Partner Discount ({COMMERCIALS['discount_pct']}% OFF)", s_cell), Paragraph("One-Time Launch Offer", s_cell), Paragraph(f"− {inr(COMMERCIALS['discount_amount'])}.00", st("r2", fontSize=6.8, textColor=c_green, alignment=TA_RIGHT))],
        [Paragraph("FINAL DEDICATED DEPLOYMENT PRICE (EXCL. GST &amp; CHARGES)", st("fb", fontName=fn_bold, fontSize=6.8, textColor=c_white)), Paragraph("Includes 3-Mo Free Warranty", st("fc", fontSize=6.4, textColor=colors.HexColor("#CCFBF1"))), Paragraph(f"{inr(COMMERCIALS['final_price'])}.00", st("fr", fontName=fn_bold, fontSize=7.6, textColor=c_white, alignment=TA_RIGHT))],
    ]
    comm_tbl = Table(comm_rows, colWidths=[page_w - 69 * mm, 39 * mm, 30 * mm])
    comm_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("BACKGROUND", (0, 1), (-1, 1), c_white),
        ("BACKGROUND", (0, 2), (-1, 2), c_bg),
        ("BACKGROUND", (0, 3), (-1, 3), c_teal),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
        ("TOPPADDING", (0, 0), (-1, -1), 3.4),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.4),
        ("LEFTPADDING", (0, 0), (-1, -1), 6),
        ("RIGHTPADDING", (0, 0), (-1, -1), 6),
    ]))
    story.append(comm_tbl)
    story.append(Spacer(1, 1.8 * mm))
    savings_box = Table(
        [[Paragraph(f"<b>✓ You Save {inr(COMMERCIALS['discount_amount'])} ({COMMERCIALS['discount_pct']}% OFF)</b>  |  Includes 3 Months FREE Go-Live Defect Support  |  Optional SaaS: Starter {inr(COMMERCIALS['saas_starter_mo'])}/mo · Pro {inr(COMMERCIALS['saas_pro_mo'])}/mo", st("sb", fontName=fn_bold, fontSize=6.3, textColor=c_green, alignment=TA_CENTER))]],
        colWidths=[page_w],
    )
    savings_box.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_green_bg),
        ("BOX", (0, 0), (-1, -1), 0.6, colors.HexColor("#86EFAC")),
        ("TOPPADDING", (0, 0), (-1, -1), 3.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.6),
    ]))
    story.append(savings_box)
    story.append(Spacer(1, 1.3 * mm))
    story.append(Paragraph(f"<b>Amount in Words:</b> {COMMERCIALS['final_words']} (exclusive of GST and applicable third-party charges).  *Replace placeholder figures before final PO issuance.", s_small))

    # ---- PAGE 2: PAYMENT SCHEDULE & SIMPLIFIED RUNNING COSTS ----
    story.append(PageBreak())
    story.append(Spacer(1, 2 * mm))
    story.append(section_bar("03", "Payment Schedule (40% / 30% / 30% Milestone Plan)"))
    story.append(Spacer(1, 2 * mm))
    m1 = int(COMMERCIALS["final_price"] * 0.40)
    m2 = int(COMMERCIALS["final_price"] * 0.30)
    m3 = COMMERCIALS["final_price"] - m1 - m2
    pay_rows = [
        [Paragraph("MILESTONE", s_th), Paragraph("SHARE", s_th), Paragraph("TRIGGER", s_th), Paragraph("AMOUNT (EXCL. GST)", st("tr", fontName=fn_bold, fontSize=6.1, textColor=c_white, alignment=TA_RIGHT))],
        [Paragraph("Milestone 1 — Kick-Off", s_cell_b), Paragraph("40%", s_cell_b), Paragraph("Upon quotation confirmation, cloud setup &amp; data import kick-off", s_cell), Paragraph(f"{inr(m1)}.00", st("p1", fontSize=7.0, alignment=TA_RIGHT))],
        [Paragraph("Milestone 2 — UAT Demo", s_cell_b), Paragraph("30%", s_cell_b), Paragraph("Upon staging / UAT acceptance &amp; department-wise walkthrough", s_cell), Paragraph(f"{inr(m2)}.00", st("p2", fontSize=7.0, alignment=TA_RIGHT))],
        [Paragraph("Milestone 3 — Go-Live", s_cell_b), Paragraph("30%", s_cell_b), Paragraph("Upon production Go-Live, mobile apps handover &amp; staff training", s_cell), Paragraph(f"{inr(m3)}.00", st("p3", fontSize=7.0, alignment=TA_RIGHT))],
        [Paragraph("TOTAL (EXCL. GST &amp; CHARGES)", s_cell_b), Paragraph("100%", s_cell_b), Paragraph("Complete Vaidya Nidhi Platform Delivery", s_cell_b), Paragraph(f"<b>{inr(COMMERCIALS['final_price'])}.00</b>", st("p4", fontSize=7.4, alignment=TA_RIGHT))],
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

    story.append(section_bar("04", "Estimated Monthly Running Costs (Dedicated Deployment — At Actuals)"))
    story.append(Spacer(1, 1.8 * mm))
    hero_host = Table(
        [[Paragraph(
            f'<font size="8.4" color="{HEX_TEAL}"><b>☁  CLOUD HOSTING SUMMARY</b></font><br/>'
            f'<font size="10" color="{HEX_SLATE}"><b>{COMMERCIALS["hosting_summary"]}</b></font><br/>'
            f'<font size="6.7" color="{HEX_MUTED}">Billed directly by AWS/Google to the hospital account — zero vendor markup. <b>Under SaaS subscription plans, hosting &amp; daily backups are bundled in the monthly fee.</b>  (Technical cloud sizing options moved to Appendix A on Page 4.)</font>',
            st("hh", leading=12.0),
        )]],
        colWidths=[page_w],
    )
    hero_host.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_teal_soft),
        ("BOX", (0, 0), (-1, -1), 1.0, c_teal),
        ("TOPPADDING", (0, 0), (-1, -1), 8),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 8),
        ("LEFTPADDING", (0, 0), (-1, -1), 10),
        ("RIGHTPADDING", (0, 0), (-1, -1), 10),
    ]))
    story.append(hero_host)
    story.append(Spacer(1, 3 * mm))

    cost_rows = [
        [Paragraph("OPTIONAL / THIRD-PARTY SERVICE", s_th), Paragraph("BILLING", s_th), Paragraph("EST. RATE", s_th), Paragraph("NOTES", s_th)],
        [Paragraph("Domain Name &amp; SSL (HTTPS)", s_cell_b), Paragraph("Annual", s_cell), Paragraph("~₹800 – ₹1,500 / yr", s_cell_b), Paragraph("Custom hospital domain with auto-renewing Let's Encrypt HTTPS.", s_cell)],
        [Paragraph("Firebase Push Alerts (FCM)", s_cell_b), Paragraph("Unlimited", s_cell), Paragraph("₹0 / FREE", s_cell_b), Paragraph("Instant OPD turns, lab approvals, housekeeping &amp; Code Violet SOS alerts.", s_cell)],
        [Paragraph("Razorpay Route Payments", s_cell_b), Paragraph("Per online txn", s_cell), Paragraph("~2% (₹0/mo)", s_cell_b), Paragraph("Direct bank split settlements across Hospital, Pharmacy &amp; Lab.", s_cell)],
        [Paragraph("WhatsApp Business API (Opt.)", s_cell_b), Paragraph("Per delivered msg", s_cell), Paragraph("₹0.115 utility / ₹0.86 mktg", s_cell_b), Paragraph("First 1,000 service replies/mo FREE. ₹0 if disabled.", s_cell)],
        [Paragraph("AI Voice &amp; SOAP (Gemini/OpenAI)", s_cell_b), Paragraph("Pay-as-you-go", s_cell), Paragraph("~₹0 – ₹1,200 / mo", s_cell_b), Paragraph("Hospital controls its own API key &amp; monthly quota in Settings.", s_cell)],
        [Paragraph("SMS Backup (Optional)", s_cell_b), Paragraph("Prepaid credits", s_cell), Paragraph("~₹0.15 – ₹0.25 / SMS", s_cell_b), Paragraph("Fallback OTP only. Requires Indian DLT registration.", s_cell)],
        [Paragraph("Play Store / App Store Accounts", s_cell_b), Paragraph("Direct to store", s_cell), Paragraph("$25 once / $99 yr", s_cell_b), Paragraph("Only if publishing apps under hospital's own developer account.", s_cell)],
    ]
    cost_tbl = Table(cost_rows, colWidths=[43 * mm, 24 * mm, 33 * mm, page_w - 100 * mm], repeatRows=1)
    cost_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 4.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(cost_tbl)
    story.append(Spacer(1, 4 * mm))

    story.append(section_bar("05", "Comparison — Vaidya Nidhi vs. Palash & Akhil Miracle HIS"))
    story.append(Spacer(1, 1.8 * mm))
    cmp_rows = [
        [Paragraph("COMPARISON CRITERIA", s_th), Paragraph("VAIDYA NIDHI (STRATEDGE ALGO)", s_th), Paragraph("PALASH / AKHIL MIRACLE HIS", s_th)],
        [Paragraph("Devices &amp; Experience", s_cell_b), Paragraph("Responsive Web (Desktop/Tablet/Phone) + Dark/Light + EN/MR/HI", s_cell), Paragraph("Desktop-heavy legacy screens; limited mobile UX", s_cell)],
        [Paragraph("Offline-First Resilience", s_cell_b), Paragraph("Built-in local sync keeps OPD running during internet drops", s_cell), Paragraph("Often LAN-dependent or stops offline", s_cell)],
        [Paragraph("30+ Role Workspaces", s_cell_b), Paragraph("Tailored app experience per department (7–8+ screens each)", s_cell), Paragraph("Cluttered generic ERP menus", s_cell)],
        [Paragraph("18 Specialty Packs", s_cell_b), Paragraph("Dental, IVF, Cardio, Neuro, Partograph, ENT, Gastro &amp; more built in", s_cell), Paragraph("Usually sold as separate paid add-ons", s_cell)],
        [Paragraph("HR &amp; Biometric Payroll", s_cell_b), Paragraph("Separate/combined unit payroll + ADMS biometric push + Excel", s_cell), Paragraph("Basic attendance or 3rd-party HR needed", s_cell)],
        [Paragraph("3 Live-Synced Mobile Apps", s_cell_b), Paragraph("Patient, Doctor (360° + My Space) &amp; Field Ops (QR + SOS + Porters)", s_cell), Paragraph("Billed separately per year", s_cell)],
        [Paragraph("Data &amp; AI Ownership", s_cell_b), Paragraph("100% hospital-owned server + BYOK Gemini/OpenAI voice AI", s_cell), Paragraph("Vendor lock-in; no custom AI workflow", s_cell)],
        [Paragraph("3-Yr Est. TCO (Dedicated)", s_cell_b), Paragraph(f"<b>~{inr(COMMERCIALS['final_price'] + 2*COMMERCIALS['amc_annual'] + 3*26400)}</b> (incl. est. hosting &amp; AMC)", s_cell), Paragraph("Often ₹5.5L – ₹10L+ incl. add-ons &amp; AMC", s_cell)],
    ]
    cmp_tbl = Table(cmp_rows, colWidths=[40 * mm, 74 * mm, page_w - 114 * mm], repeatRows=1)
    cmp_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("BACKGROUND", (1, 0), (1, 0), c_teal),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 3.9),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 3.9),
        ("LEFTPADDING", (0, 0), (-1, -1), 5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5),
    ]))
    story.append(cmp_tbl)

    # ---- PAGE 3: WARRANTY, PREREQUISITES, TERMS & SIGN-OFF ----
    story.append(PageBreak())
    story.append(Spacer(1, 2 * mm))
    story.append(section_bar("06", "Warranty Support & Annual Maintenance Contract (AMC)"))
    story.append(Spacer(1, 1.8 * mm))
    amc_rows = [
        [Paragraph("SUPPORT PLAN", s_th), Paragraph("PERIOD", s_th), Paragraph("FEE", s_th), Paragraph("COVERAGE & INCLUSIONS", s_th)],
        [Paragraph("Go-Live Defect Support", s_cell_b), Paragraph("Months 1 – 3", s_cell), Paragraph("<b>FREE</b>", s_cell), Paragraph("Bug fixes, stabilization, deployment tuning &amp; department support post Go-Live.", s_cell)],
        [Paragraph("Standard Annual AMC", s_cell_b), Paragraph("Year 2 onwards", s_cell), Paragraph(f"<b>{inr(COMMERCIALS['amc_annual'])} / yr</b><br/>EXCL. GST", s_cell), Paragraph(f"{inr(COMMERCIALS['amc_annual']//12)}/mo eq. Covers security/OS patches, backup checks, uptime monitoring, Razorpay/FCM/ABDM updates &amp; business-hours support.", s_cell)],
        [Paragraph("On-Demand Support", s_cell_b), Paragraph("As needed", s_cell), Paragraph("₹2,500 – ₹5,000 / task", s_cell), Paragraph("Optional if hospital opts out of annual AMC. New modules quoted separately.", s_cell)],
    ]
    amc_tbl = Table(amc_rows, colWidths=[39 * mm, 26 * mm, 30 * mm, page_w - 95 * mm])
    amc_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.8),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 4.8),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(amc_tbl)
    story.append(Spacer(1, 5 * mm))

    story.append(section_bar("07", "Client Prerequisites & Out-of-Scope Exclusions"))
    story.append(Spacer(1, 1.8 * mm))
    pre_tbl = Table([[
        Paragraph(
            f'<font color="{HEX_TEAL}"><b>PREREQUISITES FROM HOSPITAL MANAGEMENT</b></font><br/><br/>'
            "• Master Excel/CSV exports of doctors, wards, beds, tariffs, staff &amp; existing patients.<br/>"
            "• Hospital logo, GSTIN, registration no., ABDM HIP ID (if enrolled) &amp; letterhead details.<br/>"
            "• Bank details &amp; Razorpay KYC (for direct Route split settlements).<br/>"
            "• Hospital AWS / GCP billing account (100% data ownership) — dedicated plan only.<br/>"
            "• Optional: Biometric device IP/model, Meta WhatsApp verification, DLT SMS &amp; AI key.",
            st("pl", fontSize=6.8, leading=9.7),
        ),
        Paragraph(
            f'<font color="{HEX_CRIMSON}"><b>EXCLUSIONS (NOT PART OF DEV. PRICE)</b></font><br/><br/>'
            "• Third-party charges: cloud hosting, domain/SSL, Razorpay fees, WhatsApp, SMS, AI &amp; store fees.<br/>"
            "• Hardware: barcode printers/scanners, tablets, TV displays, biometric machines &amp; cabling.<br/>"
            "• Physical paper-register data entry (CSV/SQL migration tools &amp; guidance included).<br/>"
            "• Major new feature modules outside the documented scope.<br/>"
            "• Legal / CA / NABH auditor statutory certification fees.",
            st("pr", fontSize=6.8, leading=9.7),
        ),
    ]], colWidths=[page_w / 2 - 1 * mm, page_w / 2 + 1 * mm])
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

    story.append(section_bar("08", "Key Terms & Conditions"))
    story.append(Spacer(1, 1.8 * mm))
    for ln in [
        f"<b>1. Validity:</b> Valid for {META['valid_days']} from {META['date']} (up to {META['valid_until']}).",
        f"<b>2. Taxes &amp; Charges:</b> All quoted amounts ({inr(COMMERCIALS['final_price'])} One-Time + {inr(COMMERCIALS['amc_annual'])}/yr AMC, SaaS, Lease/Rent, and third-party estimates) are <b>EXCLUSIVE of GST and applicable charges</b>.",
        "<b>3. Data Ownership &amp; Privacy:</b> All patient, clinical, billing, HR, payroll, fire safety &amp; document records belong solely to the Hospital / Store.",
        "<b>4. Three Flexible Licensing Models:</b> <b>One-Time + Annual AMC</b> (CapEx purchase), <b>SaaS Subscription</b> (Hospital ₹7,500–₹14,500/mo · Pharmacy ₹2,999–₹4,999/mo), or <b>Lease / Rent</b> (Hospital ₹18,000/mo + ₹50,000 dep · Pharmacy ₹3,500/mo + ₹10,000 dep).",
        "<b>5. Acceptance &amp; Onboarding:</b> Signed PO + Milestone 1 (40%) activates the interactive <b>Go-Live Onboarding Guide</b>, Fire Safety Alarm (Code Red) setup &amp; staff training.",
    ]:
        story.append(Paragraph(ln, s_body))
        story.append(Spacer(1, 1.5 * mm))

    story.append(Spacer(1, 5 * mm))
    story.append(section_bar("09", "Acceptance & Authorization"))
    story.append(Spacer(1, 2.5 * mm))
    sig_tbl = Table([[
        Paragraph(
            f'<font size="6.0" color="{HEX_TEAL}"><b>FOR STRATEDGE ALGO</b></font><br/>'
            f'<font size="9" color="{HEX_SLATE}"><b>{PROVIDER["contact"]}</b></font><br/>'
            f'<font size="6.6" color="{HEX_MUTED}">Authorized Signatory  |  {PROVIDER["name"]}</font><br/><br/><br/>'
            f'<font size="6.6">Signature &amp; Stamp &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; Date: {META["date"]}</font><br/>'
            f'<font size="6.3" color="{HEX_MUTED}">{PROVIDER["phone"]}  |  {PROVIDER["email"]}</font>',
            st("sf", fontSize=7, leading=10),
        ),
        Paragraph(
            f'<font size="6.0" color="{HEX_TEAL}"><b>ACCEPTED BY — HOSPITAL MANAGEMENT</b></font><br/>'
            f'<font size="9" color="{HEX_SLATE}"><b>Director / Medical Superintendent / Admin</b></font><br/>'
            f'<font size="6.6" color="{HEX_MUTED}">{CLIENT["city"]}</font><br/><br/><br/>'
            f'<font size="6.6">Authorized Signature &amp; Seal &nbsp;&nbsp;&nbsp;&nbsp; Date: ___ / ___ / 202__</font><br/>'
            f'<font size="6.3" color="{HEX_MUTED}">Name &amp; Hospital: __________________________________</font>',
            st("st2", fontSize=7, leading=10),
        ),
    ]], colWidths=[page_w / 2 - 1.5 * mm, page_w / 2 + 1.5 * mm])
    sig_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_white),
        ("BOX", (0, 0), (-1, -1), 0.7, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.7, c_border),
        ("TOPPADDING", (0, 0), (-1, -1), 8),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 8),
        ("LEFTPADDING", (0, 0), (-1, -1), 8),
        ("RIGHTPADDING", (0, 0), (-1, -1), 8),
    ]))
    story.append(sig_tbl)
    story.append(Spacer(1, 6 * mm))
    story.append(Paragraph(
        f'<font color="{HEX_TEAL}"><b>Thank you for choosing {PROVIDER["name"]}  |  Modern Software Built for Indian Healthcare!</b></font><br/>'
        f'<font color="{HEX_MUTED}">Office: {PROVIDER["address"]}  |  {PROVIDER["web"]}</font>',
        st("end", fontSize=7.2, leading=10.5, alignment=TA_CENTER),
    ))

    # ---- PAGE 4: APPENDIX A (OPTIONAL TECHNICAL HOSTING & LIVE DEMO GUIDE) ----
    story.append(PageBreak())
    story.append(Spacer(1, 2 * mm))
    story.append(section_bar("A", "Appendix A — Technical Cloud Sizing (For Hospital IT Advisors)"))
    story.append(Spacer(1, 1.8 * mm))
    story.append(Paragraph("<i>Optional reference only. Hospital leadership can simply budget <b>~₹2,000–₹3,500/mo</b> (Mumbai data residency, daily backups) for standard dedicated deployment. Under monthly SaaS plans, infrastructure is fully managed by StratEdge Algo.</i>", s_body))
    story.append(Spacer(1, 2.2 * mm))
    host_rows = [
        [Paragraph("CLOUD OPTION (MUMBAI)", s_th), Paragraph("SPECS", s_th), Paragraph("EST. MONTHLY TOTAL", s_th), Paragraph("FIT", s_th)],
        [Paragraph("AWS Lightsail 4 GB (Recommended)", s_cell_b), Paragraph("2 vCPU / 4 GB RAM, 80 GB SSD", s_cell), Paragraph("~₹2,100 – ₹2,500 / mo", s_cell_b), Paragraph("Predictable bill for 25–75 bed multi-specialty hospitals.", s_cell)],
        [Paragraph("GCP e2-medium (asia-south1)", s_cell_b), Paragraph("2 vCPU / 4 GB RAM + Disk", s_cell), Paragraph("~₹2,400 – ₹3,200 / mo", s_cell_b), Paragraph("Ideal if using Google Cloud credits / Workspace.", s_cell)],
        [Paragraph("AWS EC2 t3.medium + S3 Archive", s_cell_b), Paragraph("2 vCPU / 4 GB RAM + S3", s_cell), Paragraph("~₹3,200 – ₹4,500 / mo", s_cell_b), Paragraph("100+ beds or heavy CT/MRI DICOM archives.", s_cell)],
        [Paragraph("Managed HA Cluster", s_cell_b), Paragraph("Managed DB + Auto-Scaled API", s_cell), Paragraph("~₹8,000 – ₹15,000+ / mo", s_cell_b), Paragraph("Multi-branch hospital chains requiring enterprise HA.", s_cell)],
    ]
    host_tbl = Table(host_rows, colWidths=[45 * mm, 38 * mm, 33 * mm, page_w - 116 * mm])
    host_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 4.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(host_tbl)
    story.append(Spacer(1, 1.5 * mm))
    story.append(Paragraph("<i>Stack: Docker Compose (Go API · PostgreSQL 17 · Redis 7 · React Offline-First PWA · Orthanc DICOM · automated daily backups). Estimates exclude GST &amp; vary with USD/INR exchange rate.</i>", s_small))

    story.append(Spacer(1, 6 * mm))
    story.append(section_bar("B", "Appendix B — Live Demo Access Guide (Pre-Seeded Roles)"))
    story.append(Spacer(1, 1.8 * mm))
    story.append(Paragraph("Pre-seeded across <b>8 demo tenants</b> &amp; <b>36+ logins</b> (password: <b>Vaidya@2026</b>) — use the <b>Plans &amp; Licensing</b> and department tabs on the login screen during client walkthroughs.", s_body))
    story.append(Spacer(1, 2 * mm))
    demo_rows = [
        [Paragraph("TENANT / LICENSING MODEL", s_th), Paragraph("DEMO ACCOUNTS", s_th), Paragraph("KEY SCREENS TO DEMONSTRATE", s_th)],
        [Paragraph("SaaS Plans (Hospital &amp; Pharmacy)", s_cell_b), Paragraph("endoworld/endo.admin · apexcare/apex.admin · khandagle/khandagle.admin · medstore/medstore.admin", s_cell), Paragraph("Enterprise/Pro/Starter caps, Specialty Pack Request (Free/Paid), Pharmacy Lite/Pro &amp; Upgrade Checkout", s_cell)],
        [Paragraph("One-Time + AMC (Hospital &amp; Med.)", s_cell_b), Paragraph("siddharth/siddharth.admin · caremed/caremed.admin", s_cell), Paragraph("Perpetual License Card, Annual AMC Validity, Adaptive Hospital/Store Settings &amp; Onboarding Guide", s_cell)],
        [Paragraph("Lease / Rent (Hospital &amp; Pharmacy)", s_cell_b), Paragraph("citylife/citylife.admin · leasemed/leasemed.admin", s_cell), Paragraph("Monthly Lease/Rent Card, Deposit &amp; Lock-in Terms, 3-Model Comparison Table", s_cell)],
        [Paragraph("Pure SaaS Platform Control", s_cell_b), Paragraph("platform/super.admin", s_cell), Paragraph("SaaS-only sidebar, 4 KPIs (SaaS MRR / One-Time / Lease), 1-Click Login As &amp; Broadcasts", s_cell)],
        [Paragraph("Clinical, Ops &amp; Safety (Endoworld)", s_cell_b), Paragraph("dr.deshmukh · nurse.ewh · lab.ewh · pharma.ewh · hr.ewh · guard.ewh", s_cell), Paragraph("3-Col EMR, Code Red Fire Safety Alarm &amp; Drills, Biometric Payroll, FIFO POS &amp; Excel Exports", s_cell)],
        [Paragraph("Mobile Apps (3 Flavors)", s_cell_b), Paragraph("patient.demo · dr.deshmukh · guard.ewh / phleb.ewh", s_cell), Paragraph("Health Locker, Patient 360°, Live QR Scanner, Code Red Fire Alarm Sheet &amp; My Space", s_cell)],
    ]
    demo_tbl = Table(demo_rows, colWidths=[37 * mm, 55 * mm, page_w - 92 * mm])
    demo_tbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.6),
        ("BOTTOMPADDING", (0, 0), (-1, -1), 4.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5),
        ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(demo_tbl)

    doc.build(story, onFirstPage=draw_header_footer, onLaterPages=draw_header_footer)
    print(f"Generated PDF: {pdf_path} ({pdf_path.stat().st_size:,} bytes)")


# ===========================================================================
# 2. EDITABLE WORD QUOTATION DOCX (python-docx + Real Logo)
# ===========================================================================
def _set_cell_bg(cell, hex_color: str):
    shading = parse_xml(f'<w:shd {nsdecls("w")} w:fill="{hex_color.lstrip("#")}"/>')
    cell._tc.get_or_add_tcPr().append(shading)


def _set_cell_margins(cell, top=80, bottom=80, left=110, right=110):
    tcPr = cell._tc.get_or_add_tcPr()
    tcMar = OxmlElement("w:tcMar")
    for m, val in [("top", top), ("bottom", bottom), ("left", left), ("right", right)]:
        node = OxmlElement(f"w:{m}")
        node.set(qn("w:w"), str(val))
        node.set(qn("w:type"), "dxa")
        tcMar.append(node)
    tcPr.append(tcMar)


def build_quotation_docx(docx_path: Path):
    doc = Document()
    for sec in doc.sections:
        sec.page_width = DMm(210)
        sec.page_height = DMm(297)
        sec.left_margin = DMm(14)
        sec.right_margin = DMm(14)
        sec.top_margin = DMm(14)
        sec.bottom_margin = DMm(14)

    normal = doc.styles["Normal"]
    normal.font.name = "Calibri"
    normal.font.size = DPt(9.5)

    # Header with real logo + quotation box
    hdr = doc.add_table(rows=1, cols=2)
    hdr.alignment = WD_TABLE_ALIGNMENT.CENTER
    hdr.autofit = False
    hdr.columns[0].width = DMm(112)
    hdr.columns[1].width = DMm(70)
    lp = hdr.cell(0, 0).paragraphs[0]
    if LOGO_LIGHT.exists():
        lp.add_run().add_picture(str(LOGO_LIGHT), width=DMm(58))
        lp.add_run(f"\n{PROVIDER['tagline']}").font.size = DPt(8)
    else:
        r = lp.add_run(PROVIDER["name"])
        r.bold = True
        r.font.size = DPt(18)

    rp = hdr.cell(0, 1).paragraphs[0]
    rp.alignment = WD_ALIGN_PARAGRAPH.RIGHT
    _set_cell_bg(hdr.cell(0, 1), HEX_SLATE)
    _set_cell_margins(hdr.cell(0, 1), 100, 100, 120, 120)
    rt = rp.add_run(f"CLIENT QUOTATION\nRef: {META['ref']}\nDate: {META['date']} | Valid: {META['valid_days']}")
    rt.bold = True
    rt.font.color.rgb = DRGBColor(0xFF, 0xFF, 0xFF)
    rt.font.size = DPt(9.5)

    doc.add_paragraph()

    # From / To
    pt = doc.add_table(rows=1, cols=2)
    pt.autofit = False
    pt.columns[0].width = DMm(91)
    pt.columns[1].width = DMm(91)
    for c in pt.rows[0].cells:
        _set_cell_bg(c, HEX_BG)
        _set_cell_margins(c, 90, 90, 120, 120)
    p0 = pt.cell(0, 0).paragraphs[0]
    p0.add_run("FROM (SERVICE PROVIDER)\n").bold = True
    p0.add_run(f"{PROVIDER['name']}\n{PROVIDER['contact']}\n{PROVIDER['address']}\nPh: {PROVIDER['phone']}\n{PROVIDER['email']} | {PROVIDER['web']}\nGSTIN: {PROVIDER['gstin']}").font.size = DPt(8.5)
    p1 = pt.cell(0, 1).paragraphs[0]
    p1.add_run("PREPARED FOR (CLIENT)\n").bold = True
    p1.add_run(f"{CLIENT['name']}\n{CLIENT['city']}\nCapacity: {CLIENT['beds']}\n\nSubject: {CLIENT['subject']}").font.size = DPt(8.5)

    h1 = doc.add_paragraph()
    h1.paragraph_format.space_before = DPt(12)
    rh = h1.add_run("01  Scope of Delivery — Vaidya Nidhi Hospital OS")
    rh.bold = True
    rh.font.size = DPt(11)
    rh.font.color.rgb = DRGBColor(0x0F, 0x76, 0x6E)

    scope_data = [
        ("Clinical Core (OPD, EMR, IPD)", "1-screen OPD, UHID, ABHA Scan & Share, TV queue, 3-col EMR w/ MR/HI/EN voice AI, bed map, nursing MAR, 5-dept discharge gate-pass & QR wristbands."),
        ("OT, ICU, Lab & Radiology", "Surgery calendar, WHO checklist, CSSD, ICU ventilator logs, Blood Bank, Emergency/MLC, HL7/ASTM bridge & OHIF DICOM viewer."),
        ("18 Built-In Specialty Packs", "Cardio, Pathology, Dental Odontogram, Psychiatry, Peds/NICU, IVF (ART PDF), Ortho/Physio, Eye, Onco/Dialysis, Ayurveda, Neuro, Maternity Partograph, Endo, Derm, ENT, Gastro, Pulmo, Urology."),
        ("Pharmacy, Billing & Tally", "FIFO POS, Rx CRUD & upload, Short-Book, narcotics, double-entry ledger, TPA/MJPJAY claims, Razorpay Route split settlements & Tally/Zoho export."),
        ("HR, Biometric & Unit Payroll", "Separate/combined payroll for Hospital, Canteen, Pathology & Pharmacy; PF/ESIC/PT/TDS 194J, ADMS biometric push, Excel import/export & PDF slips."),
        ("Canteen, Vendors & Ops Plus", "Diet sheets, visitor POS, wastage log, contractor penalties & 12 Command Plus modules (MGPS, Licenses, On-Call, HICC, SBAR, Porter, RFQ, Mortuary, CRM, NPS, Charity, Fleet)."),
        ("3 Live-Synced Mobile Apps", "Patient (Health Locker, OPD Booking, Share PDF, ABHA), Doctor (KPIs, Patient 360° timeline, Voice SOAP, Lab Approvals, My Space) & Field Ops (Live QR scanner, SOS, Porters, My Space)."),
    ]
    stbl = doc.add_table(rows=1 + len(scope_data), cols=2)
    stbl.autofit = False
    stbl.columns[0].width = DMm(52)
    stbl.columns[1].width = DMm(130)
    hdr_row = stbl.rows[0].cells
    for idx, text in enumerate(["MODULE GROUP", "INCLUDED CAPABILITIES"]):
        _set_cell_bg(hdr_row[idx], HEX_SLATE)
        _set_cell_margins(hdr_row[idx], 70, 70, 100, 100)
        r = hdr_row[idx].paragraphs[0].add_run(text)
        r.bold = True
        r.font.size = DPt(8)
        r.font.color.rgb = DRGBColor(0xFF, 0xFF, 0xFF)
    for r_idx, (k, v) in enumerate(scope_data, start=1):
        row_c = stbl.rows[r_idx].cells
        bg = "#FFFFFF" if r_idx % 2 == 1 else HEX_BG
        for ci, val in enumerate([k, v]):
            _set_cell_bg(row_c[ci], bg)
            _set_cell_margins(row_c[ci], 60, 60, 100, 100)
            rr = row_c[ci].paragraphs[0].add_run(val)
            rr.font.size = DPt(8.2)
            rr.bold = ci == 0

    h2 = doc.add_paragraph()
    h2.paragraph_format.space_before = DPt(12)
    r2 = h2.add_run("02  Commercial Summary & Hosting Note (*Editable Draft Figures)")
    r2.bold = True
    r2.font.size = DPt(11)
    r2.font.color.rgb = DRGBColor(0x0F, 0x76, 0x6E)

    ct = doc.add_table(rows=4, cols=3)
    ct.autofit = False
    for r_idx, (a, b, c) in enumerate([
        ("DESCRIPTION", "DETAILS", "AMOUNT (INR)"),
        ("Standard Development & Licensing", "Web Portal + 18 Specialties + 3 Mobile Apps", f"{inr(COMMERCIALS['standard_price'])}.00"),
        (f"Less: Launch Discount ({COMMERCIALS['discount_pct']}% OFF)", "One-Time Partner Offer", f"− {inr(COMMERCIALS['discount_amount'])}.00"),
        ("FINAL DEDICATED PRICE (EXCL. GST)", "Includes 3-Mo Free Warranty", f"{inr(COMMERCIALS['final_price'])}.00"),
    ]):
        row_c = ct.rows[r_idx].cells
        bg = HEX_SLATE if r_idx == 0 else (HEX_TEAL if r_idx == 3 else ("#FFFFFF" if r_idx == 1 else HEX_BG))
        for ci, val in enumerate([a, b, c]):
            _set_cell_bg(row_c[ci], bg)
            _set_cell_margins(row_c[ci], 75, 75, 100, 100)
            p = row_c[ci].paragraphs[0]
            if ci == 2:
                p.alignment = WD_ALIGN_PARAGRAPH.RIGHT
            run = p.add_run(val)
            run.font.size = DPt(8.5)
            run.bold = r_idx in (0, 3) or ci == 0
            if r_idx in (0, 3):
                run.font.color.rgb = DRGBColor(0xFF, 0xFF, 0xFF)

    p_host = doc.add_paragraph()
    p_host.paragraph_format.space_before = DPt(8)
    p_host.add_run("Cloud Hosting (Dedicated Plan): ").bold = True
    p_host.add_run(f"{COMMERCIALS['hosting_summary']} (billed directly at actuals, zero vendor markup). ").font.size = DPt(8.8)
    p_host.add_run(f"3 Flexible Licensing Models: One-Time + AMC ({inr(COMMERCIALS['amc_annual'])}/yr Year 2+)  |  SaaS Subscription (Hospital {inr(COMMERCIALS['saas_starter_mo'])}–{inr(COMMERCIALS['saas_pro_mo'])}/mo · Pharmacy {inr(COMMERCIALS['pharmacy_lite_mo'])}–{inr(COMMERCIALS['pharmacy_pro_mo'])}/mo)  |  Lease / Rent (Hospital {inr(COMMERCIALS['lease_hospital_mo'])}/mo + {inr(COMMERCIALS['lease_hospital_dep'])} dep · Pharmacy {inr(COMMERCIALS['lease_pharmacy_mo'])}/mo + {inr(COMMERCIALS['lease_pharmacy_dep'])} dep). ").font.size = DPt(8.6)
    p_host.add_run("Includes Code Red Fire Safety Alarm & Mock Drills, Interactive Onboarding Guide, Adaptive Hospital/Pharmacy Settings, and 8 Pre-Seeded Demo Tenants (36+ Logins).").font.size = DPt(8.6)

    p_sig = doc.add_paragraph()
    p_sig.paragraph_format.space_before = DPt(18)
    p_sig.add_run(f"For {PROVIDER['name']} — {PROVIDER['contact']} ({PROVIDER['phone']})          Accepted By — ______________________________  Date: ___/___/202__").font.size = DPt(8.5)

    doc.save(str(docx_path))
    print(f"Generated DOCX: {docx_path} ({docx_path.stat().st_size:,} bytes)")


# ===========================================================================
# 3. 16-SLIDE WIDESCREEN CLIENT PROPOSAL PPTX (Real Logo + Real Screenshots!)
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
    tf.margin_left = tf.margin_right = tf.margin_top = tf.margin_bottom = Inches(0.02)
    for idx, ln in enumerate(text.split("\n")):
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


def slide_chrome(slide, eyebrow: str, title: str, subtitle: str, page_num: int, total: int = 17):
    add_rect(slide, 0, 0, 13.333, 7.5, HEX_BG)
    add_rect(slide, 0, 0, 9.2, 0.08, HEX_SLATE)
    add_rect(slide, 9.2, 0, 4.133, 0.08, HEX_TEAL)

    add_rect(slide, 0.55, 0.30, 2.75, 0.28, HEX_TEAL_SOFT, radius=True)
    add_text(slide, 0.65, 0.32, 2.55, 0.24, eyebrow, size=9, color=HEX_TEAL, bold=True, valign=MSO_ANCHOR.MIDDLE)

    # Real StratEdge Algo light logo top-right of every content slide
    if LOGO_LIGHT.exists():
        slide.shapes.add_picture(str(LOGO_LIGHT), Inches(10.85), Inches(0.24), width=Inches(1.92))

    add_text(slide, 0.55, 0.64, 10.6, 0.50, title, size=25, color=HEX_SLATE, bold=True)
    add_text(slide, 0.55, 1.15, 12.1, 0.32, subtitle, size=12, color=HEX_MUTED)

    add_rect(slide, 0.55, 7.05, 12.23, 0.015, HEX_BORDER)
    add_text(slide, 0.55, 7.11, 10.5, 0.28, f"{PROVIDER['name']}  ·  Vaidya Nidhi Hospital OS  ·  Chhatrapati Sambhajinagar  ·  {META['date']}  ·  9767952409", size=9, color=HEX_MUTED)
    add_text(slide, 11.7, 7.11, 1.08, 0.28, f"{page_num} / {total}", size=9, color=HEX_SLATE, bold=True, align=PP_ALIGN.RIGHT)


def card_with_bullets(slide, x, y, w, h, heading, bullets, accent=HEX_TEAL, badge=""):
    add_rect(slide, x, y, w, h, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
    add_rect(slide, x, y, w, 0.06, accent)
    if badge:
        add_text(slide, x + 0.18, y + 0.14, w - 0.36, 0.2, badge.upper(), size=8, color=accent, bold=True)
        add_text(slide, x + 0.18, y + 0.32, w - 0.36, 0.34, heading, size=13.5, color=HEX_SLATE, bold=True)
        start_y = y + 0.72
    else:
        add_text(slide, x + 0.18, y + 0.16, w - 0.36, 0.34, heading, size=13.5, color=HEX_SLATE, bold=True)
        start_y = y + 0.56
    body = "\n".join(f"•  {b}" for b in bullets)
    add_text(slide, x + 0.18, start_y, w - 0.36, h - (start_y - y) - 0.14, body, size=10.4, color="#334155", line_spacing=1.30)


def build_proposal_pptx(pptx_path: Path):
    prs = Presentation()
    prs.slide_width = Inches(13.333)
    prs.slide_height = Inches(7.5)
    blank = prs.slide_layouts[6]

    # ---- SLIDE 1: HERO COVER (REAL DARK-MODE LOGO) ----
    s1 = prs.slides.add_slide(blank)
    add_rect(s1, 0, 0, 13.333, 7.5, HEX_SLATE)
    add_rect(s1, 0, 0, 13.333, 0.12, HEX_TEAL_BRIGHT)
    if LOGO_DARK.exists():
        s1.shapes.add_picture(str(LOGO_DARK), Inches(0.7), Inches(0.55), width=Inches(2.9))
    add_rect(s1, 9.6, 1.25, 3.3, 4.95, HEX_SLATE_SOFT, "#334155", radius=True)
    add_text(s1, 9.9, 1.6, 2.7, 0.3, "LIVE DEMO HIGHLIGHTS", size=9.5, color=HEX_TEAL_BRIGHT, bold=True)
    for idx, (num, lbl) in enumerate([
        ("30+", "Role-Specific Workspaces\nAcross 11 Departments"),
        ("18", "Built-In Specialty Packs\nCardio, IVF, Dental & More"),
        ("3 Apps", "Patient, Doctor & Field Ops\nLive-Synced Flutter Suite"),
        ("100%", "Responsive Web UI\nDesktop · Tablet · Mobile"),
    ]):
        yy = 2.1 + idx * 0.98
        add_text(s1, 9.9, yy, 0.95, 0.55, num, size=19, color=HEX_TEAL_BRIGHT, bold=True, valign=MSO_ANCHOR.MIDDLE)
        add_text(s1, 10.9, yy, 1.75, 0.55, lbl, size=9.8, color="#CBD5E1", valign=MSO_ANCHOR.MIDDLE)

    add_rect(s1, 0.7, 1.48, 3.1, 0.34, "#134E4A", radius=True)
    add_text(s1, 0.85, 1.50, 2.8, 0.3, "CLIENT REVIEW & PROJECT PROPOSAL", size=9.5, color="#5EEAD4", bold=True, valign=MSO_ANCHOR.MIDDLE)
    add_text(s1, 0.7, 2.0, 8.4, 1.4, "Vaidya Nidhi\nComplete Hospital Operating System", size=38, color="#FFFFFF", bold=True, line_spacing=1.08)
    add_text(s1, 0.7, 3.6, 8.2, 0.75, "One calm, offline-first platform connecting OPD, IPD, OT, ICU, Lab/RIS, Pharmacy, Canteen, Formula Payroll, 18 Specialties, 3 Mobile Apps & WhatsApp.", size=15, color="#CBD5E1", line_spacing=1.35)
    for i, tag in enumerate(["Smart OPD & EMR", "18 Specialties", "Biometric Payroll", "NABH & ABDM", "3 Mobile Apps"]):
        add_rect(s1, 0.7 + i * 1.68, 4.65, 1.56, 0.38, HEX_SLATE_SOFT, "#334155", radius=True)
        add_text(s1, 0.7 + i * 1.68, 4.67, 1.56, 0.34, tag, size=9.3, color="#E2E8F0", bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)
    add_text(s1, 0.7, 5.55, 8.5, 0.38, f"Prepared for:  {CLIENT['name']}", size=13, color="#FFFFFF", bold=True)
    add_text(s1, 0.7, 5.92, 8.5, 0.34, f"{CLIENT['city']}   ·   Live Demo Ready", size=11.5, color="#94A3B8")
    add_rect(s1, 0.7, 6.65, 11.9, 0.015, "#334155")
    add_text(s1, 0.7, 6.76, 11.9, 0.4, f"{META['date']}   ·   {PROVIDER['name']}   |   {PROVIDER['contact']}   |   {PROVIDER['phone']}   |   {PROVIDER['web']}", size=10.5, color="#94A3B8")

    # ---- SLIDE 2: OVERVIEW ----
    s2 = prs.slides.add_slide(blank)
    slide_chrome(s2, "01 · OVERVIEW", "One Platform for Every Hospital Department", "Replacing fragmented desktop software, paper registers, and disconnected WhatsApp groups.", 2)
    for i, (num, lbl, sub) in enumerate([
        ("30+", "Roles & Sub-Roles", "Dedicated workspace per team"),
        ("18", "Specialty Packs", "Toggleable clinical verticals"),
        ("3 Apps", "Mobile Suite", "Live-synced Flutter apps"),
        ("12", "Ops Plus Modules", "MGPS, HICC, Fleet, RFQ & more"),
        ("24×7", "Offline Resilience", "OPD runs during internet drops"),
    ]):
        xx = 0.55 + i * 2.48
        add_rect(s2, xx, 1.80, 2.32, 1.38, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s2, xx, 1.80, 2.32, 0.07, HEX_TEAL if i % 2 == 0 else HEX_ACCENT)
        add_text(s2, xx + 0.16, 1.96, 2.0, 0.52, num, size=27, color=HEX_TEAL, bold=True)
        add_text(s2, xx + 0.16, 2.50, 2.0, 0.3, lbl, size=12, color=HEX_SLATE, bold=True)
        add_text(s2, xx + 0.16, 2.80, 2.0, 0.28, sub, size=9.8, color=HEX_MUTED)
    card_with_bullets(s2, 0.55, 3.52, 3.92, 3.18, "Clinical Excellence", ["1-screen OPD registration & TV Queue casting", "Marathi, Hindi & English AI voice notes → SOAP", "Visual IPD bed map & 5-dept discharge check", "WHO OT safety checklist & ICU ventilator charts", "16-rule drug interaction alerts & ICD-10/11"], HEX_TEAL, "Pillar 1")
    card_with_bullets(s2, 4.71, 3.52, 3.92, 3.18, "Business & Operations", ["Double-entry billing, TPA/MJPJAY & Tally export", "FIFO Pharmacy POS, narcotics & Short-Book", "Full Canteen diet sheets, visitor POS & wastage", "Separate or combined payroll w/ biometric push", "Razorpay Route direct split bank settlements"], HEX_ACCENT, "Pillar 2")
    card_with_bullets(s2, 8.87, 3.52, 3.92, 3.18, "Patient Trust & Mobility", ["Patient Health Locker, OPD booking & PDF share", "Hospital-branded WhatsApp Business OPD bot", "2-line booking & report portal website widgets", "Public Lobby Check-In Kiosk & QR wristbands", "Responsive on phone, tablet & desktop browsers"], HEX_SLATE, "Pillar 3")

    # ---- SLIDE 3: REAL LIVE PRODUCT SHOWCASE (EMBEDDED SCREENSHOTS!) ----
    s3 = prs.slides.add_slide(blank)
    slide_chrome(s3, "02 · PRODUCT PREVIEW", "Actual Live Screens — Built & Ready for Demo", "Calm, modern interface verified across desktop, tablet, and mobile browsers.", 3)
    shots = [
        (SHOT_DASHBOARD, "Executive Analytics Dashboard", "Role-based KPIs, date range filters, live revenue mix & payroll trends"),
        (SHOT_OPSPLUS, "Command Center Plus", "MGPS O₂, Licenses, On-Call Board, HICC, SBAR, Porters, Fleet & NABH PDF"),
        (SHOT_SAAS, "Multi-Hospital SaaS Console", "1-click onboarding, plan quotas, MRR & Palash/Legacy migrator"),
    ]
    for i, (img_p, cap, sub) in enumerate(shots):
        xx = 0.55 + i * 4.16
        add_rect(s3, xx, 1.78, 3.96, 4.85, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        if img_p.exists():
            s3.shapes.add_picture(str(img_p), Inches(xx + 0.12), Inches(1.94), width=Inches(3.72))
        add_text(s3, xx + 0.16, 4.68, 3.64, 0.36, cap, size=13, color=HEX_SLATE, bold=True)
        add_text(s3, xx + 0.16, 5.04, 3.64, 0.9, sub, size=10.5, color=HEX_MUTED, line_spacing=1.3)
        add_rect(s3, xx + 0.16, 6.08, 1.45, 0.30, HEX_TEAL_SOFT, radius=True)
        add_text(s3, xx + 0.16, 6.10, 1.45, 0.26, "LIVE & VERIFIED", size=8.2, color=HEX_TEAL, bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)

    # ---- SLIDE 3B: NEW V20 ONBOARDING, SETTINGS & FIRE SAFETY ----
    s3b = prs.slides.add_slide(blank)
    slide_chrome(s3b, "02B · READY TO LAUNCH", "Onboarding Guide, Adaptive Settings & Fire Safety (Code Red)", "Guided go-live checklist, Hospital/Pharmacy/Lab settings, and NABH Code Red fire alarm across web & mobile.", 4)
    for i, (img_p, cap, sub) in enumerate([
        (SHOT_ONBOARDING, "Interactive Go-Live Onboarding Guide", "Auto-detects live completion across Hospital (9 steps) & Pharmacy (7 steps), with jump links & manual overrides."),
        (SHOT_SETTINGS, "Adaptive Hospital & Pharmacy Settings", "Automatically adapts for Hospital Mode, Medical/Pharmacy Store (DL 20B/21B, GST, expiry), and Lab Partner."),
    ]):
        xx = 0.55 + i * 6.22
        add_rect(s3b, xx, 1.78, 6.0, 4.92, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        if img_p.exists():
            s3b.shapes.add_picture(str(img_p), Inches(xx + 0.16), Inches(1.94), width=Inches(5.68))
        add_text(s3b, xx + 0.20, 5.56, 5.60, 0.34, cap, size=13, color=HEX_SLATE, bold=True)
        add_text(s3b, xx + 0.20, 5.90, 5.60, 0.65, sub, size=10.2, color=HEX_MUTED, line_spacing=1.28)

    # ---- SLIDE 4: ROLES & DEPARTMENTS ----
    s4 = prs.slides.add_slide(blank)
    slide_chrome(s4, "03 · PEOPLE & ACCESS", "11 Departments & 30+ Tailored Workspaces", "Every staff member signs into a focused application — not an overwhelming generic ERP.", 5)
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
        ("Access Control", "Customizable 30-role permission matrix + Quick Demo Login"),
    ]
    for idx, (dname, desc) in enumerate(depts):
        col, row = idx % 3, idx // 3
        xx, yy = 0.55 + col * 4.15, 1.78 + row * 1.28
        add_rect(s4, xx, yy, 3.92, 1.12, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s4, xx, yy, 0.08, 1.12, HEX_TEAL if row % 2 == 0 else HEX_ACCENT)
        add_text(s4, xx + 0.2, yy + 0.14, 3.55, 0.3, dname, size=13, color=HEX_SLATE, bold=True)
        add_text(s4, xx + 0.2, yy + 0.46, 3.55, 0.56, desc, size=10.2, color=HEX_MUTED, line_spacing=1.22)

    # ---- SLIDE 5: CLINICAL CORE ----
    s5 = prs.slides.add_slide(blank)
    slide_chrome(s5, "04 · CLINICAL CORE", "OPD Smart Queue, Doctor 3-Column EMR & Live IPD", "Built for high-volume Indian OPDs — reducing consultation & discharge turnaround time.", 6)
    card_with_bullets(s5, 0.55, 1.82, 3.92, 4.85, "Front Desk & OPD Queue", ["1-screen registration with instant UHID", "ABDM Scan & Share QR check-in", "Waiting-room Smart TV queue board", "Token call notifications on WhatsApp & app", "Works offline during broadband outages", "Self-service Lobby Kiosk check-in mode", "80mm thermal slip & QR wristband printing"], HEX_TEAL, "Reception")
    card_with_bullets(s5, 4.71, 1.82, 3.92, 4.85, "Doctor 3-Column EMR", ["Past visits, labs & allergies side-by-side", "Marathi, Hindi & English voice-to-SOAP AI", "Keyboard-first rapid e-prescription builder", "16-rule drug interaction safety alerts", "ICD-10/11 & SNOMED-CT diagnosis lookup", "1-click branded prescription PDF share", "Referring GP portal for partner clinics"], HEX_ACCENT, "Clinicians")
    card_with_bullets(s5, 8.87, 1.82, 3.92, 4.85, "IPD Wards & Discharge", ["Live floor/bed status map (Free/Occupied/Clean)", "Nursing vitals, fluid I/O & MAR charting", "AI-assisted 1-click Discharge Summaries", "5-Dept Discharge Clearance Checklist", "Locks Security Exit Gate-Pass until cleared", "Auto-alerts Housekeeping for bed turnaround", "Digital Consent Signature Pad & Patient 360°"], HEX_SLATE, "In-Patient Care")

    # ---- SLIDE 6: OT, ICU, LAB & PHARMACY ----
    s6 = prs.slides.add_slide(blank)
    slide_chrome(s6, "05 · DIAGNOSTICS & PHARMACY", "OT, ICU, Lab/RIS-PACS & Complete Medical Store", "Closing every clinical & inventory leak between operation theatres, labs, and pharmacy counters.", 7)
    card_with_bullets(s6, 0.55, 1.82, 5.95, 2.35, "OT, CSSD & ICU Critical Care", ["Surgery calendar, WHO Pre-Op Surgical Safety Checklist & anesthesia logs", "OT consumables billing, sterile CSSD tray tracking & implant serial registry", "ICU ventilator flowsheet, Emergency / MLC register & Blood Bank cross-match"], HEX_CRIMSON, "Critical Care")
    card_with_bullets(s6, 6.83, 1.82, 5.95, 2.35, "LIS Pathology & RIS-PACS Radiology", ["Barcode sample tracking, home-collection routing & delta auto-verify rules", "Standalone TCP/HL7 analyzer bridge for automated machine ingestion", "Built-in browser DICOM / OHIF viewer (Orthanc) + multi-parameter trend PDFs"], HEX_ACCENT, "Diagnostics")
    card_with_bullets(s6, 0.55, 4.42, 5.95, 2.28, "Pharmacy & Attached Medical Store", ["FIFO batch/expiry alerts, fast POS billing & generic/salt substitute search", "Full Rx order CRUD, order history & direct patient prescription upload", "Schedule H/H1/X narcotics register, Short-Book reorder wish-list & GRN POs"], HEX_TEAL, "Pharmacy")
    card_with_bullets(s6, 6.83, 4.42, 5.95, 2.28, "Billing, TPA, MJPJAY & Tally Sync", ["Double-entry immutable ledger, cash shift drawers, split bills & advance deposits", "Multi-stage cashless TPA / MJPJAY claim tracker & doctor payout engine", "1-click Tally Prime XML, Zoho Books CSV & Excel (.xlsx) workbook exports"], HEX_SLATE, "Finance")

    # ---- SLIDE 7: 18 SPECIALTY PACKS ----
    s7 = prs.slides.add_slide(blank)
    slide_chrome(s7, "06 · 18 SPECIALTY PACKS", "Toggleable Clinical Verticals — All Built In", "Enable only the departments your hospital runs; switch on new specialties anytime.", 8)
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
        col, row = idx % 3, idx // 3
        xx, yy = 0.55 + col * 4.15, 1.72 + row * 0.85
        add_rect(s7, xx, yy, 3.92, 0.72, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s7, xx, yy, 0.07, 0.72, HEX_TEAL if (idx % 3 == 0) else (HEX_ACCENT if idx % 3 == 1 else HEX_SLATE))
        add_text(s7, xx + 0.16, yy + 0.09, 3.6, 0.25, pname, size=11.2, color=HEX_SLATE, bold=True)
        add_text(s7, xx + 0.16, yy + 0.35, 3.6, 0.28, pdesc, size=9.2, color=HEX_MUTED)

    # ---- SLIDE 8: HR, BIOMETRIC & PAYROLL ----
    s8 = prs.slides.add_slide(blank)
    slide_chrome(s8, "07 · HR, BIOMETRIC & PAYROLL", "Formula-Driven Attendance & Multi-Unit Payroll", "Built specifically for Indian hospitals with separate or combined payroll across units.", 9)
    card_with_bullets(s8, 0.55, 1.82, 5.95, 2.35, "Separate OR Combined Unit Payroll", ["Hospital Admin picks Combined or Separate payroll for Hospital, Canteen, Pathology & Pharmacy", "Staff directories stay auto-synced across units — zero duplicate entry", "Every employee gets 'My Space' on both Web & Mobile (attendance, slips, leaves)"], HEX_TEAL, "Unit Control")
    card_with_bullets(s8, 6.83, 1.82, 5.95, 2.35, "Formula-Driven Statutory Compliance", ["Global & per-employee toggleable PF (12%), ESIC (0.75%), MH PT (₹200) & Doctor TDS 194J", "Staff without PF receive full salary cleanly — zero manual Excel overrides", "Generates PF ECR, ESIC CSV, MH PT Form III, Form 16 draft & Bank NEFT payout sheets"], HEX_ACCENT, "Payroll Engine")
    card_with_bullets(s8, 0.55, 4.42, 5.95, 2.28, "Biometric Sync & Shift Management", ["Direct ADMS biometric machine push webhook + Excel/CSV punch import & export", "Handles double-shifts (16h), late marks, night duty allowance & month-end lock", "Weekly duty roster planner, holiday calendar & salary revision history"], HEX_SLATE, "Attendance")
    card_with_bullets(s8, 6.83, 4.42, 5.95, 2.28, "Full Lifecycle & Previous History", ["Employee document vault with expiry reminders (licenses, police verification, IDs)", "Staff advances, loan EMI deductions & Full-and-Final (F&F) exit settlements", "Archive view of previous months' salary slips with PDF & WhatsApp sharing"], HEX_CRIMSON, "Self-Service")

    # ---- SLIDE 9: CANTEEN, VENDORS & OPS PLUS ----
    s9 = prs.slides.add_slide(blank)
    slide_chrome(s9, "08 · CANTEEN & COMMAND PLUS", "Kitchen P&L, Outsourced Vendors & 12 Ops Modules", "Complete non-clinical control — zero blind spots across hospital support services.", 10)
    card_with_bullets(s9, 0.55, 1.82, 4.0, 4.85, "Canteen & Dietary Suite", ["Live IPD diet sheet (Diabetic, Renal, Soft, NPO)", "Visitor counter POS & staff meal coupons", "Daily menu planner & room-attendant orders", "Grocery/vegetable purchase orders & stock", "Daily wastage & spoilage loss tracker", "Monthly / yearly collection & P&L analytics", "Bedside tray QR delivery confirmation"], HEX_TEAL, "Food Services")
    card_with_bullets(s9, 4.75, 1.82, 4.0, 4.85, "Outsourced Vendor Engine", ["Security, Housekeeping, Laundry & BMW", "Automated shift attendance vs contract SLA", "Shortfall penalty auto-calculation", "PF / ESIC / Police Verification vaults", "Monthly contractor invoice reconciliation", "Biomedical equipment AMC & expiry alerts", "Petty cash vouchers w/ dual approval"], HEX_ACCENT, "Contracts & HR")
    card_with_bullets(s9, 8.95, 1.82, 3.83, 4.85, "12 Command Center Plus", ["MGPS Oxygen & Gas manifold PSI logs", "Statutory License Vault (Fire NOC, AERB)", "Live On-Call Doctor Board", "HICC / HAI infection surveillance", "SBAR nursing shift handover log", "Porter & wheelchair dispatch tracker", "RFQ 3-Quote, Mortuary/MCCD, CRM, NPS, Charity & Ambulance Fleet"], HEX_SLATE, "Ops Plus")

    # ---- SLIDE 10: 3 LIVE-SYNCED MOBILE APPS ----
    s10 = prs.slides.add_slide(blank)
    slide_chrome(s10, "09 · LIVE-SYNCED MOBILE SUITE", "3 Native Flutter Apps (Android & iOS) + Lobby Kiosk", "Now upgraded with Code Red Fire Alarm, Licensing Demos, Patient 360°, Live QR, Porters & My Space.", 11)
    for i, (atitle, asub, acolor, abullets) in enumerate([
        ("Consumer Health Locker", "Public · Patients & Families", HEX_TEAL, [
            "Book OPD slots directly into live hospital queue",
            "Family Health Locker + Share Summary PDF",
            "Reception QR Hospital Mode (live waiting count)",
            "Synced Vaccines, Pill Reminders & ABHA Cards",
            "Password change, dark mode & Razorpay ready",
        ]),
        ("Doctor Companion App", "Public · Consultants & RMOs", HEX_ACCENT, [
            "4-Tab App: Home, Patients, Labs & My Space",
            "Searchable Patient list + Patient 360° Timeline",
            "MR / HI / EN voice-to-SOAP AI ward notes",
            "1-tap remote Lab & Radiology report approval",
            "Own attendance, salary slips & leave requests",
        ]),
        ("Hospital Field Ops App", "Internal · Role-Adaptive RBAC", HEX_SLATE, [
            "Real Live Camera QR / Barcode Scanner built in",
            "Security SOS (with confirm), Gate-Pass & NICU match",
            "Live Porter & Wheelchair Dispatch queue",
            "Housekeeping, Canteen & Phlebotomist workflows",
            "Offline auto-sync queue + My Space self-service",
        ]),
    ]):
        card_with_bullets(s10, 0.55 + i * 4.15, 1.82, 3.92, 3.65, atitle, abullets, acolor, asub)
    add_rect(s10, 0.55, 5.70, 12.23, 1.0, "#FFFFFF", HEX_TEAL, radius=True, line_pt=1.2)
    add_text(s10, 0.85, 5.84, 11.6, 0.28, "PLUS: PUBLIC LOBBY KIOSK & 2-LINE WEBSITE WIDGETS", size=10.2, color=HEX_TEAL, bold=True)
    add_text(s10, 0.85, 6.14, 11.6, 0.44, "Patients can self-check-in on a reception tablet, book OPD appointments directly on your hospital website via a 2-line JS snippet, and download OTP-verified PDF lab reports from the brand-matched Report Portal.", size=10.8, color="#334155")

    # ---- SLIDE 11: AI, WHATSAPP & PAYMENTS ----
    s11 = prs.slides.add_slide(blank)
    slide_chrome(s11, "10 · SMART AUTOMATION", "WhatsApp Bot, Regional AI & Split Settlements", "Meet patients where they already are — while giving hospitals full control over AI costs.", 12)
    card_with_bullets(s11, 0.55, 1.82, 3.92, 4.85, "Hospital WhatsApp Bot", ["Branded under the hospital's own number", "Conversational OPD booking & rescheduling", "Live token turn alerts before visit", "Instant PDF delivery: Rx, Lab Reports, GST Bills", "In-room attendant canteen ordering", "Automated vaccine & IVF follow-up alerts"], HEX_GREEN, "Messaging")
    card_with_bullets(s11, 4.71, 1.82, 3.92, 4.85, "AI Assistant (BYOK Control)", ["Supports Google Gemini or OpenAI keys", "Hospital sets monthly quota inside Settings", "1-click 'Test Connection' & live usage meter", "Voice-to-SOAP notes in MR, HI & EN", "Drafts IPD discharge summaries in seconds", "₹0 cost whenever AI features are switched off"], HEX_ACCENT, "Intelligence")
    card_with_bullets(s11, 8.87, 1.82, 3.92, 4.85, "Razorpay Route & Tally", ["UPI, Cards, Netbanking & QR checkout", "Automatic direct bank split settlements", "Separate GST account for attached pharmacy", "Signed webhook reconciliation prevents errors", "Tally Prime XML & Zoho Books CSV exports", "Zero monthly gateway fee (pay per txn only)"], HEX_SLATE, "Payments")

    # ---- SLIDE 12: SECURITY & COMPLIANCE ----
    s12 = prs.slides.add_slide(blank)
    slide_chrome(s12, "11 · SECURITY & COMPLIANCE", "Strict Hospital Isolation, ABDM & NABH Readiness", "Engineered from day one for patient privacy, audit clarity, and national healthcare standards.", 13)
    for idx, (stitle, sdesc, scolor) in enumerate([
        ("Strict Hospital Data Isolation", "Every hospital operates in a logically sealed data vault enforced at the database engine itself — preventing any cross-hospital leak.", HEX_SLATE),
        ("30+ Role Permission Matrix", "Admins control exactly who can view, create, edit, approve, or export across every module with server-side privilege checks.", HEX_TEAL),
        ("1-Click NABH Audit Dossier PDF", "Compiles quality incidents, statutory licenses, HICC logs, MGPS checks & compliance records into an inspection-ready PDF.", HEX_ACCENT),
        ("ABDM M1 / M2 / M3 & FHIR R4", "Supports ABHA numbers, Scan & Share check-in, consent-based record locker, and standard FHIR R4 Patient Bundle exports.", HEX_GREEN),
        ("Encrypted Key & File Vault", "API keys encrypted at rest; 10 MB private uploads validated by file content type (PDF/JPG/PNG) with immutable audit trails.", HEX_CRIMSON),
        ("Daily Automated Backups", "Scheduled PostgreSQL backups + encrypted off-site retention keep hospital records safe from accidental deletion or outages.", HEX_SLATE),
    ]):
        col, row = idx % 3, idx // 3
        xx, yy = 0.55 + col * 4.15, 1.82 + row * 2.45
        add_rect(s12, xx, yy, 3.92, 2.2, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s12, xx, yy, 3.92, 0.08, scolor)
        add_text(s12, xx + 0.22, yy + 0.28, 3.48, 0.45, stitle, size=14, color=HEX_SLATE, bold=True)
        add_text(s12, xx + 0.22, yy + 0.85, 3.48, 1.15, sdesc, size=11, color="#475569", line_spacing=1.35)

    # ---- SLIDE 13: COMPETITIVE COMPARISON ----
    s13 = prs.slides.add_slide(blank)
    slide_chrome(s13, "12 · COMPETITIVE EDGE", "Vaidya Nidhi vs. Palash HMIS & Akhil Miracle HIS", "Built with modern cloud speed, mobile apps, and AI — without legacy licensing lock-in.", 14)
    rows = [
        ("Capability", "Vaidya Nidhi (StratEdge Algo)", "Legacy HMIS (Palash / Akhil)"),
        ("Modern Responsive UI (Mobile Browser)", "✓ Full Desktop, Tablet & Phone", "Desktop-centric; limited mobile UX"),
        ("Offline-First Reception Sync", "✓ Keeps running during internet drops", "Often LAN-dependent or halts"),
        ("18 Specialty Packs Included", "✓ Toggleable, all built in", "Usually billed as paid add-ons"),
        ("Formula HR & Biometric Payroll", "✓ Unit-wise + ADMS push + Excel", "Basic or third-party HR required"),
        ("Canteen P&L + 12 Ops Plus Modules", "✓ MGPS, SBAR, Mortuary, RFQ, Fleet", "Separate spreadsheets / paper"),
        ("Marathi / Hindi / English Voice AI", "✓ BYOK Gemini / OpenAI built in", "Not available natively"),
        ("3 Live-Synced Mobile Apps + Kiosk", "✓ OPD Book, 360°, Live QR, SOS, My Space", "Sold separately per year"),
        ("Data & Cloud Ownership", "✓ 100% Hospital-Owned Server", "Vendor lock-in / seat renewals"),
    ]
    tbl = s13.shapes.add_table(len(rows), 3, Inches(0.55), Inches(1.78), Inches(12.23), Inches(4.95)).table
    tbl.columns[0].width, tbl.columns[1].width, tbl.columns[2].width = Inches(4.2), Inches(4.33), Inches(3.7)
    for r_idx, row_data in enumerate(rows):
        for c_idx, val in enumerate(row_data):
            cell = tbl.cell(r_idx, c_idx)
            cell.vertical_anchor = MSO_ANCHOR.MIDDLE
            cell.margin_left, cell.margin_right = Inches(0.14), Inches(0.1)
            cell.margin_top = cell.margin_bottom = Inches(0.06)
            run = cell.text_frame.paragraphs[0].add_run()
            run.text = val
            run.font.name = "Calibri"
            if r_idx == 0:
                cell.fill.solid()
                cell.fill.fore_color.rgb = rgb(HEX_TEAL if c_idx == 1 else HEX_SLATE)
                run.font.size, run.font.bold, run.font.color.rgb = Pt(11.5), True, rgb("#FFFFFF")
            else:
                cell.fill.solid()
                cell.fill.fore_color.rgb = rgb("#FFFFFF" if r_idx % 2 == 1 else "#F8FAFC")
                run.font.size = Pt(10.8)
                run.font.bold = c_idx in (0, 1)
                run.font.color.rgb = rgb(HEX_TEAL if c_idx == 1 else (HEX_SLATE if c_idx == 0 else "#475569"))

    # ---- SLIDE 14: SIMPLIFIED RUNNING COSTS ----
    s14 = prs.slides.add_slide(blank)
    slide_chrome(s14, "13 · RUNNING COSTS", "Predictable Hosting & Transparent Actuals", "Zero vendor markup — optional add-ons cost ₹0 when turned off.", 15)
    add_rect(s14, 0.55, 1.82, 12.23, 1.40, HEX_SLATE, radius=True)
    add_text(s14, 0.9, 2.02, 11.5, 0.3, "CLOUD HOSTING & BACKUPS (DEDICATED DEPLOYMENT)", size=10, color="#5EEAD4", bold=True)
    add_text(s14, 0.9, 2.38, 11.5, 0.45, COMMERCIALS["hosting_summary"], size=21, color="#FFFFFF", bold=True)
    add_text(s14, 0.9, 2.86, 11.5, 0.28, "Included at zero extra cost under monthly SaaS subscription plans. Technical cloud specs provided separately in Quotation Appendix A.", size=10.5, color="#CBD5E1")

    for i, (name, price, note) in enumerate([
        ("FCM Push Alerts", "₹0 / FREE", "Unlimited push notifications for OPD turns, lab approvals, housekeeping & SOS."),
        ("Razorpay Route", "~2% / txn (₹0/mo)", "Direct split bank settlements. Zero setup fee, zero monthly rental."),
        ("WhatsApp Bot (Opt.)", "₹0.115 / utility msg", "First 1,000 service replies/mo FREE. ₹0 if disabled."),
        ("AI Voice & SOAP (Opt.)", "₹0 – ₹1,200 / mo", "Hospital's own Gemini/OpenAI key & monthly quota limit."),
    ]):
        xx = 0.55 + i * 3.12
        add_rect(s14, xx, 3.60, 2.9, 2.25, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s14, xx, 3.60, 2.9, 0.07, HEX_TEAL if i % 2 == 0 else HEX_ACCENT)
        add_text(s14, xx + 0.2, 3.85, 2.5, 0.34, name, size=12.5, color=HEX_SLATE, bold=True)
        add_text(s14, xx + 0.2, 4.28, 2.5, 0.42, price, size=17, color=HEX_TEAL, bold=True)
        add_text(s14, xx + 0.2, 4.82, 2.5, 0.85, note, size=10.2, color=HEX_MUTED, line_spacing=1.28)

    add_rect(s14, 0.55, 6.18, 12.23, 0.58, HEX_TEAL_SOFT, HEX_TEAL, radius=True)
    add_text(s14, 0.85, 6.24, 11.6, 0.44, "Domain & SSL: ~₹800–₹1,500/yr   ·   Optional SMS Backup: ~₹0.15–₹0.25/SMS   ·   App Stores (own account): Google $25 once / Apple $99/yr", size=10.5, color=HEX_SLATE, bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)

    # ---- SLIDE 15: COMMERCIALS & ROLLOUT ----
    s15 = prs.slides.add_slide(blank)
    slide_chrome(s15, "14 · COMMERCIALS & LICENSING", "3 Flexible Models: One-Time + AMC · SaaS · Lease / Rent", "All commercial figures are exclusive of GST and applicable third-party charges (*editable proposal draft).", 16)
    add_rect(s15, 0.55, 1.82, 3.92, 2.38, HEX_SLATE, radius=True)
    add_text(s15, 0.78, 2.00, 3.45, 0.24, "ONE-TIME + ANNUAL AMC (CAPEX)", size=8.8, color="#5EEAD4", bold=True)
    add_text(s15, 0.78, 2.28, 3.45, 0.55, inr(COMMERCIALS["final_price"]), size=28, color="#FFFFFF", bold=True)
    add_text(s15, 0.78, 2.86, 3.45, 1.15, f"•  30% OFF {inr(COMMERCIALS['standard_price'])} (40/30/30 milestones)\n•  3 Months FREE Go-Live Warranty\n•  Year 2+ AMC: {inr(COMMERCIALS['amc_annual'])}/yr\n•  Pharmacy One-Time demo: ₹75k + ₹12k AMC", size=9.6, color="#E2E8F0", line_spacing=1.35)

    add_rect(s15, 4.71, 1.82, 3.92, 2.38, "#FFFFFF", HEX_TEAL, radius=True, line_pt=1.5)
    add_text(s15, 4.94, 2.00, 3.45, 0.24, "SAAS SUBSCRIPTION (OPEX)", size=8.8, color=HEX_TEAL, bold=True)
    add_text(s15, 4.94, 2.28, 3.45, 0.55, f"{inr(COMMERCIALS['saas_starter_mo'])} – {inr(COMMERCIALS['saas_pro_mo'])} / mo", size=21, color=HEX_SLATE, bold=True)
    add_text(s15, 4.94, 2.86, 3.45, 1.15, "•  Hospital Starter ₹7,500 · Pro ₹14,500/mo\n•  Pharmacy Lite ₹2,999 · Pro ₹4,999/mo\n•  Hosting, daily backups & updates incl.\n•  Self-service upgrade & add-on packs", size=9.6, color="#334155", line_spacing=1.35)

    add_rect(s15, 8.87, 1.82, 3.91, 2.38, "#FFFBEB", "#D97706", radius=True, line_pt=1.3)
    add_text(s15, 9.10, 2.00, 3.45, 0.24, "LEASE / RENT (TURNKEY)", size=8.8, color="#B45309", bold=True)
    add_text(s15, 9.10, 2.28, 3.45, 0.55, f"{inr(COMMERCIALS['lease_pharmacy_mo'])} – {inr(COMMERCIALS['lease_hospital_mo'])} / mo", size=21, color=HEX_SLATE, bold=True)
    add_text(s15, 9.10, 2.86, 3.45, 1.15, "•  Hospital Lease: ₹18,000/mo (₹50k dep)\n•  Pharmacy Rent: ₹3,500/mo (₹10k dep)\n•  6–12 mo lock-in, refundable deposit\n•  Option to convert to One-Time later", size=9.6, color="#78350F", line_spacing=1.35)

    for i, (wk, wt, wd) in enumerate([
        ("Week 1", "Cloud Setup & Import", "Provision Mumbai server, SSL, wards, beds, tariffs & Palash/CSV migration"),
        ("Week 2", "Department Config", "Configure roles, specialty packs, pharmacy/canteen & biometric payroll"),
        ("Week 3", "UAT & Staff Training", "Hands-on walkthroughs for Doctors, Sisters, Front Desk, Lab, HR & Guards"),
        ("Week 4", "Production Go-Live", "Cutover, mobile apps rollout, WhatsApp activation & 3-mo free support"),
    ]):
        xx = 0.55 + i * 3.12
        add_rect(s15, xx, 4.55, 2.9, 2.1, "#FFFFFF", HEX_BORDER_LIGHT, radius=True)
        add_rect(s15, xx, 4.55, 2.9, 0.42, HEX_TEAL if i % 2 == 0 else HEX_ACCENT)
        add_text(s15, xx + 0.15, 4.6, 2.6, 0.32, wk.upper(), size=10.5, color="#FFFFFF", bold=True, valign=MSO_ANCHOR.MIDDLE)
        add_text(s15, xx + 0.15, 5.1, 2.6, 0.36, wt, size=12.5, color=HEX_SLATE, bold=True)
        add_text(s15, xx + 0.15, 5.5, 2.6, 1.0, wd, size=10.2, color=HEX_MUTED, line_spacing=1.28)

    # ---- SLIDE 16: SIGN-OFF CHECKLIST & SIGNATURE TABLE (LIKE KASLIWAL-POORVA SLIDE 15) ----
    s16 = prs.slides.add_slide(blank)
    add_rect(s16, 0, 0, 13.333, 7.5, HEX_SLATE)
    add_rect(s16, 0, 0, 13.333, 0.12, HEX_TEAL_BRIGHT)
    if LOGO_DARK.exists():
        s16.shapes.add_picture(str(LOGO_DARK), Inches(10.0), Inches(0.45), width=Inches(2.6))
    add_rect(s16, 0.7, 0.48, 2.7, 0.32, "#134E4A", radius=True)
    add_text(s16, 0.85, 0.50, 2.4, 0.28, "15 · CLIENT SIGN-OFF", size=9.2, color="#5EEAD4", bold=True, valign=MSO_ANCHOR.MIDDLE)
    add_text(s16, 0.7, 0.95, 9.2, 0.6, "Hospital Review & Project Sign-Off", size=30, color="#FFFFFF", bold=True)
    add_text(s16, 0.7, 1.56, 11.5, 0.32, f"Confirm scope, kick-off preferences & commercials · {CLIENT['city']}", size=12.5, color="#CBD5E1")

    add_rect(s16, 0.7, 2.15, 5.65, 4.15, HEX_SLATE_SOFT, "#334155", radius=True)
    add_text(s16, 0.98, 2.38, 5.1, 0.3, "KEY DECISIONS CHECKLIST", size=10, color=HEX_TEAL_BRIGHT, bold=True)
    checklist = [
        "☐  Licensing: One-Time + AMC vs. SaaS vs. Lease / Rent",
        "☐  Active Specialty Packs & Pharmacy Store tier confirmed",
        "☐  Payroll Mode: Separate per unit vs. Combined run",
        "☐  Fire Safety Alarm (Code Red) zones & extinguishers logged",
        "☐  Go-Live Onboarding Guide owner assigned",
        "☐  Legacy Data: Palash / Excel CSV export shared",
        "☐  Optional Add-Ons: WhatsApp, Biometric & AI API key",
    ]
    add_text(s16, 0.98, 2.80, 5.1, 3.25, "\n".join(checklist), size=11.0, color="#E2E8F0", line_spacing=1.55)

    # Signature table on right
    sig_rows = [
        ("ROLE", "NAME", "SIGNATURE", "DATE"),
        ("Director / Owner", "", "", ""),
        ("Medical Superintendent", "", "", ""),
        ("Hospital Administrator", "", "", ""),
        ("Project Lead (StratEdge)", PROVIDER["contact"], "", META["date"]),
    ]
    stbl = s16.shapes.add_table(len(sig_rows), 4, Inches(6.65), Inches(2.15), Inches(5.98), Inches(3.2)).table
    stbl.columns[0].width, stbl.columns[1].width, stbl.columns[2].width, stbl.columns[3].width = Inches(1.85), Inches(1.65), Inches(1.55), Inches(0.93)
    for r_idx, rdata in enumerate(sig_rows):
        for c_idx, val in enumerate(rdata):
            cell = stbl.cell(r_idx, c_idx)
            cell.vertical_anchor = MSO_ANCHOR.MIDDLE
            cell.fill.solid()
            cell.fill.fore_color.rgb = rgb(HEX_TEAL if r_idx == 0 else ("#FFFFFF" if r_idx % 2 == 1 else "#F1F5F9"))
            run = cell.text_frame.paragraphs[0].add_run()
            run.text = val
            run.font.name = "Calibri"
            run.font.size = Pt(9.5 if r_idx == 0 else 9.8)
            run.font.bold = r_idx == 0 or c_idx == 0
            run.font.color.rgb = rgb("#FFFFFF" if r_idx == 0 else HEX_SLATE)

    add_rect(s16, 6.65, 5.55, 5.98, 0.75, "#134E4A", HEX_TEAL_BRIGHT, radius=True)
    add_text(s16, 6.85, 5.65, 5.6, 0.55, f"Live Demo Ready  ·  8 Tenants (SaaS / One-Time / Lease · 36+ Logins)\n{PROVIDER['phone']}   |   {PROVIDER['email']}   |   {PROVIDER['web']}", size=10.0, color="#FFFFFF", bold=True, align=PP_ALIGN.CENTER, valign=MSO_ANCHOR.MIDDLE)

    add_text(s16, 0.7, 6.65, 11.9, 0.4, f"{PROVIDER['name']}  ·  {PROVIDER['address']}  ·  {PROVIDER['phone']}  ·  {PROVIDER['web']}", size=10, color="#94A3B8", align=PP_ALIGN.CENTER)

    prs.save(str(pptx_path))
    print(f"Generated PPTX: {pptx_path} ({pptx_path.stat().st_size:,} bytes, {len(prs.slides)} slides)")


if __name__ == "__main__":
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    build_quotation_pdf(OUT_DIR / "Vaidya_Nidhi_Client_Quotation.pdf")
    build_quotation_docx(OUT_DIR / "Vaidya_Nidhi_Client_Quotation.docx")
    build_proposal_pptx(OUT_DIR / "Vaidya_Nidhi_Client_Proposal.pptx")
