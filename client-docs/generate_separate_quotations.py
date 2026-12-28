#!/usr/bin/env python3
"""
Generate 5 separate StratEdge Algo branded client quotations (PDF + editable DOCX)
inside client-docs/quotations/:
  1. Quotation_01_Endoworld_Hospital   (Enterprise — ₹3,15,000 launch offer)
  2. Quotation_02_Khandagale_Hospital  (Pro — ₹1,99,000 launch offer)
  3. Quotation_03_Sai_Nursing_Home     (Starter — ₹1,20,000 launch offer)
  4. Quotation_04_Medical_Store        (PharmacyLite — ₹45,000)
  5. Quotation_05_Pharmacy             (PharmacyPro — ₹75,000)

Run inside Docker (DejaVuSans ensures crisp ₹, ✓, O₂, → glyphs):
  docker run --rm -v "<path>/client-docs:/docs" python:3.12-slim sh -c \
    "apt-get update -qq && apt-get install -y -qq fonts-dejavu-core >/dev/null && \
     pip install -q reportlab python-docx pillow && python /docs/generate_separate_quotations.py"
"""

from pathlib import Path
from docx import Document
from docx.enum.table import WD_TABLE_ALIGNMENT
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml import parse_xml
from docx.oxml.ns import nsdecls
from docx.shared import Inches as DInches, Mm as DMm, Pt as DPt, RGBColor as DRGBColor

from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER, TA_RIGHT
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.platypus import Image as RLImage, PageBreak, Paragraph, SimpleDocTemplate, Spacer, Table, TableStyle

OUT_DIR = Path(__file__).resolve().parent / "quotations"
ASSETS = Path(__file__).resolve().parent / "assets"
LOGO_LIGHT = ASSETS / "stratedge_logo_light.png"

PROVIDER = {
    "name": "StratEdge Algo",
    "tagline": "A Next-Gen IT Services Company  |  Software Development",
    "contact": "Mr. Vijay Palaskar",
    "address": "Shop No. C-17, 2nd Floor, Bizz Tower, Chikalthana MIDC, Chhatrapati Sambhajinagar",
    "phone": "9767952409 / 8208485411",
    "email": "stratedgealgo@gmail.com",
    "web": "www.stratedgealgo.com",
}

DATE_STR = "28 Dec 2026"
VALID_UNTIL = "27 January 2027"

HEX_SLATE = "#0F172A"
HEX_TEAL = "#0F766E"
HEX_TEAL_SOFT = "#E6F6F4"
HEX_AMBER = "#B45309"
HEX_AMBER_BG = "#FFFBEB"
HEX_BG = "#F4F6F9"
HEX_BORDER = "#CBD5E1"
HEX_MUTED = "#64748B"

