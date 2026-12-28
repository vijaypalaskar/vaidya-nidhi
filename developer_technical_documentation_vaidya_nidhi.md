# Vaidya Nidhi — Developer Technical Documentation

**Version:** 2.1 (`v19`–`v21`: 3 Licensing Models, Code Red Fire Safety, Onboarding Guide, Pure SaaS SuperAdmin, Synced Mobile UI & Branded Client Docs)  
**Last Updated:** 2026-12-28  
**Reference Architecture:** [kasliwal-poorva](https://github.com/vijaypalaskar/kasliwal-poorva)  
**Demo Region:** Chhatrapati Sambhajinagar, Maharashtra (`endoworld`, `khandagle`, `apexcare`, `medstore`, `siddharth`, `caremed`, `citylife`, `leasemed`)

---

## 1. System Architecture

Vaidya Nidhi is a single modular Go monolith backed by PostgreSQL 17 with Row-Level Security (RLS), Redis 7 for real-time token queues/pub-sub, Orthanc for DICOMWeb/OHIF medical imaging, private local `/app/uploads` document storage, an offline-first React 19 PWA, an embeddable 2-line JS booking widget, and a single Flutter mobile codebase with 3 flavor entrypoints.

```mermaid
flowchart LR
    Web["React 19 PWA (Nginx :8090)\nIndexedDB Offline Sync"] --> API["Go 1.26 API (:8091)\nnet/http + pgx/v5"]
    Widget["2-Line Hospital Website Widget\n/widgets/vaidya-widget.js"] --> API
    Consumer["Flutter: main_consumer.dart"] --> API
    Doctor["Flutter: main_doctor.dart"] --> API
    FieldOps["Flutter: main_field_ops.dart\nOfflineOpsQueue"] --> API
    WA["WhatsApp Cloud Webhook"] --> API
    RZP["Razorpay Route Webhook"] --> API

    API --> PG["PostgreSQL 17 (:5433)\n35 Tables / 33 RLS Policies"]
    API --> Redis["Redis 7 (:6379)\nAtomic Queue + Pub/Sub"]
    API --> Orthanc["Orthanc DICOM (:8042)\nDICOMWeb + OHIF Viewer"]
    API --> Uploads["/app/uploads Vault\n10 MB PDF/JPG/PNG"]
    API --> FCM["FCM HTTP v1\n(firebase-service-account.json)"]
    API --> LLM["Gemini / OpenAI\nHybrid Platform + BYOK"]
```

---

## 2. Repository Structure & File Inventory

Total: **98 files** (`29` Go files, `31` Frontend `src/` files, `10` Flutter `lib/` files, infra/docs/scripts).

```text
vaidya-nidhi/
├── .env.example                    # Template env vars (never commit .env or firebase JSON)
├── .gitignore                      # Blocks .env, firebase-service-account.json, keystores, builds
├── .github/workflows/ci.yml        # CI: Go vet/test, Frontend lint/test/build, Flutter analyze/test
├── docker-compose.yml              # api, frontend, db, redis, orthanc (+ dev:adminer, backup profiles)
├── setup.sql                       # Idempotent SuperAdmin + Endoworld/Khandagle demo seed
├── scripts/smoke-e2e.ps1           # 14-check HTTP, OpenAPI, RBAC, and security-header smoke test
├── server/
│   ├── main.go                     # Entrypoint -> admin.Run()
│   ├── Dockerfile                  # golang:1.27-alpine -> distroless static-debian12:nonroot
│   ├── admin/                      # Server bootstrap, middleware (CORS, slog, rate limit), migrations v1–v6
│   ├── platform/                   # Shared App struct, HTTP/CSV helpers, WithTenantTx (RLS), RESP2 Redis client
│   ├── auth/                       # Multi-tenant bcrypt login, cookie+Bearer, 30d refresh tokens, OTP, 17-role RBAC
│   ├── tenants/                    # SuperAdmin onboarding, specialty toggles, public widget APIs, migrator hook
│   ├── clinical/                   # Dashboard KPIs, Patients/UHID, OPD/Queue, IPD/Wards/Beds, OT/ICU, LIS/RIS/Orthanc, delta sync
│   ├── pharmacy/                   # FIFO batches/expiry, ward indents, Schedule X narcotics register, POs
│   ├── finance/                    # Invoices, manual receipts, Razorpay Route orders/webhooks, immutable ledger, payouts, Tally/Zoho
│   ├── operations/                 # Canteen/dietary POS & QR confirm, outsourced vendor contracts & penalties, NABH/ABDM/PCPNDT
│   ├── specialties/                # 10 pack catalog, record CRUD, Pathology trend PDF, IVF ART Act PDF, Pediatrics WA reminder
│   ├── files/                      # Private /app/uploads 10 MB PDF/JPEG/PNG vault with magic-byte sniffing
│   ├── settings/                   # Per-tenant encrypted provider_settings CRUD
│   ├── notifications/              # FCM HTTP v1 sender, WhatsApp Bot webhook parser
│   │   └── providers/              # AES-256-GCM encryption + Meta WhatsApp Cloud outbound sender
│   ├── ai/                         # Hybrid Gemini/OpenAI scribe, discharge summaries, ai_usage_logs, test-connection
│   ├── pdf/                        # Pure-Go PDF 1.4 engine (invoice, Rx, discharge, sample PDFs)
│   ├── mobile/                     # Consumer locker, Doctor summary, Field Ops tasks/events/Code Violet SOS
│   └── docs/                       # Embedded OpenAPI 3.0 YAML + offline HTML viewer (/api/docs)
├── frontend/
│   ├── Dockerfile, nginx.conf      # node:24-alpine -> nginx:1.27-alpine (CSP, Razorpay allowlist, /api/ proxy)
│   ├── public/                     # manifest.webmanifest, sw.js, widgets/vaidya-widget.js
│   └── src/
│       ├── App.jsx, main.jsx       # Auth, navigation across 14 tabs, online/offline sync listener, i18n, theme
│       ├── styles.css, styles_ext.css  # Clinical Slate & Teal design system (Light/Dark + Devanagari)
│       ├── components/ui.jsx       # KPI, StatusBadge, Modal, Tabs, Field
│       ├── lib/                    # api.js, i18n.js (en/mr/hi), offlineSync.js (IndexedDB delta queue)
│       └── features/               # opd, doctor, ipd, otlis, pharmacy, billing, canteen, vendors, compliance,
│                                   # documents, settings (IntegrationsPage), superadmin, specialties/packs (10 files)
└── mobile/vaidya_nidhi_app/
    ├── pubspec.yaml                # Flutter packages (http, secure_storage, FCM, razorpay, scanner, STT)
    ├── lib/core/                   # api_client.dart, app_theme.dart, offline_queue.dart, shared_login.dart,
    │                               # voice_service.dart, payment_service.dart
    └── lib/                        # main.dart, main_consumer.dart, main_doctor.dart, main_field_ops.dart
```

---

## 3. Database Schema & Row-Level Security (PostgreSQL 17)

Migrations run automatically and transactionally on API startup, recorded in `schema_migrations`.

| Version | Migration Name | Tables Created |
|---|---|---|
| `v1` | `multi_tenant_core_and_auth` | `tenants`, `tenant_specialties`, `user_accounts`, `auth_sessions`, `refresh_tokens`, `otp_challenges`, `provider_settings`, `mobile_devices`, `activity_log` |
| `v2` | `clinical_opd_ipd_ot_icu_lis_ris` | `patients`, `opd_visits`, `wards`, `beds`, `ipd_admissions`, `ot_schedules`, `icu_logs`, `diagnostic_orders` |
| `v3` | `pharmacy_finance_tpa_route_ledger` | `pharmacy_batches`, `pharmacy_indents`, `narcotics_register`, `purchase_orders`, `invoices`, `ledger_entries`, `razorpay_orders` |
| `v4` | `canteen_vendors_compliance_fieldops_specialties` | `canteen_orders`, `outsourced_contracts`, `contractor_attendance`, `compliance_records`, `field_ops_events`, `specialty_records`, `health_locker_items`, `sync_mutations`, `uploaded_documents` |
| `v5` | `enable_postgresql_row_level_security` | Enables RLS policy `tenant_isolation` across all 32 tenant-scoped tables from `v1`–`v4` |
| `v6` | `ai_usage_logs_and_rls` | `ai_usage_logs` + RLS policy `tenant_isolation` |
| `v7` | `phase2_roles_checklists_ops_partner_mode` | `role_permissions`, `nursing_vitals`, `mar_entries`, `biomedical_assets`, `helpdesk_tickets`, `hospital_notices`, `alert_policies`, `expense_vouchers`, `reminder_schedules` + RLS; `tenants.tenant_type`/`parent_tenant_id`/`drug_license_no`; 30-role `user_accounts` CHECK; `otp_challenges.attempts`; `ipd_admissions.admit_checklist`/`discharge_checklist`; `ot_schedules.who_checklist` |
| `v8` | `non_superuser_vaidya_app_role` | Creates dedicated `vaidya_app` (`NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE`) runtime role and grants table/sequence/default privileges |
| `v9` | `safe_rls_nullif_policies` | Replaces all `tenant_isolation` policies with `NULLIF(current_setting('app.tenant_id', true), '')::uuid` so pooled non-superuser connections never hit `SQLSTATE 22P02` |
| `v10` | `phase3_claims_care_items` | Split-bill & MJPJAY/TPA claim pipeline columns on `invoices` (`patient_share_paise`, `payer_share_paise`, `claim_stage`, `preauth_no`, `claim_notes`); `consumer_care_items` (live Vaccine/Pill/ABHA trackers) + RLS |
| `v11` | `phase4_canteen_pharmacy_orders` | `canteen_menu_items`, `canteen_inventory`, `canteen_purchases`, `canteen_staff`, `pharmacy_orders` (CRUD + linked Rx upload) + RLS |
| `v12` | `wave1_doctor_pharmacy_pro` | 20 tables covering **all 4 Palash Parity waves**: `doctor_schedules`, `rx_templates`, `cross_consult_requests`, `ipd_progress_notes`, `pharmacy_grn`, `pharmacy_returns`, `pharmacy_stock_transfers`, `canteen_recipes`, `blood_donors`, `blood_inventory`, `blood_issues`, `emergency_cases`, `cssd_cycles`, `store_items`, `store_movements`, `staff_leaves`, `payroll_runs`, `cash_shifts`, `patient_deposits`, `consent_records` + RLS & `vaidya_app` grants |
| `v13` | `hr_payroll_multipage_all_enhancements` | `hr_payroll_settings` (Separate vs. Combined flags + global statutory rules), `staff_employees` (32 Endoworld staff seeded, bank/IFSC/PAN/UAN + statutory overrides + `canteen_staff_id` auto-sync), `staff_attendance` (double-shift 16h, late marks, night duty, lock), `biometric_punches` (eSSL/ZKTeco/BioMax ADMS push + CSV), `staff_advances_loans`, `employee_documents`, `ff_settlements`, extended `payroll_runs` (TDS 194J, advances, bonus, lock/unlock audit, slip share timestamp) + `NULLIF`-safe RLS & `vaidya_app` grants |
| `v14` | `subroles_history_roster_holidays_revisions_wastage_shortbook_audit` | `sub_role` on `user_accounts`/`staff_employees`, `shift_roster`, `hospital_holidays`, `salary_revisions`, `canteen_wastage`, `pharmacy_short_book`, `audit_logs` + `NULLIF`-safe RLS & `vaidya_app` grants; `excelize/v2` multi-sheet `.xlsx` engine; `?period=&from=&to=` history filters; `recharts` analytics & notification bell APIs; all 29 active demo logins linked in `staff_employees` (41 total) with 3 months of payroll/attendance history |
| `v15` | `v15_enterprise_parity_tariffs_incidents_branding_saas` | `hospital_tariffs` (Self/TPA/MJPJAY rate cards & surgery packages), `quality_incidents` (NABH/NABL incident & CAPA register), `hospital_branding` (logo/GSTIN/NABH/color letterhead), `saas_subscriptions` (MRR/plan quotas/feature flags) + `NULLIF`-safe RLS & `vaidya_app` grants; FHIR R4 Bundle export, CDSS drug-drug interaction checker, public Lobby Kiosk check-in; Deep Slate collapsible sidebar + `lucide-react` icons + 9-dot App Switcher + Split-Screen Login Hero + Patient 360° drawer |
| `v16` | `v16_complete_hospital_os_12_ops_tables` | 12 enterprise hospital ops tables (`mgps_logs`, `mortuary_register`, `hai_surveillance`, `oncall_roster`, `porter_tasks`, `purchase_rfqs`, `hospital_licenses`, `sbar_handovers`, `crm_campaigns`, `patient_feedback`, `charity_cases`, `fleet_vehicles`) + RLS & `vaidya_app`; 18 built-in specialty packs (`10 → 18`); ICD-10/11 + SNOMED-CT terminology lookup, 16-rule CDSS, NABH Audit Dossier PDF, standalone Go TCP/HL7 `tools/analyzer-bridge/main.go`, department-wise 30-role Quick Demo Login, and 100+ `sub_role` presets across all 12 departments |
| `v17` | `v19_plans_requests_impersonation` | `saas_plans` (editable `Starter`/`Pro`/`Enterprise`), `specialty_pack_requests`, `subscription_payments` + RLS; `auth_sessions.orig_*` impersonation tracking; seeded `apexcare` (`apex.admin`, Pro) and `khandagle.admin` (Starter) |
| `v18` | `v19_pharmacy_plans_paid_addons_broadcast` | `saas_plans.plan_category` (`hospital` / `pharmacy`), `PharmacyLite` (`₹2,999/mo`) & `PharmacyPro` (`₹4,999/mo`), relaxed `tenants_plan_check` & `saas_subscriptions_plan_name_check`, paid/free specialty add-on columns (`billing_mode`, `amount_inr`, `payment_status`, `payment_id`), seeded `medstore` / `medstore.admin` |
| `v19` | `v19_onetime_license_and_tenant_settings` | `saas_subscriptions` One-Time Perpetual License + Annual AMC columns (`license_type`, `one_time_fee_paise`, `amc_annual_paise`, `amc_valid_until`); RLS-protected `tenant_settings` JSONB vault (seeded defaults for `endoworld` & `medstore`) |
| `v20` | `v20_lease_onetime_demos_fire_onboarding` | Added `'Lease'` to `saas_subscriptions_license_type_check` (`lease_monthly_paise`, `lease_deposit_paise`, `lease_start_date`, `lease_end_date`, `lease_lockin_months`, `lease_note`); seeded 4 demo tenants/logins (`siddharth.admin`, `caremed.admin`, `citylife.admin`, `leasemed.admin`); RLS-protected `fire_alarms`, `fire_equipment`, `fire_drills`, and `onboarding_step_overrides` (+ sample equipment & drill seeds) |

**How True RLS Isolation Works (`strict_rls: true`):**  
The API connects migrations using the owner pool (`DATABASE_URL`), while runtime HTTP handlers execute on the dedicated non-superuser pool (`APP_DATABASE_URL` → `vaidya_app`, `NOBYPASSRLS`). Every tenant-scoped handler executes inside `platform.WithTenantTx(ctx, pool, tenantID, func(tx pgx.Tx) error { ... })`, which issues:
```sql
SELECT set_config('app.tenant_id', $1, true);
```
The `NULLIF`-safe policy ensures rows are only visible when `tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid`. `/api/healthz?details=1` reports `"strict_rls": true` when `APP_DATABASE_URL` is active.

---

## 4. Authentication & 17-Role RBAC Matrix

- **Web Sessions:** `HttpOnly`, `SameSite=Lax` cookie (`vn_session`, 8-hour lifetime, `SESSION_COOKIE_SECURE=true` in production TLS).
- **Mobile Auth:** Bearer access token + 30-day rotating `refresh_tokens` stored in `flutter_secure_storage`.
- **OTP Flow:** `POST /api/auth/otp/request` and `POST /api/auth/otp/verify` (dev code `123456` until SMS gateway is live).
- **Enforced in `server/auth/access.go` (`CanAccess`):**

| Role | Permitted API Prefixes |
|---|---|
| `SuperAdmin` | Full access (`*`), including `POST /api/tenants` and `GET /api/tenants` |
| `HospitalAdmin` | Full access within own tenant (`tenants/current` only under `/api/tenants`) |
| `Doctor`, `Nurse` | `/api/clinical/*`, `/api/specialties/*`, `/api/ai/*`, `/api/files/*`, `/api/pdf/*`, `/api/pharmacy/indents`, `/api/dashboard` |
| `Reception` | `patients`, `opd`, `wards`, `beds`, `admissions`, `/api/finance/invoices`, `/api/sync/*`, `/api/pdf/*`, `/api/dashboard` |
| `Pharmacist` | `/api/pharmacy/*`, `/api/sync/*`, `/api/dashboard` |
| `LabTech`, `Radiologist` | `diagnostics`, `dicom/*`, `/api/specialties/*`, `/api/files/*`, `/api/pdf/*`, `/api/dashboard` |
| `Billing` | `/api/finance/*`, `/api/sync/*`, `/api/pdf/*`, `/api/dashboard` |
| `HR` | `/api/ops/contracts`, `/api/ops/compliance`, `/api/users`, `/api/dashboard` |
| `ReferringGP` | `GET /api/clinical/patients`, `GET/POST /api/clinical/opd` |
| `Security`, `Housekeeping`, `CanteenStaff`, `Phlebotomist` | `/api/mobile/field/*`, `/api/ops/canteen` |
| `Patient`, `Family` | `/api/mobile/consumer/*`, `/api/pdf/*` |

---

## 5. Key API Endpoints Summary

*(Full OpenAPI 3.0.3 YAML served at `GET /api/openapi.yaml` and browser explorer at `GET /api/docs`.)*

- **System & Public:** `GET /api/healthz?details=1`, `GET /api/public/hospitals/{slug}`, `POST /api/public/hospitals/{slug}/book`
- **Auth:** `POST /api/login`, `POST /api/logout`, `POST /api/auth/refresh`, `POST /api/auth/otp/request`, `POST /api/auth/otp/verify`, `GET /api/session`, `GET/POST /api/users`
- **Tenants (SuperAdmin):** `GET/POST /api/tenants`, `GET /api/tenants/current`, `PUT /api/tenants/{id}/specialties`, `POST /api/tenants/migrate-legacy`
- **Clinical:** `GET /api/dashboard`, `GET/POST /api/clinical/patients`, `GET/POST/PATCH /api/clinical/opd`, `GET /api/clinical/wards`, `POST /api/clinical/beds/{id}/status`, `GET/POST /api/clinical/admissions`, `POST /api/clinical/admissions/{id}/discharge`, `GET/POST /api/clinical/ot`, `GET/POST /api/clinical/icu`, `GET/POST/PATCH /api/clinical/diagnostics`, `GET /api/clinical/dicom/studies`, `POST /api/sync/delta`
- **Pharmacy:** `GET/POST /api/pharmacy/batches`, `GET/POST /api/pharmacy/indents`, `GET/POST /api/pharmacy/narcotics`, `GET/POST /api/pharmacy/purchase-orders`
- **Finance & Razorpay Route:** `GET/POST /api/finance/invoices`, `POST /api/finance/invoices/{id}/pay-manual`, `GET /api/finance/ledger`, `POST /api/finance/razorpay/create-order`, `POST /api/finance/razorpay/verify`, `POST /api/webhooks/razorpay`, `GET /api/finance/doctor-payouts`, `GET /api/finance/tally.xml`, `GET /api/finance/zoho.csv`
- **Operations & Compliance:** `GET/POST /api/ops/canteen`, `POST /api/ops/canteen/{id}/deliver`, `GET/POST /api/ops/contracts`, `POST /api/ops/contracts/{id}/attendance`, `GET/POST /api/ops/compliance`
- **Vault & Providers:** `GET/POST /api/files`, `GET /api/files/{id}/download`, `DELETE /api/files/{id}`, `GET /api/settings/providers`, `PUT /api/settings/providers/{provider}`
- **AI & PDFs:** `POST /api/ai/soap-from-voice`, `POST /api/ai/discharge-summary`, `POST /api/ai/clinical-ask`, `GET /api/ai/usage`, `POST /api/ai/test-connection`, `GET /api/pdf/invoice/{id}`, `GET /api/pdf/prescription/{id}`, `GET /api/pdf/discharge/{id}`, `GET /api/pdf/sample/{kind}`
- **Specialties:** `GET /api/specialties/packs`, `GET/POST /api/specialties/{pack}/records`, `GET /api/specialties/pathology/trend-pdf`, `GET /api/specialties/ivf/art-form-pdf`, `POST /api/specialties/pediatrics/vaccine-remind`
- **Plans, Licensing & SuperAdmin (`v19`–`v20`):** `GET /api/plans/catalog`, `PUT /api/superadmin/plans/{plan_key}`, `GET /api/plans/my-usage`, `POST /api/billing/subscription/create-order`, `POST /api/billing/subscription/verify`, `GET /api/superadmin/subscription-payments`, `GET/POST /api/specialties/requests`, `PATCH /api/specialties/requests/{id}`, `POST /api/specialties/requests/{id}/pay`, `POST /api/superadmin/tenants/{tenant_id}/status`, `POST /api/superadmin/broadcast`, `GET /api/superadmin/overview`, `PUT /api/superadmin/subscriptions/{tenant_id}` (`Subscription` | `OneTime` | `Lease`)
- **Impersonation & Settings:** `POST /api/auth/impersonate/{id}`, `POST /api/auth/stop-impersonation`, `GET/PUT /api/settings/tenant-config`, `GET /api/users?tenant_id=all` (SuperAdmin cross-tenant; unit-scoped for `Pharmacist`/`StoreManager`/`CanteenStaff`/`LabTech`/`Radiologist`)
- **Fire Safety Alarm (Code Red) & Onboarding Guide (`v20`):** `GET /api/ops/fire-safety/summary`, `POST /api/ops/fire-safety/alarms`, `PATCH /api/ops/fire-safety/alarms/{id}` (`Acknowledged` | `Cleared`), `POST /api/ops/fire-safety/equipment`, `PATCH/DELETE /api/ops/fire-safety/equipment/{id}`, `POST /api/ops/fire-safety/drills`, `GET /api/onboarding/guide`, `POST /api/onboarding/guide/{step_key}`
- **Mobile & Webhooks:** `GET /api/mobile/consumer/locker`, `GET /api/mobile/consumer/hospital/{slug}`, `GET /api/mobile/doctor/summary`, `GET /api/mobile/field/tasks`, `POST /api/mobile/field/events`, `POST /api/mobile/field/sos`, `POST /api/mobile/devices`, `GET/POST /api/webhooks/whatsapp`

---

## 6. Hybrid AI Strategy (Gemini / OpenAI)

1. **Resolution Order (`server/ai/llm.go`):**
   - Checks the tenant's AES-256-GCM encrypted `provider_settings` row (`provider = 'ai'`).
   - If absent or disabled, falls back to platform `.env` (`GEMINI_API_KEY` or `OPENAI_API_KEY`).
   - If neither is configured, `soap-from-voice` and `discharge-summary` return a safe deterministic demo draft so hospital demos never crash.
2. **Recommended SaaS Key Modes:**
   - **Platform-Managed (`billing_mode: "platform"`):** Default for Starter/Demo hospitals using `gemini-2.5-flash` (strong Marathi/Hindi clinical accuracy, low INR token cost), governed by the monthly quota meter (`defaultMonthlyQuota = 1000` calls/month in `ai_usage_logs`).
   - **BYOK (`billing_mode: "byok"`):** Enterprise hospitals paste their own Gemini/OpenAI key in **Integrations & AI**, encrypted with `PROVIDER_SECRETS_KEY`, keeping vendor billing & data-residency contracts directly under the hospital.
3. **Privacy Rule:** `ai_usage_logs` stores only `vendor`, `model`, `feature`, `billing_mode`, `status`, and `latency_ms` — never patient transcripts or PII.

---

## 7. Security & Document Vault (`/app/uploads`)

- **Secrets Hygiene:** Real secrets (`RAZORPAY_*`, `PROVIDER_SECRETS_KEY`, `firebase-service-account.json`) reside exclusively outside git and Docker named volumes (`.env` untracked; Firebase JSON read-only bind-mounted at `/app/config/firebase-service-account.json:ro`).
- **Document Storage (`server/files/handler.go`):** Writes files with random hex storage keys into `UPLOAD_DIR=/app/uploads`, enforces a 10 MB cap, sniffs magic bytes via `http.DetectContentType` (allows only `application/pdf`, `image/jpeg`, `image/png`), and tracks ownership strictly under PostgreSQL RLS (`uploaded_documents`).
- **Web Hardening (`frontend/nginx.conf`):** Enforces `Content-Security-Policy` (Razorpay allowlist), `Permissions-Policy`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, and `Cache-Control: no-store`.

---

## 8. Offline-First Edge Sync

- **Web PWA (`frontend/src/lib/offlineSync.js` + `public/sw.js`):** Queues mutations in IndexedDB (`vaidya_nidhi_edge_v1` / `mutations`) while offline with unique `client_request_id` keys and auto-flushes to `POST /api/sync/delta` on `window.online`.
- **Flutter Field Ops (`lib/core/offline_queue.dart`):** Persists actions in `flutter_secure_storage` (`vn_field_ops_queue_v1`) when cellular/Wi-Fi drops inside basements/wards; staff flush via the **Sync Offline Queue** toolbar action.

---

## 9. Environment Variables & Docker Ports

See [.env.example](file:///c:/Users/strat/projects/vaidya-nidhi/.env.example) for the complete annotated template. Key groups:
- **Core:** `APP_ENV`, `HTTP_ADDR`, `API_BASE_URL` (`:8091`), `WEB_BASE_URL` (`:8090`), `CORS_ALLOWED_ORIGINS`, `SESSION_COOKIE_SECURE` (`true` in prod TLS).
- **Data Services:** `POSTGRES_*` / `DATABASE_URL` (`:5433`), `REDIS_URL` (`:6379`), `ORTHANC_*` (`:8042` / `:4242`), `UPLOAD_DIR=/app/uploads`.
- **Payments & Encryption:** `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET`, `RAZORPAY_ROUTE_ENABLED`, `PROVIDER_SECRETS_KEY` (≥16 chars, AES-256-GCM).
- **Push, Messaging & AI:** `FCM_SERVICE_ACCOUNT_FILE` (live, verified `"fcm": true`), `AI_DEFAULT_VENDOR`, `GEMINI_API_KEY`, `OPENAI_API_KEY`, `WHATSAPP_*` (dummy placeholders in dev), `ABDM_*` (dummy placeholders in dev).

---

## 10. Verification Log (2026-12-28 — `v21`)

- **Backend Build & Tests:** `go vet ./...`, **7/7 Go test packages PASS** (`auth`, `clinical`, `finance`, `hospitalops`, `notifications`, `operations`, `platform`), and distroless `go build` → **PASS**.
- **Frontend Build:** `vite build` → **2,299 modules transformed, 0 errors**, clean History API routing (`/superadmin`, `/superadmin/plans`, `/plans`, `/settings`, `/fire_safety`, `/onboarding` — all **HTTP 200**, zero `#`).
- **Flutter Mobile Apps (`mobile/vaidya_nidhi_app/`):** `flutter analyze` → **0 errors / 0 warnings** (SDK `material.dart` deprecation infos only); `flutter test` → **5/5 PASS**. Synced `fire_safety_sheet.dart` (`FireSafetyBanner` + Code Red trigger/acknowledge/clear), `MySpaceTab` live License & Onboarding card, and `demoAccounts` chips (`siddharth.admin`, `citylife.admin`, `caremed.admin`, `leasemed.admin`).
- **Live Stack Health (`GET /api/healthz?details=1`):** `database: ok`, `strict_rls: true`, `redis: ok`, `orthanc: true`, `fcm: true`.
- **Live API E2E (`v19`–`v20`):**
  - `GET /api/superadmin/overview`: **8 tenants** cleanly separated (`saas_mrr: ₹71,999`, `onetime: 2 / ₹4,25,000 / AMC ₹57,000`, `lease: 2 / ₹21,500/mo / Dep ₹60,000`).
  - All 4 new demo logins + `tenant-config` verified (`siddharth.admin`, `caremed.admin`, `citylife.admin`, `leasemed.admin`).
  - Fire Safety Alarm (`Code Red`) trigger → acknowledge → clear verified (`active: 0 → 1 → 0`).
  - Onboarding Guide auto-detection verified (`endoworld`: `8/9`, `88%`; `medstore`: `3/7`, `42%`).
- **Live Browser E2E (`http://localhost:8090`):** **0 JS console errors** — verified pure SaaS `SuperAdmin` sidebar, `One-Time Perpetual + AMC` & `Lease / Rent` cards + 3-model comparison table, `Pharmacy Partner` & `Hospital Mode` settings, live pulsing red `CODE RED FIRE ALARM` banner, and `Onboarding Guide`.
- **Branded Client Docs (`client-docs/`):** Regenerated via `python:3.12-slim` + `DejaVuSans`: PDF (`4` pages, `137 KB`), DOCX (`77 KB`), PPTX (`17` slides, `860 KB` w/ real `v19`/`v20` UI screenshots).

---

## 11. Remaining Production-Hardening Backlog

1. Replace dummy `WHATSAPP_*` and `ABDM_*` credentials in `.env` (or per-tenant **Integrations & AI** UI) and add a Gemini/OpenAI key to flip AI from `demo-fallback` to live LLM responses.
2. Run Flutter toolchain verification (`flutter pub get`, `flutter analyze`, `flutter test`, APK build) and configure Firebase `google-services.json` / `GoogleService-Info.plist`.
3. Wire real camera QR scanning (`mobile_scanner`), FCM foreground/background lock-screen handlers, and auto-reconnect queue flush in Flutter.
4. Upgrade `/api/sync/delta` to replay stored `sync_mutations` directly into domain tables (`patients`, `opd_visits`, `invoices`), and stream Redis pub/sub queue events over SSE/WebSockets.
5. Add wildcard TLS reverse proxy (Caddy/Traefik) + Host-header tenant auto-detection for custom hospital domains (`https://endoworldhospital.com`), HL7/ASTM analyzer listener, real Palash/Legacy SQL importer execution, and split-bill/MJPJAY claim stage screens.
6. Set `SESSION_COOKIE_SECURE=true`, rotate demo passwords in `setup.sql`, enable daily backups (`docker compose --profile backup up -d backup`), and test restore drills before production go-live.
