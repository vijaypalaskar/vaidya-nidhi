# Vaidya Nidhi — The All-in-One Hospital & Pharmacy Platform

> *Run OPD, IPD, OT, Lab, Pharmacy, Canteen, Payroll & Fire Safety on one offline-ready platform — with 3 native mobile apps and Marathi/Hindi/English AI.*

[![CI](https://github.com/vijaypalaskar/vaidya-nidhi/actions/workflows/ci.yml/badge.svg)](https://github.com/vijaypalaskar/vaidya-nidhi/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Backend-Go_1.26-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL_17_RLS-336791?logo=postgresql&logoColor=white)
![React](https://img.shields.io/badge/Web-React_19_PWA-0F766E?logo=react&logoColor=white)
![Flutter](https://img.shields.io/badge/Mobile-Flutter_3_Apps-02569B?logo=flutter&logoColor=white)

Built for modern Indian hospitals, nursing homes, diagnostic labs, and medical stores — shipping with **30+ role-scoped desktop workspaces**, **18 clinical specialty packs**, **3 native Flutter mobile apps**, **formula-driven multi-unit payroll**, **Code Red fire safety compliance**, and **3 flexible licensing models** (One-Time + AMC, SaaS, Lease / Rent).

> **Quick Links:** [Architecture & Technical Docs](developer_technical_documentation_vaidya_nidhi.md) · [Live Demo Accounts](#demo-accounts) · [3 Flutter Mobile Apps](#mobile-apps-flutter) · [Client Quotations & Proposal](#client-deliverables) · [Verification & CI](#verification--ci)

---

## Why Vaidya Nidhi

- **Offline-First Edge Resilience:** Reception, OPD, billing, and Field Ops continue running during internet drops via IndexedDB (`Web`) and encrypted secure storage (`Flutter`) with background delta sync.
- **True Database-Level Tenant Isolation:** PostgreSQL 17 Row-Level Security enforced by a dedicated non-superuser runtime role (`vaidya_app`, `NOBYPASSRLS`, `strict_rls: true`).
- **3 Built-In Licensing Models:** Manage **One-Time Perpetual + Annual AMC**, **Monthly/Annual SaaS Subscriptions**, and **Lease / Rent** agreements across hospitals and standalone pharmacies from one editable catalog.
- **Role-Focused Software, Not Cluttered Menus:** Every department — Doctors, Nurses, Pharmacy, Canteen, Pathology, HR, Billing, Security, Housekeeping, Ambulance, MRD, Biomedical, Patients, and SaaS SuperAdmin — gets its own dedicated workspace.
- **Hospital Safety & Guided Go-Live:** Built-in **Code Red Fire Safety Alarm** (global pulsing alert banner, equipment refill tracker, mock evacuation drills) and an auto-detected **Onboarding Guide** tailored to Hospital vs. Pharmacy mode.
- **India-Ready Compliance:** ABDM (M1/M2/M3 & NHCX), HL7 FHIR R4 export, NABH Audit Dossier PDF, MJPJAY/TPA claims, Schedule H/H1/X narcotics register, PCPNDT/ART Act 2021 forms, Tally Prime XML & Zoho Books CSV.

---

## Platform Modules

| Domain | Key Capabilities |
|---|---|
| **Clinical Core (OPD, IPD, OT, ICU)** | 1-screen OPD registration & UHID, ABHA Scan & Share, TV Queue casting, 3-column Doctor EMR (MR/HI/EN AI voice → SOAP), Patient 360° drawer, ICD-10/11 & SNOMED-CT lookup, 16-rule CDSS, visual Bed Map, Admit & 5-Dept Discharge Checklists locking Gate-Pass, Nursing Vitals/MAR, WHO OT Checklist, ICU ventilator logs |
| **Diagnostics & Imaging** | Barcode LIS sample tracking, standalone TCP/HL7/ASTM analyzer bridge (`tools/analyzer-bridge/`), delta auto-verification, Levey-Jennings QC & trend-graph PDF, Orthanc DICOMWeb / OHIF viewer |
| **18 Built-In Specialty Packs** | Dental (32-tooth Odontogram & RCT plans), Cardiology (Cath Lab stent & ECG/Echo/TMT), Pathology (B2B portal & trend PDF), Psychiatry (PIN vault, PHQ-9/GAD-7/MMSE), Pediatrics/NICU (IAP growth & WA vaccine alerts), IVF/Gynec (cryo-tank & ART Act PDF), Ortho/Physio (ROM chart), Ophthalmology (OD/OS & IOL calc), Oncology/Dialysis, Ayurveda/Panchakarma, Neurology/Stroke, Maternity, Dermatology, ENT, Gastroenterology, Pulmonology, Urology & more |
| **Pharmacy, Stores & Canteen** | FIFO batch/expiry tracking, fast POS (`80mm`/`58mm`/`A4`), Rx upload & order CRUD, Short-Book reorder, GRN/POs, sub-store transfers, Schedule H/H1/X narcotics, IPD diet sheets (Diabetic/Renal/Soft/NPO), visitor POS, grocery stock & wastage P&L |
| **Billing, TPA & Tally** | Immutable double-entry ledger, split billing, doctor payout engine, MJPJAY/TPA claim pipeline, Razorpay Route split settlements, GST invoices, Tally Prime XML, Zoho Books CSV & multi-sheet `.xlsx` exports |
| **HR, Biometric & Payroll** | **Separate or Combined** payroll across Hospital, Canteen, Pharmacy & Pathology; PF/ESIC/PT/TDS 194J formulas; eSSL/ZKTeco ADMS biometric push & CSV import; monthly grid (1–31), shift roster, holidays, advances, F&F, salary slip PDFs & staff `My Space` |
| **Safety, Ops Plus & Onboarding** | **Code Red Fire Safety Alarm** (live web & mobile banner, extinguishers/hydrants/exits, mock drills), **Interactive Onboarding Guide** (9 Hospital / 7 Pharmacy steps), **Adaptive Settings** (`/settings`), MGPS/O₂, Mortuary, HAI, On-Call Roster, Porters, RFQs, Statutory Licenses, SBAR, CRM, Charity & Ambulance Fleet |
| **Pure SaaS Control Plane** | Dedicated SuperAdmin-only sidebar (`/superadmin`), **editable `saas_plans` catalog defaults** (SaaS / One-Time / AMC / Lease / Deposit), **1-Click Hospital/Store Onboarding** auto-syncing plans & settings, Free/Paid Specialty Pack requests, platform broadcasts, `Suspend/Activate`, Palash/Legacy CSV/SQL migrator & 1-click **`Login As`** impersonation |

---

## Licensing Models & Catalog Defaults

All defaults are editable live under **SuperAdmin → Plans & Pricing** (`/superadmin/plans`) and automatically pre-fill **1-Click Onboarding** & **Manage Plan**:

| Plan Key | Category | SaaS Monthly | SaaS Annual | One-Time Fee | Annual AMC | Lease Monthly | Security Deposit |
|---|---|---|---|---|---|---|---|
| `Starter` | Hospital | ₹7,500 | ₹75,000 | ₹1,50,000 | ₹22,000 | ₹9,500 | ₹25,000 |
| `Pro` | Hospital | ₹14,500 | ₹1,45,000 | ₹2,50,000 | ₹36,000 | ₹18,000 | ₹50,000 |
| `Enterprise` | Hospital | ₹25,000 | ₹2,50,000 | ₹3,50,000 | ₹48,000 | ₹28,000 | ₹75,000 |
| `PharmacyLite` | Pharmacy | ₹2,999 | ₹29,990 | ₹45,000 | ₹8,000 | ₹3,500 | ₹10,000 |
| `PharmacyPro` | Pharmacy | ₹4,999 | ₹49,990 | ₹75,000 | ₹12,000 | ₹6,000 | ₹18,000 |

*(All prices exclude GST and third-party usage actuals.)*

---

## Tech Stack

| Layer | Technology |
|---|---|
| **Backend API** | Go `1.26` stdlib `net/http` modular monolith (`pgx/v5`, `bcrypt`, `excelize/v2`, zero-dep RESP2 Redis client, pure-Go PDF 1.4, OpenAPI 3.0; `distroless/static-debian12:nonroot` container) |
| **Database** | PostgreSQL `17-alpine` — migrations `v1`–`v21`, **true non-superuser RLS** (`vaidya_app`, `NOBYPASSRLS`, `NULLIF`-safe policies, `strict_rls: true`) |
| **Real-Time & Imaging** | Redis `7-alpine` (atomic OPD token counters, pub/sub SSE events) · Orthanc DICOMWeb + OHIF viewer |
| **Web Portal (PWA)** | React `19.2` + Vite `7.2` (`React.lazy()`, **2,299 modules**, **clean History API URLs — no `#`**), `lucide-react`, `recharts`, Light/Dark theme, `en`/`mr`/`hi` i18n, IndexedDB offline sync, `Ctrl+K` Command Palette |
| **Mobile Apps (3 Flavors)** | Single Flutter codebase (`mobile/vaidya_nidhi_app/`): **Consumer**, **Doctor Companion**, and **Role-Adaptive Field Ops** (Material 3, Light/Dark, `mobile_scanner`, `speech_to_text`, `razorpay_flutter`, FCM) |
| **Integrations** | FCM HTTP v1 · Razorpay Route split settlements · WhatsApp Cloud API · Hybrid Gemini / OpenAI AI (BYOK + platform fallback + `ai_usage_logs` quota meter) · Tally Prime XML & Zoho Books CSV |

---

## Quick Start (Docker Compose)

```powershell
Copy-Item .env.example .env
# Review passwords & optional API keys in .env
docker compose up -d --build
```

Seed the demo tenants and sample clinical/operations data:

```powershell
Get-Content .\setup.sql | docker compose exec -T db psql -U vaidya -d vaidyanidhi -v ON_ERROR_STOP=1
```

### Local Service Ports

| Service | URL |
|---|---|
| **Hospital Web PWA** | `http://localhost:8090` |
| **Go API** | `http://localhost:8091` (`GET /api/healthz?details=1`) |
| **Interactive OpenAPI 3.0 Docs** | `http://localhost:8091/api/docs` |
| **Embeddable Booking Widget** | `http://localhost:8090/widgets/vaidya-widget.js` |
| **Orthanc DICOM / OHIF Viewer** | `http://localhost:8042/ui/app/` |
| **PostgreSQL 17** | `127.0.0.1:5433` (`vaidya` / `vaidyanidhi`) |
| **Redis 7** | `127.0.0.1:6379` |
| **Adminer DB UI (optional)** | `docker compose --profile dev up -d adminer` → `http://localhost:8092` |
| **Daily Backup Sidecar (optional)** | `docker compose --profile backup up -d backup` |

---

## Demo Accounts

**8 seeded tenants · 37 logins** (default demo password: **`Vaidya@2026`**) — also accessible in 1 click via the searchable **Plans & Licensing** and department tabs on the login screen:

| Scenario / Model | Tenant Slug | Username | Role / Plan |
|---|---|---|---|
| **Enterprise SaaS (Hospital)** | `endoworld` | `endo.admin` | `HospitalAdmin` · All 18 Specialty Packs |
| **Pro SaaS (Hospital)** | `apexcare` | `apex.admin` | `HospitalAdmin` · 10 Specialty Packs |
| **Starter SaaS (Hospital)** | `khandagle` | `khandagle.admin` | `HospitalAdmin` · 3 Specialty Packs cap |
| **Pharmacy SaaS** | `medstore` | `medstore.admin` | `Pharmacist` · `PharmacyPro` |
| **One-Time + AMC (Hospital)** | `siddharth` | `siddharth.admin` | `HospitalAdmin` · `Enterprise` |
| **One-Time + AMC (Medical)** | `caremed` | `caremed.admin` | `Pharmacist` · `PharmacyPro` |
| **Lease / Rent (Hospital)** | `citylife` | `citylife.admin` | `HospitalAdmin` · `Pro` |
| **Lease / Rent (Pharmacy)** | `leasemed` | `leasemed.admin` | `Pharmacist` · `PharmacyLite` |
| **Pure SaaS Platform Owner** | `platform` | `super.admin` | `SuperAdmin` · Cross-tenant + `Login As` |
| **Clinical, Ops & Patient** | `endoworld` | `dr.deshmukh`, `rmo.ewh`, `anesth.ewh`, `nurse.ewh`, `matron.ewh`, `lab.ewh`, `radio.ewh`, `pharma.ewh`, `store.ewh`, `canteen.ewh`, `diet.ewh`, `frontdesk.ewh`, `billing.ewh`, `cashier.ewh`, `tpa.ewh`, `hr.ewh`, `acct.ewh`, `mrd.ewh`, `biomed.ewh`, `guard.ewh`, `hk.ewh`, `phleb.ewh`, `amb.ewh`, `gp.ewh`, `patient.demo`, `family.demo` | Full department-wise & mobile logins |

---

## Mobile Apps (Flutter)

From `mobile/vaidya_nidhi_app/` (defaults to `http://10.0.2.2:8091` on Android emulators; `INTERNET`, `CAMERA`, `RECORD_AUDIO`, and `POST_NOTIFICATIONS` configured in `AndroidManifest.xml`, with cleartext traffic enabled in **debug only**):

```powershell
flutter pub get
flutter analyze --no-fatal-infos
flutter test

# 1. Consumer App (Health Locker, OPD Booking, QR Hospital Mode, ABHA & Care)
flutter run -t lib/main_consumer.dart --dart-define=API_BASE_URL=http://10.0.2.2:8091

# 2. Doctor Companion (Patient 360°, MR/HI/EN Voice SOAP, Labs, Code Red, My Space)
flutter run -t lib/main_doctor.dart --dart-define=API_BASE_URL=http://10.0.2.2:8091

# 3. Hospital Field Ops (Adaptive RBAC, Live QR Scanner, Porters, Code Violet SOS, Code Red, My Space)
flutter run -t lib/main_field_ops.dart --dart-define=API_BASE_URL=http://10.0.2.2:8091
```

---

## 2-Line Embeddable Website Widgets

```html
<!-- OPD Appointment Booking Widget -->
<script src="http://localhost:8090/widgets/vaidya-widget.js" data-hospital="endoworld" data-api="http://localhost:8091"></script>
<button data-vaidya-book>Book OPD Appointment</button>

<!-- Patient Report Portal Widget -->
<script src="http://localhost:8090/widgets/vaidya-report-widget.js" data-hospital="endoworld"></script>
<button data-vaidya-reports>Patient Report Portal</button>
```

---

## Client Deliverables

Branded **StratEdge Algo** sales & proposal pack inside `client-docs/`:
- **`client-docs/quotations/`** — **5 separate client-tailored 2-page PDF + editable DOCX quotations** (`Endoworld Hospital`, `Khandagale Hospital`, `Sai Nursing Home`, `Medical Store`, `Pharmacy`) comparing **One-Time + AMC**, **SaaS**, and **Lease / Rent**
- **`client-docs/Vaidya_Nidhi_Client_Proposal.pptx`** — **17-slide** widescreen 16:9 proposal deck with live UI screenshots & 3-model pricing
- **`client-docs/Vaidya_Nidhi_Client_Quotation.pdf` / `.docx`** — Master 4-page executive quotation (hosting summary, Appendix A technical sizing, Appendix B live demo guide)
- **`client-docs/CSN_Hospital_Prospects_Playbook.md` & `.csv`** — Chhatrapati Sambhajinagar prospect list & walk-in HMIS discovery playbook
- **`client-docs/generate_client_docs.py` & `generate_separate_quotations.py`** — Reproducible generators (`reportlab` + `python-docx` + `python-pptx` + `DejaVuSans`)

---

## Verification & CI

```powershell
powershell -ExecutionPolicy Bypass -File scripts/smoke-e2e.ps1
```

- **GitHub Actions CI (`main` @ `1c55806`):** **PASS** across all 3 jobs (`Go API`, `React PWA`, `Flutter Mobile`) — run [`52277533914`](https://github.com/vijaypalaskar/vaidya-nidhi/actions/runs/52277533914).
- **Backend:** `go vet ./...` clean · **7/7 Go test packages PASS** · `strict_rls: true`.
- **Web & API E2E:** **14/14 smoke checks** · **194/194 API matrix checks** (all 37 logins, positive/negative/edge, RBAC, privesc, RLS, `.xlsx`/`%PDF`, vault magic-byte check) · **200/200 shared-NAT cookie burst (0 `429`s)** · **0 JS console errors**.
- **Mobile E2E:** `flutter analyze` **0 errors / 0 warnings** · **5/5 widget tests PASS** · **95/95 live mobile API checks** · **3/3 debug APKs verified live on Android 17 (`emulator-5554`)** incl. `SaaS`, `One-Time + AMC`, `Lease / Rent`, `Code Red`, and live `Plan Catalog` sheet (**0 logcat errors**).

---

## Engineering Reference

See **[developer_technical_documentation_vaidya_nidhi.md](developer_technical_documentation_vaidya_nidhi.md)** for full Mermaid architecture diagrams, migrations `v1`–`v21`, RLS isolation design, RBAC matrix, complete API inventory, hybrid AI BYOK strategy, security controls, and the production go-live checklist.