CLIENTS = [
    {
        "file": "Quotation_01_Endoworld_Hospital",
        "ref": "SEA/VN/2026/EW-01",
        "name": "Endoworld Hospital",
        "address": "Plot No. 723, In Front of Airport, Chikalthana, Chhatrapati Sambhajinagar – 431007",
        "profile": "100-Bed Multi-Specialty & Mother-Child Care Hospital",
        "plan_tier": "Enterprise",
        "std_price": 450000,
        "discount_pct": 30,
        "final_price": 315000,
        "final_words": "Rupees Three Lakh Fifteen Thousand Only",
        "amc_yr": 48000,
        "saas_mo": 25000,
        "saas_yr": 250000,
        "lease_mo": 28000,
        "lease_dep": 75000,
        "hosting_note": "~₹2,500–₹4,000/mo (Mumbai data residency, daily backups, billed at actuals)",
        "demo_hint": "Hospital Code: endoworld · Login: endo.admin / dr.deshmukh (SaaS) or siddharth / siddharth.admin (One-Time + AMC)",
        "modules": [
            ("Clinical Core & AI EMR", "1-screen OPD registration, UHID, ABHA Scan & Share, TV Queue, 3-col Doctor EMR (MR/HI/EN voice notes → SOAP), visual IPD bed map, 5-dept discharge checklists & WHO OT safety checks."),
            ("18 Specialty Packs", "IVF/ART Act 2021, Gynecology & Endoscopy, Pediatrics/NICU growth & vaccine alerts, Cardiology Cath Lab, Dental Odontogram, Pathology QC/Trend PDF, Ortho/Physio, Ophthalmology, Oncology/Dialysis & Ayurveda."),
            ("Pharmacy, Canteen & Store", "FIFO batches, near-expiry alerts, Rx CRUD & upload, Schedule H/H1/X narcotics, ward indents, IPD diet sheet (Diabetic/Renal/Soft/NPO), visitor POS, grocery stock & wastage P&L."),
            ("Billing, TPA & Tally", "Immutable double-entry ledger, split billing, doctor payout engine, MJPJAY/cashless TPA claim pipeline, Razorpay Route split settlements, GST invoices & 1-click Tally XML / Zoho CSV."),
            ("Multi-Unit HR & Payroll", "Separate or combined payroll for Hospital, Canteen, Pharmacy & Pathology; PF/ESIC/PT/TDS 194J formula engine; eSSL/ZKTeco biometric sync; shift rosters, advances, F&F & Excel exports."),
            ("3 Mobile Apps & Safety", "Consumer Health Locker, Doctor Companion (Patient 360° & Voice Notes), Field Ops (Live QR, Porters, SOS), Code Red Fire Safety Alarm + Mock Drills, Onboarding Guide & NABH Audit Dossier PDF."),
        ],
    },
    {
        "file": "Quotation_02_Khandagale_Hospital",
        "ref": "SEA/VN/2026/KH-02",
        "name": "Khandagale Hospital & Maternity",
        "address": "[Confirm exact street address & bed count — Chhatrapati Sambhajinagar / Maharashtra]",
        "profile": "20–50 Bed Multi-Specialty, Surgery & Maternity Hospital",
        "plan_tier": "Pro",
        "std_price": 250000,
        "discount_pct": 20,
        "final_price": 199000,
        "final_words": "Rupees One Lakh Ninety-Nine Thousand Only",
        "amc_yr": 36000,
        "saas_mo": 14500,
        "saas_yr": 145000,
        "lease_mo": 18000,
        "lease_dep": 50000,
        "hosting_note": "~₹2,000–₹3,000/mo (Mumbai data residency, daily backups, billed at actuals)",
        "demo_hint": "Hospital Code: apexcare / apex.admin (Pro SaaS) · citylife / citylife.admin (Lease / Rent)",
        "modules": [
            ("OPD, Queue & Doctor EMR", "Offline-first 1-screen registration, instant UHID, waiting-room TV queue, keyboard e-Rx builder, MR/HI/EN AI voice SOAP notes & Patient 360° history drawer."),
            ("IPD, Maternity & Discharge", "Visual ward/bed map, Admit & 5-Dept Discharge Checklists locking gate-pass, nursing vitals/fluid/MAR charts, birth/death register & 1-click discharge summary PDF."),
            ("Up to 10 Specialty Packs", "Includes Gynecology/Obstetrics, Laparoscopic/General Surgery, Pediatrics/NICU vaccine reminders, Pathology/Diagnostics & Orthopaedics (expandable anytime)."),
            ("Billing, TPA & Pharmacy", "OPD/IPD invoices, cashless TPA & MJPJAY claim tracker, FIFO pharmacy batches & ward indents, GST invoices, doctor payouts & 1-click Tally Prime export."),
            ("Staff Attendance & Payroll", "Biometric push/CSV import, monthly attendance grid (1–31), PF/ESIC/PT/TDS formula payroll, leave approvals, salary slip PDFs & staff ID badges."),
            ("Safety, Onboarding & Mobile", "Code Red Fire Safety Alarm & extinguisher refill logs, interactive 9-step Go-Live Onboarding Guide, WhatsApp token/PDF alerts & 3 synced Flutter mobile apps."),
        ],
    },
    {
        "file": "Quotation_03_Sai_Nursing_Home",
        "ref": "SEA/VN/2026/SN-03",
        "name": "Sai Nursing Home",
        "address": "Akashwani Road / Bhanudas Nagar, Jawahar Colony Rd, Chhatrapati Sambhajinagar – 431001",
        "profile": "Laparoscopy, Infertility & Specialty Nursing Home",
        "plan_tier": "Starter",
        "std_price": 150000,
        "discount_pct": 20,
        "final_price": 120000,
        "final_words": "Rupees One Lakh Twenty Thousand Only",
        "amc_yr": 22000,
        "saas_mo": 7500,
        "saas_yr": 75000,
        "lease_mo": 9500,
        "lease_dep": 25000,
        "hosting_note": "~₹1,800–₹2,500/mo (Mumbai data residency, daily backups, billed at actuals)",
        "demo_hint": "Hospital Code: khandagle · Login: khandagle.admin (Starter SaaS · 3 Specialty Packs)",
        "modules": [
            ("Fast 1-Screen OPD & Queue", "Instant patient registration, UHID, token display, offline-first reception (zero downtime during internet drops) & 2-line website booking widget."),
            ("Doctor 3-Column EMR", "Past visit timeline, MR/HI/EN voice note dictation → structured SOAP, Rx templates, instant PDF prescriptions & Patient 360° mobile access."),
            ("3 Core Specialty Packs", "Pre-configured for Laparoscopy/Gynec, IVF/Infertility cycle & ART Act 2021 forms, and Diagnostics (additional packs toggleable anytime)."),
            ("Nursing Home IPD & Billing", "Compact bed map, admission/discharge checklist, surgical package billing, Cash/UPI/Card receipts, GST-ready PDF invoices & Tally export."),
            ("WhatsApp & Patient Locker", "Automated appointment confirmations, OPD turn reminders, instant Rx/Bill PDF sharing & family digital health locker."),
            ("Fire Safety & Go-Live Guide", "Code Red Fire Safety Alarm & extinguisher tracker, guided Onboarding Checklist, Light/Dark UI & clean English/Marathi/Hindi labels."),
        ],
    },
    {
        "file": "Quotation_04_Medical_Store",
        "ref": "SEA/VN/2026/MS-04",
        "name": "[Medical Store Name]",
        "address": "[Street Address, Area], Chhatrapati Sambhajinagar, Maharashtra",
        "profile": "Standalone Retail Medical Store / Chemist Shop",
        "plan_tier": "PharmacyLite",
        "std_price": 45000,
        "discount_pct": 0,
        "final_price": 45000,
        "final_words": "Rupees Forty-Five Thousand Only",
        "amc_yr": 8000,
        "saas_mo": 2999,
        "saas_yr": 29990,
        "lease_mo": 3500,
        "lease_dep": 10000,
        "hosting_note": "~₹800–₹1,200/mo (or ₹0 extra under SaaS / Lease plans)",
        "demo_hint": "Store Code: leasemed · Login: leasemed.admin (PharmacyLite Lease / Rent)",
        "modules": [
            ("Fast Retail POS Billing", "High-speed billing counter (80mm/58mm thermal & A4 GST invoices), offline-first queue resilience, Cash/UPI/Card split & instant sales returns."),
            ("FIFO Batch & Expiry Control", "Automatic First-Expiry-First-Out batch picking, customizable 60/90-day near-expiry alerts & low-stock reorder badges to prevent dead stock."),
            ("Rx Upload & Order History", "Full prescription order CRUD, photo/PDF prescription attachment vault, customer order history & instant refill lookup."),
            ("Drug License & GST Compliance", "Form 20B/21B store settings, GSTIN & tax slab breakdown, Schedule H / H1 / X narcotics register & 1-click Tally / Excel export."),
            ("Short-Book & Supplier POs", "Digital short-book reorder list, distributor purchase orders (PO), GRN bill entry & purchase rate tracking."),
            ("Safety & 7-Step Onboarding", "Fire extinguisher expiry tracker + Code Red emergency alert, 7-step Store Onboarding Guide & clean responsive mobile-browser UI."),
        ],
    },
    {
        "file": "Quotation_05_Pharmacy",
        "ref": "SEA/VN/2026/PH-05",
        "name": "[Pharmacy Name]",
        "address": "[Hospital-Attached / Multi-Counter Address], Chhatrapati Sambhajinagar, Maharashtra",
        "profile": "Hospital-Attached or Multi-Counter Pharmacy",
        "plan_tier": "PharmacyPro",
        "std_price": 75000,
        "discount_pct": 0,
        "final_price": 75000,
        "final_words": "Rupees Seventy-Five Thousand Only",
        "amc_yr": 12000,
        "saas_mo": 4999,
        "saas_yr": 49990,
        "lease_mo": 6000,
        "lease_dep": 18000,
        "hosting_note": "~₹1,000–₹1,500/mo (or ₹0 extra under SaaS / Lease plans)",
        "demo_hint": "Store Code: medstore / medstore.admin (SaaS) · caremed / caremed.admin (One-Time + AMC)",
        "modules": [
            ("Everything in Medical Store", "Fast POS (80mm/58mm/A4), FIFO batch & near-expiry control, Rx upload vault, Schedule H/H1/X register, Short-Book & GST/Tally exports."),
            ("Hospital Ward Indent Sync", "Real-time IPD/OT/ICU ward medicine indent requests straight from nursing stations with instant stock deduction & issue tracking."),
            ("Sub-Store Transfers & GRN", "Multi-counter stock transfers (Main Store ↔ OPD Counter ↔ OT), distributor PO approvals, GRN entry & complete audit movement logs."),
            ("Separate GST & Route Split", "Independent GSTIN & Razorpay Route direct bank settlement account for hospital-attached external medical partners."),
            ("Pharmacy Staff & Payroll", "Dedicated role/sub-role management (Pharmacist, Store Manager, Billing Staff), attendance tracking & separate monthly formula payroll."),
            ("WhatsApp Refills & Safety", "Automated WhatsApp refill/bill alerts, Code Red Fire Safety Alarm across counters, 7-step Onboarding Guide & mobile app sync."),
        ],
    },
]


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


