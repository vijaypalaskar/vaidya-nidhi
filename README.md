# Vaidya Nidhi — Multi-Tenant Hospital OS

A Dockerized, offline-first, multi-tenant healthcare SaaS platform modeled on the architecture and engineering conventions of [kasliwal-poorva](https://github.com/vijaypalaskar/kasliwal-poorva) — ready for development and live hospital demos in **Chhatrapati Sambhajinagar** (seeded with **Endoworld Hospital** and **Khandagle Hospital & Maternity**).

> **Current live baseline (`v22` — Editable Plan Catalog Defaults, Synced 1-Click Onboarding, Clean Hospital/Admin Headers, 5 Separate Client Quotations & Synced Mobile Apps):** **103+ PostgreSQL tables** (migrations `v1`–`v21`, **`strict_rls: true`** via `vaidya_app` `NOBYPASSRLS`) · **8 demo tenants & 36+ pre-seeded logins** (**SaaS**, **One-Time + Annual AMC**, **Lease / Rent**) · **Editable global One-Time/AMC/Lease/Deposit defaults in `saas_plans`** · **1-Click Onboarding auto-syncing `saas_subscriptions` + `tenant_settings`** · **Clean real-world hospital/admin names w/ subtle license pill badge** · **Code Red Fire Safety Alarm + Onboarding Guide (web & mobile)** · **Flutter Mobile Apps (`5/5` tests PASS)** · **5 Separate Branded Client Quotations (`client-docs/quotations/`) + 17-slide PPTX + CSN Prospects Playbook** · **7/7 Go test packages PASS**.

For full architecture diagrams, RLS schema tables, RBAC matrix, API contracts, hybrid AI BYOK strategy, specialty pack specs, and remaining production-hardening items, see the master engineering reference: **[developer_technical_documentation_vaidya_nidhi.md](developer_technical_documentation_vaidya_nidhi.md)**.

## Tech Stack

| Layer | Technology |
|---|---|
| **Backend API** | Go `1.26` stdlib `net/http` modular monolith (`pgx/v5`, `bcrypt`, zero-dep RESP2 Redis client, pure-Go PDF 1.4, OpenAPI 3.0; deployed on `gcr.io/distroless/static-debian12:nonroot`) |
| **Database** | PostgreSQL `17-alpine` with **true non-superuser Row-Level Security (`vaidya_app`, `NOBYPASSRLS`, `NULLIF`-safe `app.tenant_id` policies)** across migrations `v1`–`v20` (`strict_rls: true`) |
| **Real-Time / Queues** | Redis `7-alpine` (atomic OPD token counters, pub/sub queue events) |
| **RIS-PACS / DICOM** | Orthanc DICOMWeb + OHIF viewer (`orthancteam/orthanc:latest`) |
| **Document Storage** | Private `/app/uploads` vault (`server/files/handler.go`) — max 10 MB PDF/JPEG/PNG with magic-byte sniffing & RLS metadata |
| **Web Portal (PWA)** | React `19.2` + Vite `7.2` (`React.lazy()`, **2,299 modules**, **clean History API URLs — no `#`**), Light/Dark theme, `en`/`mr`/`hi` i18n, **Offline-First IndexedDB delta sync**, **`Ctrl+K` Command Palette**, **SSE live stream**, **global pulsing `Code Red` Fire Alarm banner**, role-scoped dashboards & `.xlsx`/`.pdf` exports, **Plans & 3-Model Licensing Comparison**, **Onboarding Guide**, **Adaptive Tenant Settings**, **Pure SaaS SuperAdmin Console**, 2-line booking & report portal widgets |
| **Mobile Apps (3 Flavors)** | Single Flutter project (`mobile/vaidya_nidhi_app/`) with 3 entrypoints: `main_consumer.dart`, `main_doctor.dart`, `main_field_ops.dart` |
| **Integrations** | **FCM HTTP v1** (live), **Razorpay Route** (split settlements + HMAC-SHA256 webhooks), **WhatsApp Cloud API Bot** (outbound sender + webhook parser), **Gemini / OpenAI** hybrid AI (encrypted per-tenant `provider_settings` + `ai_usage_logs` quota meter & Test Connection), Tally Prime XML & Zoho Books CSV |

## Quick Start (Full Stack via Docker Compose)

```powershell
Copy-Item .env.example .env
# Fill in strong passwords / optional API keys in .env
docker compose up -d --build
```

Seed the **Super-Admin** and **Endoworld / Khandagle** demo hospitals (patients, OPD queue, IPD admission, OT schedule, LIS order, pharmacy batches, TPA invoice, double-entry ledger, canteen orders, vendor contracts, compliance records):

```powershell
Get-Content .\setup.sql | docker compose exec -T db psql -U vaidya -d vaidyanidhi -v ON_ERROR_STOP=1
```

### Live Local Service URLs
*(Configured on dedicated ports so `kasliwal-poorva` stays untouched on `8080`/`8081`/`5432`/`8082`.)*

| Service | URL |
|---|---|
| **Hospital Web PWA** | `http://localhost:8090` |
| **Go API** | `http://localhost:8091` (`GET /api/healthz?details=1`) |
| **Offline OpenAPI 3.0 Docs** | `http://localhost:8091/api/docs` |
| **2-Line Booking Widget JS** | `http://localhost:8090/widgets/vaidya-widget.js` |
| **Orthanc DICOM / OHIF Viewer** | `http://localhost:8042/ui/app/` |
| **PostgreSQL 17** | `127.0.0.1:5433` (`vaidya` / `vaidyanidhi`) |
| **Redis 7** | `127.0.0.1:6379` |
| **Optional Adminer DB UI** | `docker compose --profile dev up -d adminer` → `http://localhost:8092` |
| **Optional Daily Backup Sidecar** | `docker compose --profile backup up -d backup` |

### Demo Accounts (`setup.sql` + migrations `v17`–`v20`, password: `Vaidya@2026`)

8 seeded tenants (**36+ logins**), accessible from the **Plans & Licensing** and department quick-login tabs on the login screen:

| Category / Licensing Model | Tenant Slug | Username | Role / Notes |
|---|---|---|---|
| **Enterprise SaaS (Hospital)** | `endoworld` | `endo.admin` | `HospitalAdmin` · All 18 Specialty Packs |
| **Pro SaaS (Hospital)** | `apexcare` | `apex.admin` | `HospitalAdmin` · 10 Specialty Packs |
| **Starter SaaS (Hospital)** | `khandagle` | `khandagle.admin` | `HospitalAdmin` · 3 Specialty Packs cap |
| **Pharmacy SaaS** | `medstore` | `medstore.admin` | `Pharmacist` · `PharmacyPro` (`₹4,999/mo`) |
| **One-Time + AMC (Hospital)** | `siddharth` | `siddharth.admin` | `HospitalAdmin` · `₹3,50,000` + `₹45,000/yr` AMC |
| **One-Time + AMC (Medical)** | `caremed` | `caremed.admin` | `Pharmacist` · `₹75,000` + `₹12,000/yr` AMC |
| **Lease / Rent (Hospital)** | `citylife` | `citylife.admin` | `HospitalAdmin` · `₹18,000/mo` + `₹50,000` dep |
| **Lease / Rent (Pharmacy)** | `leasemed` | `leasemed.admin` | `Pharmacist` · `₹3,500/mo` + `₹10,000` dep |
| **Pure SaaS Platform Owner** | `platform` | `super.admin` | `SuperAdmin` · Pure SaaS sidebar + `Login As` |
| **Clinical / Ops (Endoworld)** | `endoworld` | `dr.deshmukh`, `rmo.ewh`, `nurse.ewh`, `lab.ewh`, `pharma.ewh`, `canteen.ewh`, `hr.ewh`, `frontdesk.ewh`, `billing.ewh`, `guard.ewh`, `hk.ewh`, `phleb.ewh`, `amb.ewh`, `gp.ewh`, `patient.demo` | Full department-wise & mobile demo logins |

## Web Portal Modules (16 Tabs)
- **Core Hospital:** Overview, **OPD & Smart Queue** (1-screen reg, instant UHID, ABHA input, Waiting-Room TV Queue Mode), **Doctor 3-Col EMR** (MR/HI/EN AI voice notes → SOAP, Patient Past-Visit Timeline, keyboard e-Rx builder, live Rx PDF), **IPD & Bed Map** (floor/bed status tiles, **Admit & 5-Dept Discharge Checklists locking Gate-Pass**, **Nursing Vitals / Fluid I/O / MAR**, AI discharge summary + Housekeeping FCM alert), **OT, ICU & LIS/PACS** (OT/CSSD, interactive **WHO Surgical Safety Checklist**, ICU ventilator logs, diagnostics + Orthanc viewer), **Pharmacy & Store** (FIFO batches, **FIFO Dispense POS**, Ward Indent issue, Schedule X Narcotics register, PO Approve/Receive GRN).
- **Finance, Governance & Operations:** **Billing, TPA & Tally** (invoices, manual Cash/UPI/Card receipts, **Razorpay Route** checkout & webhook reconciliation, immutable double-entry ledger, doctor payouts, live invoice PDF, Tally XML & Zoho CSV), **Canteen & Diet POS** (IPD diet sheet, Visitor POS, staff coupons, QR delivery confirm), **Assets, Helpdesk & Ops** (Biomedical Assets & AMC, Helpdesk/Patient Grievance Tickets, Circulars & Notices, Alert Channel Policies, Petty Cash Expense Vouchers w/ dual approval, Automated Reminders Queue), **Outsourced Vendors** (Security/Housekeeping/Canteen/Laundry/BMW contracts + shift shortfall penalty calc), **NABH & ABDM** (M1–M3, NHCX, PCPNDT Form F, MTP, AMC).
- **Licensing, Safety & Onboarding (`v19`–`v21`):**
  - **Plans & Upgrade (`/plans`):** Editable plan catalog (`Starter`, `Pro`, `Enterprise`, `PharmacyLite`, `PharmacyPro`), live usage meters, Razorpay/Sandbox checkout, **Free vs. Paid Specialty Pack requests**, and a side-by-side **Compare Licensing Models (`One-Time + AMC` vs `SaaS Subscription` vs `Lease / Rent`)** table.
  - **Adaptive Settings (`/settings`):** Automatically adapts to **Hospital Mode**, **Pharmacy Partner** (Drug License 20B/21B, GSTIN, near-expiry/low-stock alerts, Schedule H/H1 Rx toggle, home delivery), and **Lab Partner** (NABL, pathologist sign-off, delta auto-verify).
  - **Fire Safety Alarm — Code Red (`/fire_safety`):** Global pulsing red banner (SSE/Redis live + Web Audio chime), trigger/acknowledge/all-clear workflow, extinguisher/hydrant/exit refill register, mock evacuation drills, and R.A.C.E. / P.A.S.S. emergency guide — synced across web & mobile.
  - **Interactive Onboarding Guide (`/onboarding`):** Tailored **Hospital (9 steps)** and **Pharmacy (7 steps)** checklists with live DB auto-detection, manual `Mark Done / Pending` overrides, and jump buttons to each setup screen.
  - **Pure SaaS SuperAdmin Console (`/superadmin`):** Dedicated SaaS-only sidebar (`Hospitals & Licenses`, `Specialty Requests`, `Plans & Pricing`, `Upgrade Payments`, `Health & Broadcast`, `Users Across Tenants`, `Integrations & AI`, `Activity Audit Logs`), separated KPIs (`SaaS MRR`, `One-Time + AMC`, `Lease / Rent`), `Suspend/Activate`, platform broadcast notices, and 1-click **`Login As`** impersonation with a red return banner.
- **Platform, Vault & Integrations:** **Documents Vault** (`/app/uploads`, 10 MB PDF/JPG/PNG magic-byte verified), **Roles & Users** (**30+ Palash-aligned roles** scoped per hospital/unit + customizable **Role Permissions Matrix** + server-side privilege-escalation guard), **Integrations & AI** (AES-256-GCM encrypted per-tenant `provider_settings`, hybrid Platform vs. BYOK Gemini/OpenAI, **`ai_usage_logs` quota meter**, **⚡ Test Connection** button), **18 Specialty Packs**, and Palash/Legacy SQL migrator.

## 10 Deep Specialty Packs
Every vertical toggles per tenant and ships an interactive workspace saving to `/api/specialties/{pack}/records`:
1. **Dental & Maxillofacial** — 32-tooth Odontogram, multi-sitting RCT/ortho plan tracker, installment schedule, dental lab orders.
2. **Cardiology & Cath Lab** — NPPA stent barcode, 90-min Door-to-Balloon goal, structured **ECG / Echo / TMT / Holter** report templates.
3. **Pathology & Diagnostic Labs** — Delta auto-verification engine, Levey-Jennings QC SVG chart, B2B collection center portal, **multi-parameter trend-graph PDF**.
4. **Psychology & Psychiatry** — PIN-locked confidential note vault, **PHQ-9 / GAD-7 / MMSE** scorers, tele-counseling video link.
5. **Child Care, Pediatrics & NICU** — IAP growth curve SVG + micro-dosage calc, incubator/phototherapy flowsheet, **WhatsApp vaccine reminder trigger**.
6. **IVF, Fertility & Gynecology** — IUI/IVF/ICSI cycle calendar, follicular scan series, embryology grading grid, **cryo-tank mapping**, **ART Act 2021 PDF form**.
7. **Orthopedics & Physiotherapy** — Implant serial registry, multi-session physio package tracker, **joint ROM progress SVG chart**.
8. **Ophthalmology** — Full **OD/OS visual acuity & refraction matrix**, SRK/T IOL power calculator, optical shop order tracker.
9. **Oncology & Dialysis** — Mosteller BSA chemo calculator, **dialyzer reuse counter**, pre/post dialysis vitals log.
10. **Ayurveda & Panchakarma** — Prakriti assessment, multi-day therapy room/therapist calendar, direct **herbal pharmacy indent** link.

## 3 Flutter Mobile App Flavors

From `mobile/vaidya_nidhi_app/` (defaults to `http://10.0.2.2:8091` on Android emulators):

```powershell
flutter pub get
flutter analyze
flutter test
# 1. Consumer Platform App (Health Locker, QR Hospital Mode, ABHA PHR)
flutter run -t lib/main_consumer.dart --dart-define=API_BASE_URL=http://10.0.2.2:8091
# 2. Doctor Companion App (Live OPD queue, Ward voice notes, OT, Payouts)
flutter run -t lib/main_doctor.dart --dart-define=API_BASE_URL=http://10.0.2.2:8091
# 3. Hospital Field Ops App (Adaptive RBAC: Security / Housekeeping / Canteen / Phlebotomist + Offline Queue Sync)
flutter run -t lib/main_field_ops.dart --dart-define=API_BASE_URL=http://10.0.2.2:8091
```

## 2-Line Embeddable Website Widgets

Add to any hospital website (e.g. `https://endoworldhospital.com`):

```html
<!-- OPD Booking Widget -->
<script src="http://localhost:8090/widgets/vaidya-widget.js" data-hospital="endoworld" data-api="http://localhost:8091"></script>
<button data-vaidya-book>Book OPD Appointment</button>

<!-- Patient Report Portal Widget -->
<script src="http://localhost:8090/widgets/vaidya-report-widget.js" data-hospital="endoworld"></script>
<button data-vaidya-reports>Patient Report Portal</button>
```

## Client Proposal & Quotation Docs

Branded **StratEdge Algo** client deliverables (official logo + live UI screenshots, modeled on `kasliwal-poorva`):
- **`client-docs/quotations/`** — **5 separate client-tailored PDF + DOCX quotations** (`Endoworld Hospital`, `Khandagale Hospital`, `Sai Nursing Home`, `Medical Store`, `Pharmacy`), each comparing **One-Time + AMC**, **SaaS**, and **Lease / Rent**
- **`client-docs/generate_separate_quotations.py`** — Reproducible multi-client generator script (`reportlab` + `python-docx` + `DejaVuSans`)
- **`client-docs/CSN_Hospital_Prospects_Playbook.md` & `.csv`** — Chhatrapati Sambhajinagar hospital prospect list (Tier A/B/C) & walk-in HMIS discovery questions
- **`client-docs/Vaidya_Nidhi_Client_Proposal.pptx`** — **17-slide** widescreen 16:9 executive proposal deck (with real screenshots incl. **v20 Onboarding Guide & Adaptive Settings**, side-by-side **One-Time + AMC / SaaS / Lease** pricing, mobile parity & sign-off checklist)
- **`client-docs/Vaidya_Nidhi_Client_Quotation.pdf`** — 4-page print-ready A4 quotation (3 licensing models, Code Red Fire Safety, Onboarding Guide, executive hosting summary, Appendix A technical sizing, Appendix B 8-tenant/36+ login demo guide)
- **`client-docs/Vaidya_Nidhi_Client_Quotation.docx`** — Editable Word quotation matching the PDF
- **`client-docs/generate_client_docs.py`** — Reproducible generator script (`reportlab` + `python-pptx` + `python-docx`)

## Verification

```powershell
powershell -ExecutionPolicy Bypass -File scripts/smoke-e2e.ps1
```
Verified live (`v21`): **`go vet ./...` clean**, **7/7 Go test packages PASS**, **`vite build` 2,299 modules (0 errors)**, **`flutter analyze` 0 errors / 0 warnings**, **`flutter test` 5/5 PASS**, **`strict_rls: true`**, `database: ok`, `redis: ok`, `orthanc: true`, `fcm: true`, live API E2E across all **8 tenants / 3 licensing models / Fire Safety Alarm / Onboarding Guide / Tenant Config / Impersonation**, and live browser E2E (**0 JS console errors**, clean URLs with no `#`).