def register_fonts():
    for reg, bold, italic in [
        ("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSans-Oblique.ttf"),
        ("/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf", "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf", "/usr/share/fonts/truetype/liberation/LiberationSans-Italic.ttf"),
    ]:
        if Path(reg).exists() and Path(bold).exists():
            pdfmetrics.registerFont(TTFont("VNSans", reg))
            pdfmetrics.registerFont(TTFont("VNSans-Bold", bold))
            pdfmetrics.registerFont(TTFont("VNSans-Italic", italic if Path(italic).exists() else reg))
            pdfmetrics.registerFontFamily("VNSans", normal="VNSans", bold="VNSans-Bold", italic="VNSans-Italic", boldItalic="VNSans-Bold")
            return "VNSans", "VNSans-Bold"
    return "Helvetica", "Helvetica-Bold"


def build_pdf(c: dict, pdf_path: Path, fn_reg: str, fn_bold: str):
    c_slate = colors.HexColor(HEX_SLATE)
    c_teal = colors.HexColor(HEX_TEAL)
    c_teal_soft = colors.HexColor(HEX_TEAL_SOFT)
    c_amber_bg = colors.HexColor(HEX_AMBER_BG)
    c_bg = colors.HexColor(HEX_BG)
    c_border = colors.HexColor(HEX_BORDER)
    c_muted = colors.HexColor(HEX_MUTED)
    c_white = colors.white

    def st(name, **kw):
        kw.setdefault("fontName", fn_reg)
        kw.setdefault("fontSize", 7.4)
        kw.setdefault("leading", 10.2)
        kw.setdefault("textColor", c_slate)
        return ParagraphStyle(name, **kw)

    s_th = st("th", fontName=fn_bold, fontSize=6.6, leading=8.5, textColor=c_white)
    s_b = st("b", fontName=fn_bold, fontSize=7.2, leading=9.8)
    s_cell = st("cell", fontSize=7.0, leading=9.6)
    s_small = st("sm", fontSize=6.6, leading=9.0, textColor=c_muted)
    s_right_b = st("rb", fontName=fn_bold, fontSize=7.4, leading=10.0, alignment=TA_RIGHT)

    def draw_chrome(canvas, doc):
        canvas.saveState()
        w, h = A4
        canvas.setFillColor(c_teal)
        canvas.rect(0, h - 4 * mm, w, 4 * mm, stroke=0, fill=1)
        canvas.setStrokeColor(c_border)
        canvas.setLineWidth(0.5)
        canvas.line(12 * mm, 12 * mm, w - 12 * mm, 12 * mm)
        canvas.setFont(fn_reg, 6.4)
        canvas.setFillColor(c_muted)
        canvas.drawString(12 * mm, 8 * mm, f"{PROVIDER['name']}  |  {c['ref']}  |  {c['name']}")
        canvas.drawRightString(w - 12 * mm, 8 * mm, f"Page {doc.page} of 2")
        canvas.restoreState()

    doc = SimpleDocTemplate(
        str(pdf_path), pagesize=A4,
        leftMargin=12 * mm, rightMargin=12 * mm, topMargin=10 * mm, bottomMargin=15 * mm,
        title=f"Vaidya Nidhi Quotation — {c['name']}",
    )
    pw = A4[0] - 24 * mm
    story = []

    # Header with Logo
    logo_cell = RLImage(str(LOGO_LIGHT), width=46 * mm, height=12 * mm, kind="proportional") if LOGO_LIGHT.exists() else Paragraph(f"<b>{PROVIDER['name']}</b>", st("lg", fontName=fn_bold, fontSize=14, textColor=c_teal))
    hdr = Table([[
        logo_cell,
        Paragraph(
            f'<font size="11.5" color="{HEX_SLATE}"><b>CLIENT QUOTATION</b></font><br/>'
            f'<font size="7.0" color="{HEX_TEAL}"><b>Ref: {c["ref"]}</b></font><br/>'
            f'<font size="6.6" color="{HEX_MUTED}">Date: {DATE_STR}  |  Valid: 30 Days ({VALID_UNTIL})</font>',
            st("hr", alignment=TA_RIGHT, leading=11),
        ),
    ]], colWidths=[pw * 0.52, pw * 0.48])
    hdr.setStyle(TableStyle([("VALIGN", (0, 0), (-1, -1), "MIDDLE"), ("BOTTOMPADDING", (0, 0), (-1, -1), 4)]))
    story.append(hdr)
    story.append(Spacer(1, 2 * mm))

    # From / To Box
    ft = Table([[
        Paragraph(
            f'<font size="6.0" color="{HEX_TEAL}"><b>FROM (SERVICE PROVIDER)</b></font><br/>'
            f'<b>{PROVIDER["name"]}</b> · {PROVIDER["contact"]}<br/>'
            f'<font size="6.7" color="{HEX_MUTED}">{PROVIDER["address"]}<br/>{PROVIDER["phone"]}  |  {PROVIDER["email"]}</font>',
            st("fm", fontSize=7.2, leading=10),
        ),
        Paragraph(
            f'<font size="6.0" color="{HEX_TEAL}"><b>PREPARED FOR (CLIENT)</b></font><br/>'
            f'<b>{c["name"]}</b><br/>'
            f'<font size="6.7" color="{HEX_MUTED}">{c["address"]}<br/>Profile: {c["profile"]}  ·  Plan: <b>{c["plan_tier"]}</b></font>',
            st("to", fontSize=7.2, leading=10),
        ),
    ]], colWidths=[pw / 2 - 1 * mm, pw / 2 + 1 * mm])
    ft.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_bg),
        ("BOX", (0, 0), (-1, -1), 0.5, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.5, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 6), ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 7), ("RIGHTPADDING", (0, 0), (-1, -1), 7),
    ]))
    story.append(ft)
    story.append(Spacer(1, 3 * mm))

    def sec_bar(num, title):
        t = Table([[Paragraph(f'<font color="{HEX_TEAL}"><b>{num}</b></font>&nbsp;&nbsp;<b>{title}</b>', st("sb", fontName=fn_bold, fontSize=8.4, textColor=c_slate))]], colWidths=[pw])
        t.setStyle(TableStyle([
            ("BACKGROUND", (0, 0), (-1, -1), c_teal_soft),
            ("LINEBEFORE", (0, 0), (0, -1), 2.5, c_teal),
            ("TOPPADDING", (0, 0), (-1, -1), 3.5), ("BOTTOMPADDING", (0, 0), (-1, -1), 3.5),
            ("LEFTPADDING", (0, 0), (-1, -1), 6),
        ]))
        return t

    # Section 01: Highlight KPI Strip
    save_amt = c["std_price"] - c["final_price"]
    kpis = Table([[
        Paragraph(f'<font size="5.8" color="{HEX_TEAL}"><b>ONE-TIME + AMC (RECOMMENDED)</b></font><br/><font size="13" color="{HEX_SLATE}"><b>{inr(c["final_price"])}</b></font><br/><font size="6.1" color="{HEX_MUTED}">{"Save " + inr(save_amt) + f" ({c['discount_pct']}% off)" if save_amt > 0 else "Excl. GST"} · AMC {inr(c["amc_yr"])}/yr</font>', st("k1", leading=12.5)),
        Paragraph(f'<font size="5.8" color="{HEX_TEAL}"><b>SAAS SUBSCRIPTION</b></font><br/><font size="13" color="{HEX_SLATE}"><b>{inr(c["saas_mo"])}/mo</b></font><br/><font size="6.1" color="{HEX_MUTED}">Annual: {inr(c["saas_yr"])}/yr · Hosting incl.</font>', st("k2", leading=12.5)),
        Paragraph(f'<font size="5.8" color="{HEX_AMBER}"><b>LEASE / RENT OPTION</b></font><br/><font size="13" color="{HEX_SLATE}"><b>{inr(c["lease_mo"])}/mo</b></font><br/><font size="6.1" color="{HEX_MUTED}">Deposit: {inr(c["lease_dep"])} (refundable)</font>', st("k3", leading=12.5)),
    ]], colWidths=[pw / 3] * 3)
    kpis.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (0, 0), c_teal_soft),
        ("BACKGROUND", (1, 0), (1, 0), colors.white),
        ("BACKGROUND", (2, 0), (2, 0), c_amber_bg),
        ("BOX", (0, 0), (-1, -1), 0.6, c_border),
        ("INNERGRID", (0, 0), (-1, -1), 0.5, c_border),
        ("TOPPADDING", (0, 0), (-1, -1), 6), ("BOTTOMPADDING", (0, 0), (-1, -1), 6),
        ("LEFTPADDING", (0, 0), (-1, -1), 8),
    ]))
    story.append(kpis)
    story.append(Spacer(1, 3.5 * mm))

    # Section 02: Tailored Scope
    story.append(sec_bar("01", f"Tailored Scope of Delivery — {c['plan_tier']} ({c['profile']})"))
    story.append(Spacer(1, 1.8 * mm))
    srows = [[Paragraph("MODULE", s_th), Paragraph("INCLUDED CAPABILITIES", s_th)]]
    for m, d in c["modules"]:
        srows.append([Paragraph(m, s_b), Paragraph(d, s_cell)])
    stbl = Table(srows, colWidths=[44 * mm, pw - 44 * mm])
    stbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.6), ("BOTTOMPADDING", (0, 0), (-1, -1), 4.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5), ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(stbl)
    story.append(Spacer(1, 3.5 * mm))

    # Section 03: Commercial Summary
    story.append(sec_bar("02", "Commercial Summary — One-Time Perpetual License (*Excl. GST)"))
    story.append(Spacer(1, 1.8 * mm))
    crows = [
        [Paragraph("DESCRIPTION", s_th), Paragraph("DETAILS", s_th), Paragraph("AMOUNT (INR)", st("thr", fontName=fn_bold, fontSize=6.6, textColor=c_white, alignment=TA_RIGHT))],
        [Paragraph(f"Vaidya Nidhi — {c['plan_tier']} Edition", s_b), Paragraph(c["profile"], s_cell), Paragraph(f"{inr(c['std_price'])}.00", s_right_b)],
    ]
    if save_amt > 0:
        crows.append([Paragraph(f"Less: Chh. Sambhajinagar Launch Discount ({c['discount_pct']}% OFF)", s_cell), Paragraph("Partner Launch Offer", s_cell), Paragraph(f"− {inr(save_amt)}.00", st("disc", fontName=fn_bold, fontSize=7.2, alignment=TA_RIGHT, textColor=colors.HexColor("#15803D")))])
    crows.append([Paragraph("FINAL ONE-TIME PRICE (EXCL. GST)", st("ftw", fontName=fn_bold, fontSize=7.2, textColor=c_white)), Paragraph("Includes 3-Mo Free Warranty", st("ftw2", fontSize=6.9, textColor=c_white)), Paragraph(f"{inr(c['final_price'])}.00", st("ftw3", fontName=fn_bold, fontSize=8.0, textColor=c_white, alignment=TA_RIGHT))])
    ctbl = Table(crows, colWidths=[72 * mm, pw - 107 * mm, 35 * mm])
    ctbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("BACKGROUND", (0, -1), (-1, -1), c_teal),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
        ("TOPPADDING", (0, 0), (-1, -1), 5.0), ("BOTTOMPADDING", (0, 0), (-1, -1), 5.0),
        ("LEFTPADDING", (0, 0), (-1, -1), 6), ("RIGHTPADDING", (0, 0), (-1, -1), 6),
    ]))
    story.append(ctbl)
    story.append(Spacer(1, 1.5 * mm))
    story.append(Paragraph(f"<b>Amount in Words:</b> {c['final_words']} (exclusive of GST and third-party actuals). <b>Year 2+ AMC:</b> {inr(c['amc_yr'])}/yr.", s_small))

    # ---- PAGE 2: 3-MODEL COMPARISON, MILESTONES, TERMS & SIGN-OFF ----
    story.append(PageBreak())
    story.append(sec_bar("03", "Compare All 3 Licensing Models"))
    story.append(Spacer(1, 1.8 * mm))
    mrows = [
        [Paragraph("MODEL", s_th), Paragraph("UPFRONT", s_th), Paragraph("RECURRING", s_th), Paragraph("UPDATES & HOSTING", s_th), Paragraph("BEST FOR", s_th)],
        [Paragraph("One-Time + AMC", s_b), Paragraph(inr(c["final_price"]), s_b), Paragraph(f"{inr(c['amc_yr'])}/yr (Yr 2+)", s_cell), Paragraph("Updates incl. w/ AMC; hosting at actuals", s_cell), Paragraph("Established CapEx purchase", s_cell)],
        [Paragraph("SaaS Subscription", s_b), Paragraph("₹0 Setup", s_cell), Paragraph(f"{inr(c['saas_mo'])}/mo ({inr(c['saas_yr'])}/yr)", s_cell), Paragraph("Cloud hosting, backups & updates incl.", s_cell), Paragraph("Low startup cost / fast scale", s_cell)],
        [Paragraph("Lease / Rent", s_b), Paragraph(f"{inr(c['lease_dep'])} dep.", s_cell), Paragraph(f"{inr(c['lease_mo'])}/mo", s_cell), Paragraph("Included during lease term (6–12 mo lock)", s_cell), Paragraph("Rented premises / pilot start", s_cell)],
    ]
    mtbl = Table(mrows, colWidths=[30 * mm, 24 * mm, 35 * mm, 53 * mm, pw - 142 * mm])
    mtbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_teal_soft, c_white, c_amber_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "TOP"),
        ("TOPPADDING", (0, 0), (-1, -1), 5.0), ("BOTTOMPADDING", (0, 0), (-1, -1), 5.0),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5), ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(mtbl)
    story.append(Spacer(1, 3.5 * mm))

    # Milestones (One-Time option)
    story.append(sec_bar("04", "Payment Milestones (One-Time Option — 40% / 30% / 30%)"))
    story.append(Spacer(1, 1.8 * mm))
    m1 = round(c["final_price"] * 0.40)
    m2 = round(c["final_price"] * 0.30)
    m3 = c["final_price"] - m1 - m2
    prows = [
        [Paragraph("MILESTONE", s_th), Paragraph("SHARE", s_th), Paragraph("TRIGGER", s_th), Paragraph("AMOUNT (EXCL. GST)", st("pr", fontName=fn_bold, fontSize=6.6, textColor=c_white, alignment=TA_RIGHT))],
        [Paragraph("Milestone 1 — Kick-Off", s_b), Paragraph("40%", s_cell), Paragraph("PO confirmation, server provisioning & Onboarding Guide start", s_cell), Paragraph(f"{inr(m1)}.00", s_right_b)],
        [Paragraph("Milestone 2 — UAT Demo", s_b), Paragraph("30%", s_cell), Paragraph("Department-wise UAT & data migration verification", s_cell), Paragraph(f"{inr(m2)}.00", s_right_b)],
        [Paragraph("Milestone 3 — Go-Live", s_b), Paragraph("30%", s_cell), Paragraph("Production cutover, staff training & 3-month free support", s_cell), Paragraph(f"{inr(m3)}.00", s_right_b)],
    ]
    ptbl = Table(prows, colWidths=[42 * mm, 16 * mm, pw - 92 * mm, 34 * mm])
    ptbl.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, 0), c_slate),
        ("ROWBACKGROUNDS", (0, 1), (-1, -1), [c_white, c_bg]),
        ("GRID", (0, 0), (-1, -1), 0.4, c_border),
        ("VALIGN", (0, 0), (-1, -1), "MIDDLE"),
        ("TOPPADDING", (0, 0), (-1, -1), 4.6), ("BOTTOMPADDING", (0, 0), (-1, -1), 4.6),
        ("LEFTPADDING", (0, 0), (-1, -1), 5.5), ("RIGHTPADDING", (0, 0), (-1, -1), 5.5),
    ]))
    story.append(ptbl)
    story.append(Spacer(1, 3.5 * mm))

    # Running Costs & Live Demo Access
    story.append(sec_bar("05", "Cloud Hosting, Third-Party Actuals & Live Demo Login"))
    story.append(Spacer(1, 1.8 * mm))
    story.append(Paragraph(
        f"• <b>Dedicated Hosting:</b> {c['hosting_note']}. Included free under SaaS / Lease plans.<br/>"
        f"• <b>Optional Add-Ons (₹0 if disabled):</b> FCM Push Alerts (FREE), Razorpay Route (~2%/txn), WhatsApp Utility (~₹0.115/msg), AI Voice/SOAP (BYOK Gemini/OpenAI).<br/>"
        f"• <b>Live Demo Walkthrough:</b> {c['demo_hint']} · Password: <b>Vaidya@2026</b>",
        st("rc", fontSize=7.0, leading=10.6),
    ))
    story.append(Spacer(1, 3.5 * mm))

    # Terms
    story.append(sec_bar("06", "Key Terms & Acceptance"))
    story.append(Spacer(1, 1.8 * mm))
    for ln in [
        f"<b>1. Validity:</b> Valid for 30 days from {DATE_STR} (up to {VALID_UNTIL}).",
        "<b>2. Taxes:</b> All amounts are <b>EXCLUSIVE of GST</b> and applicable third-party charges (hosting, SMS, WhatsApp, payment gateway, hardware).",
        "<b>3. Data Ownership:</b> 100% of patient, clinical, pharmacy, billing, payroll & document data belongs solely to the Client.",
        "<b>4. Warranty & Support:</b> 3 months FREE defect warranty post Go-Live; Year 2+ AMC covers upgrades, security patches & business-hours support.",
    ]:
        story.append(Paragraph(ln, st("tm", fontSize=7.0, leading=10.0)))
        story.append(Spacer(1, 1.2 * mm))

    story.append(Spacer(1, 5 * mm))
    sig = Table([[
        Paragraph(
            f'<font size="6.0" color="{HEX_TEAL}"><b>FOR {PROVIDER["name"].upper()}</b></font><br/>'
            f'<font size="9"><b>{PROVIDER["contact"]}</b></font><br/>'
            f'<font size="6.6" color="{HEX_MUTED}">Authorized Signatory · {PROVIDER["name"]}</font><br/><br/><br/>'
            f'<font size="6.6">Signature &amp; Stamp &nbsp;&nbsp;&nbsp;&nbsp;&nbsp; Date: {DATE_STR}</font><br/>'
            f'<font size="6.3" color="{HEX_MUTED}">{PROVIDER["phone"]}  |  {PROVIDER["email"]}</font>',
            st("s1", fontSize=7.0, leading=10.2),
        ),
        Paragraph(
            f'<font size="6.0" color="{HEX_TEAL}"><b>ACCEPTED BY — CLIENT</b></font><br/>'
            f'<font size="9"><b>{c["name"]}</b></font><br/>'
            f'<font size="6.6" color="{HEX_MUTED}">Authorized Signatory / Owner / Director</font><br/><br/><br/>'
            f'<font size="6.6">Signature &amp; Seal &nbsp;&nbsp;&nbsp;&nbsp;&nbsp; Date: ___ / ___ / 202__</font><br/>'
            f'<font size="6.3" color="{HEX_MUTED}">Selected Model: ☐ One-Time+AMC  ☐ SaaS  ☐ Lease</font>',
            st("s2", fontSize=7.0, leading=10.2),
        ),
    ]], colWidths=[pw / 2 - 1.5 * mm, pw / 2 + 1.5 * mm])
    sig.setStyle(TableStyle([
        ("BACKGROUND", (0, 0), (-1, -1), c_white),
        ("BOX", (0, 0), (-1, -1), 0.7, c_border),
        ("LINEBEFORE", (1, 0), (1, 0), 0.7, c_border),
        ("TOPPADDING", (0, 0), (-1, -1), 8), ("BOTTOMPADDING", (0, 0), (-1, -1), 8),
        ("LEFTPADDING", (0, 0), (-1, -1), 8), ("RIGHTPADDING", (0, 0), (-1, -1), 8),
    ]))
    story.append(sig)
    story.append(Spacer(1, 5 * mm))
    story.append(Paragraph(
        f'<font color="{HEX_TEAL}"><b>Thank you for choosing {PROVIDER["name"]}  |  {PROVIDER["web"]}</b></font><br/>'
        f'<font color="{HEX_MUTED}">{PROVIDER["address"]}</font>',
        st("ft2", fontSize=7.0, leading=10, alignment=TA_CENTER),
    ))

    doc.build(story, onFirstPage=draw_chrome, onLaterPages=draw_chrome)


def _bg(cell, hx):
    cell._tc.get_or_add_tcPr().append(parse_xml(f'<w:shd {nsdecls("w")} w:fill="{hx.lstrip("#")}"/>'))


def _pad(cell, t=65, b=65, l=95, r=95):
    cell._tc.get_or_add_tcPr().append(parse_xml(f'<w:tcMar {nsdecls("w")}><w:top w:w="{t}" w:type="dxa"/><w:bottom w:w="{b}" w:type="dxa"/><w:left w:w="{l}" w:type="dxa"/><w:right w:w="{r}" w:type="dxa"/></w:tcMar>'))


def build_docx(c: dict, docx_path: Path):
    doc = Document()
    for sec in doc.sections:
        sec.page_width, sec.page_height = DMm(210), DMm(297)
        sec.left_margin, sec.right_margin, sec.top_margin, sec.bottom_margin = DMm(14), DMm(14), DMm(12), DMm(12)
    doc.styles["Normal"].font.name = "Calibri"
    doc.styles["Normal"].font.size = DPt(9)

    ht = doc.add_table(rows=1, cols=2)
    ht.alignment = WD_TABLE_ALIGNMENT.CENTER
    lc, rc = ht.rows[0].cells
    if LOGO_LIGHT.exists():
        lc.paragraphs[0].add_run().add_picture(str(LOGO_LIGHT), width=DInches(1.85))
    else:
        r = lc.paragraphs[0].add_run(PROVIDER["name"])
        r.bold = True; r.font.size = DPt(14)
    rp = rc.paragraphs[0]; rp.alignment = WD_ALIGN_PARAGRAPH.RIGHT
    rr = rp.add_run(f"CLIENT QUOTATION\nRef: {c['ref']}\nDate: {DATE_STR} | Valid: 30 Days")
    rr.bold = True; rr.font.size = DPt(8.8)

    p_ft = doc.add_paragraph()
    p_ft.paragraph_format.space_before = DPt(8)
    p_ft.add_run("FROM: ").bold = True
    p_ft.add_run(f"{PROVIDER['name']} ({PROVIDER['contact']}) · {PROVIDER['phone']} · {PROVIDER['email']}\n")
    p_ft.add_run("TO: ").bold = True
    p_ft.add_run(f"{c['name']} · {c['address']} ({c['profile']} · Plan: {c['plan_tier']})")

    h1 = doc.add_paragraph(); h1.paragraph_format.space_before = DPt(8)
    r1 = h1.add_run(f"01  Scope of Delivery — {c['plan_tier']} Edition")
    r1.bold = True; r1.font.size = DPt(10.5); r1.font.color.rgb = DRGBColor(0x0F, 0x76, 0x6E)
    st = doc.add_table(rows=len(c["modules"]) + 1, cols=2)
    for ci, txt in enumerate(["MODULE", "INCLUDED CAPABILITIES"]):
        _bg(st.rows[0].cells[ci], HEX_SLATE); _pad(st.rows[0].cells[ci])
        rr = st.rows[0].cells[ci].paragraphs[0].add_run(txt)
        rr.bold = True; rr.font.size = DPt(8); rr.font.color.rgb = DRGBColor(0xFF, 0xFF, 0xFF)
    for idx, (m, d) in enumerate(c["modules"], 1):
        bg = "#FFFFFF" if idx % 2 == 1 else HEX_BG
        for ci, val in enumerate([m, d]):
            _bg(st.rows[idx].cells[ci], bg); _pad(st.rows[idx].cells[ci])
            rr = st.rows[idx].cells[ci].paragraphs[0].add_run(val)
            rr.font.size = DPt(8); rr.bold = ci == 0

    h2 = doc.add_paragraph(); h2.paragraph_format.space_before = DPt(10)
    r2 = h2.add_run("02  Licensing & Commercial Comparison (*Excl. GST)")
    r2.bold = True; r2.font.size = DPt(10.5); r2.font.color.rgb = DRGBColor(0x0F, 0x76, 0x6E)
    mt = doc.add_table(rows=4, cols=4)
    for ri, row in enumerate([
        ("MODEL", "UPFRONT", "RECURRING", "NOTES"),
        ("One-Time + AMC (Rec.)", inr(c["final_price"]), f"{inr(c['amc_yr'])}/yr (Yr 2+)", f"3-mo free warranty ({c['final_words']})"),
        ("SaaS Subscription", "₹0 Setup", f"{inr(c['saas_mo'])}/mo ({inr(c['saas_yr'])}/yr)", "Cloud hosting, daily backups & updates incl."),
        ("Lease / Rent", f"{inr(c['lease_dep'])} dep.", f"{inr(c['lease_mo'])}/mo", "6–12 mo lock-in; convertible to One-Time"),
    ]):
        bg = HEX_SLATE if ri == 0 else (HEX_TEAL_SOFT if ri == 1 else ("#FFFFFF" if ri == 2 else HEX_AMBER_BG))
        for ci, val in enumerate(row):
            _bg(mt.rows[ri].cells[ci], bg); _pad(mt.rows[ri].cells[ci])
            rr = mt.rows[ri].cells[ci].paragraphs[0].add_run(val)
            rr.font.size = DPt(8); rr.bold = ri == 0 or ci == 0
            if ri == 0:
                rr.font.color.rgb = DRGBColor(0xFF, 0xFF, 0xFF)

    p_n = doc.add_paragraph(); p_n.paragraph_format.space_before = DPt(8)
    p_n.add_run("Hosting: ").bold = True; p_n.add_run(c["hosting_note"] + "\n")
    p_n.add_run("Live Demo: ").bold = True; p_n.add_run(c["demo_hint"] + " · Password: Vaidya@2026\n")
    p_n.add_run("Selected Model: ").bold = True; p_n.add_run("☐ One-Time + AMC   ☐ SaaS   ☐ Lease / Rent")

    p_s = doc.add_paragraph(); p_s.paragraph_format.space_before = DPt(18)
    p_s.add_run(f"For {PROVIDER['name']} ({PROVIDER['contact']}) ____________________    Accepted by {c['name']} ____________________  Date: ___/___/202__").font.size = DPt(8.4)
    doc.save(str(docx_path))


def main():
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    fn_reg, fn_bold = register_fonts()
    for c in CLIENTS:
        pdf_p = OUT_DIR / f"{c['file']}.pdf"
        docx_p = OUT_DIR / f"{c['file']}.docx"
        build_pdf(c, pdf_p, fn_reg, fn_bold)
        build_docx(c, docx_p)
        print(f"OK: {c['file']} -> PDF {pdf_p.stat().st_size:,}B | DOCX {docx_p.stat().st_size:,}B")


if __name__ == "__main__":
    main()
