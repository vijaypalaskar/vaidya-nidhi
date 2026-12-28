# Vaidya Nidhi — The All-in-One Hospital & Pharmacy Platform (Technical Documentation)

**Version:** 2.7 (`main` baseline — CI Green, 3 Licensing Models, Code Red Fire Safety, Onboarding Guide, Android 17 Verified)  
**Last Updated:** 2026-12-28  
**Demo Region:** Chhatrapati Sambhajinagar, Maharashtra (`endoworld`, `khandagle`, `apexcare`, `medstore`, `siddharth`, `caremed`, `citylife`, `leasemed`)

---

## 1. System Architecture

Vaidya Nidhi is a modular **Go 1.26 monolith** backed by **PostgreSQL 17** with strict non-superuser Row-Level Security (RLS), **Redis 7** for atomic token queues and pub/sub events, **Orthanc** for DICOMWeb/OHIF imaging, a private **`/app/uploads`** document vault, an offline-first **React 19 PWA** (clean History API URLs), embeddable 2-line JS widgets, and a single **Flutter** mobile codebase with **3 flavor entrypoints**.

```mermaid
flowchart LR
    Web["React 19 PWA (Nginx :8090)\nIndexedDB Sync + Clean URLs"] --> API["Go 1.26 API (:8091)\nnet/http + pgx/v5"]
    Widget["2-Line Website Widgets\nBooking + Report Portal"] --> API
    Consumer["Flutter: main_consumer.dart"] --> API
    Doctor["Flutter: main_doctor.dart"] --> API
    FieldOps["Flutter: main_field_ops.dart\nOfflineOpsQueue"] --> API
    WA["WhatsApp Cloud Webhook"] --> API
    RZP["Razorpay Route Webhook"] --> API
    HL7["HL7/ASTM TCP Bridge\ntools/analyzer-bridge"] --> API

    API --> PG["PostgreSQL 17 (:5433)\nvaidya_app (NOBYPASSRLS)"]
    API --> Redis["Redis 7 (:6379)\nAtomic Queue + Pub/Sub SSE"]
    API --> Orthanc["Orthanc DICOM (:8042)\nDICOMWeb + OHIF Viewer"]
    API --> Uploads["/app/uploads Vault\n10 MB PDF/JPG/PNG"]
    API --> FCM["FCM HTTP v1\nPush Notifications"]
    API --> LLM["Gemini / OpenAI\nHybrid Platform + BYOK"]
```

---

## 2. Repository Structure

```text
vaidya-nidhi/
├── .env.example                    # Annotated environment template (never commit real secrets)
├── .github/workflows/ci.yml        # GitHub Actions CI (checkout/setup-go/setup-node v7 + Flutter)
├── docker-compose.yml              # api, frontend, db, redis, orthanc (+ dev:adminer, backup profiles)
├── setup.sql                       # Idempotent seed data for demo hospitals & accounts
├── scripts/smoke-e2e.ps1           # 14-check HTTP, OpenAPI, RBAC & security-header smoke suite
├── tools/analyzer-bridge/main.go   # Standalone Go TCP/HL7/ASTM lab analyzer bridge
├── client-docs/                    # StratEdge Algo branded proposal & quotation generators
│   ├── generate_client_docs.py     # Master 4p PDF + DOCX + 17-slide PPTX generator
│   ├── generate_separate_quotations.py  # 5 separate client PDF + DOCX quotations
│   ├── quotations/                 # Endoworld, Khandagale, Sai Nursing Home, Medical Store, Pharmacy
│   ├── CSN_Hospital_Prospects_Playbook.md / .csv
│   └── assets/                     # Brand logos & verified UI screenshots
├── server/
│   ├── main.go                     # Entrypoint -> admin.Run()
│   ├── Dockerfile                  # golang:1.27-alpine -> distroless/static-debian12:nonroot
│   ├── admin/                      # Bootstrap, CORS/slog, per-token & per-cookie rate limiter, migrations v1–v21
│   ├── platform/                   # App struct, HTTP/CSV/Excel helpers, WithTenantTx (RLS), RESP2 Redis client
│   ├── auth/                       # Multi-tenant bcrypt login, cookie+Bearer, 30d refresh rotation, OTP, RBAC, Login As
│   ├── tenants/                    # SuperAdmin onboarding (plan & license auto-sync), specialty cap, public widgets
│   ├── clinical/                   # Patients/UHID, Patient 360°, OPD/Queue, IPD/Beds, OT/ICU, LIS/PACS, Blood Bank, CDSS
│   ├── pharmacy/                   # FIFO batches, Rx orders & uploads, ward indents, narcotics, GRN, POs, short-book
│   ├── finance/                    # Invoices, TPA/MJPJAY claims, Razorpay Route, double-entry ledger, payouts, Tally/Zoho
│   ├── operations/                 # Canteen suite, Vendors, Compliance, HR/Biometric/Payroll, Excel/Analytics,
│   │                               # v15_parity, v16_hospital_os, v19_plans_requests, v20_lease_fire_onboarding
│   ├── specialties/                # 18 specialty packs, Pathology trend PDF, IVF ART Act PDF, Pediatrics WA reminder
│   ├── files/                      # Private /app/uploads vault (10 MB, magic-byte validation, RLS metadata)
│   ├── settings/                   # AES-256-GCM encrypted per-tenant provider_settings
│   ├── notifications/              # FCM HTTP v1 sender, WhatsApp Cloud API & webhook parser
│   ├── ai/                         # Hybrid Gemini/OpenAI scribe, discharge summary, ai_usage_logs & test-connection
│   ├── pdf/                        # Pure-Go PDF 1.4 generator (invoices, Rx, discharge, NABH dossier)
│   ├── mobile/                     # Consumer locker & care-items CRUD, Doctor summary, Field Ops events & Code Violet SOS
│   └── docs/                       # Embedded OpenAPI 3.0.3 YAML + offline HTML explorer (/api/docs)
├── frontend/
│   ├── Dockerfile, nginx.conf      # node:24-alpine -> nginx:1.27-alpine (try_files SPA, CSP headers, /api/ proxy)
│   ├── scripts/lint.mjs            # Structural import & bundle lint check
│   ├── test/smoke.test.mjs         # Node test runner smoke assertions
│   ├── public/                     # manifest.webmanifest, sw.js, widgets/vaidya-widget.js, vaidya-report-widget.js
│   └── src/
│       ├── App.jsx, main.jsx       # Clean History API router, SSE stream, global Code Red banner, impersonate banner
│       ├── config/roleApps.js      # Dedicated multi-page sidebars per role + pure SaaS SuperAdmin sidebar
│       ├── components/             # ui.jsx, NavIcon.jsx, AppSwitcher.jsx, CommandPalette.jsx, DepartmentDemoLogin.jsx
│       ├── lib/                    # api.js, i18n.js (en/mr/hi), offlineSync.js (IndexedDB delta queue), download.js
│       └── features/               # dashboard, opd, doctor, ipd, otlis, pharmacy, stores, billing, canteen, hr,
│                                   # hospitalops, opsplus, vendors, compliance, documents, fire, onboarding, plans,
│                                   # settings (IntegrationsPage + TenantSettingsPage), specialties, superadmin, users, patient
└── mobile/vaidya_nidhi_app/
    ├── android/app/src/            # Permissions (INTERNET, CAMERA, RECORD_AUDIO, POST_NOTIFICATIONS); debug cleartext
    ├── lib/core/                   # api_client.dart, app_theme.dart, fire_safety_sheet.dart, my_space_tab.dart,
    │                               # shared_login.dart, change_password_dialog.dart, fcm_service.dart, offline_queue.dart
    ├── lib/                        # main_consumer.dart, main_doctor.dart, main_field_ops.dart
    └── test/flavors_widget_test.dart
```

---

## 3. Database Schema & True RLS Isolation (PostgreSQL 17)

Migrations run automatically and transactionally on API startup (`schema_migrations`).

| Version | Migration Name | Key Tables & Changes |
|---|---|---|
| `v1` | `multi_tenant_core_and_auth` | `tenants`, `tenant_specialties`, `user_accounts`, `auth_sessions`, `refresh_tokens`, `otp_challenges`, `provider_settings`, `mobile_devices`, `activity_log` |
| `v2` | `clinical_opd_ipd_ot_icu_lis_ris` | `patients`, `opd_visits`, `wards`, `beds`, `ipd_admissions`, `ot_schedules`, `icu_logs`, `diagnostic_orders` |
| `v3` | `pharmacy_finance_tpa_route_ledger` | `pharmacy_batches`, `pharmacy_indents`, `narcotics_register`, `purchase_orders`, `invoices`, `ledger_entries`, `razorpay_orders` |
| `v4` | `canteen_vendors_compliance_fieldops_specialties` | `canteen_orders`, `outsourced_contracts`, `contractor_attendance`, `compliance_records`, `field_ops_events`, `specialty_records`, `health_locker_items`, `sync_mutations`, `uploaded_documents` |
| `v5` | `enable_postgresql_row_level_security` | Enables RLS `tenant_isolation` policy across tenant-scoped tables (`v1`–`v4`) |
| `v6` | `ai_usage_logs_and_rls` | `ai_usage_logs` + RLS |
| `v7` | `phase2_roles_checklists_ops_partner_mode` | `role_permissions`, `nursing_vitals`, `mar_entries`, `biomedical_assets`, `helpdesk_tickets`, `hospital_notices`, `alert_policies`, `expense_vouchers`, `reminder_schedules`; 30-role `CHECK`; `tenants.tenant_type`/`drug_license_no`; admit/discharge/WHO checklists |
| `v8` | `non_superuser_vaidya_app_role` | Dedicated `vaidya_app` runtime role (`NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE`) |
| `v9` | `safe_rls_nullif_policies` | `NULLIF(current_setting('app.tenant_id', true), '')::uuid` policy syntax to prevent `SQLSTATE 22P02` on pooled connections |
| `v10` | `phase3_claims_care_items` | Split-bill & MJPJAY/TPA claim pipeline columns on `invoices`; `consumer_care_items` + RLS |
| `v11` | `phase4_canteen_pharmacy_orders` | `canteen_menu_items`, `canteen_inventory`, `canteen_purchases`, `canteen_staff`, `pharmacy_orders` + RLS |
| `v12` | `wave1_doctor_pharmacy_pro` | `doctor_schedules`, `rx_templates`, `cross_consult_requests`, `ipd_progress_notes`, `pharmacy_grn`, `pharmacy_returns`, `pharmacy_stock_transfers`, `canteen_recipes`, `blood_donors`, `blood_inventory`, `blood_issues`, `emergency_cases`, `cssd_cycles`, `store_items`, `store_movements`, `staff_leaves`, `payroll_runs`, `cash_shifts`, `patient_deposits`, `consent_records` + RLS |
| `v13` | `hr_payroll_multipage_all_enhancements` | `hr_payroll_settings`, `staff_employees` (auto-sync w/ `canteen_staff`), `staff_attendance`, `biometric_punches`, `staff_advances_loans`, `employee_documents`, `ff_settlements`, extended `payroll_runs` + RLS |
| `v14` | `subroles_history_roster_holidays_revisions_wastage_shortbook_audit` | `sub_role`, `shift_roster`, `hospital_holidays`, `salary_revisions`, `canteen_wastage`, `pharmacy_short_book`, `audit_logs` + RLS |
| `v15` | `v15_enterprise_parity_tariffs_incidents_branding_saas` | `hospital_tariffs`, `quality_incidents`, `hospital_branding`, `saas_subscriptions` + RLS |
| `v16` | `v16_complete_hospital_os_12_ops_tables` | `mgps_logs`, `mortuary_register`, `hai_surveillance`, `oncall_roster`, `porter_tasks`, `purchase_rfqs`, `hospital_licenses`, `sbar_handovers`, `crm_campaigns`, `patient_feedback`, `charity_cases`, `fleet_vehicles` + RLS; 18 specialty packs |
| `v17` | `v19_plans_requests_impersonation` | `saas_plans`, `specialty_pack_requests`, `subscription_payments` + RLS; `auth_sessions.orig_*` impersonation columns; `apexcare` (`Pro`) & `khandagle.admin` (`Starter`) |
| `v18` | `v19_pharmacy_plans_paid_addons_broadcast` | `plan_category` (`hospital`/`pharmacy`), `PharmacyLite`/`PharmacyPro`, paid/free specialty add-on columns, `medstore` / `medstore.admin` |
| `v19` | `v19_onetime_license_and_tenant_settings` | One-Time Perpetual License + Annual AMC columns on `saas_subscriptions`; RLS-protected `tenant_settings` JSONB vault |
| `v20` | `v20_lease_onetime_demos_fire_onboarding` | `'Lease'` license model columns; seeded `siddharth`, `caremed`, `citylife`, `leasemed`; RLS-protected `fire_alarms`, `fire_equipment`, `fire_drills`, `onboarding_step_overrides` |
| `v21` | `v22_catalog_licensing_defaults_and_clean_names` | Default `one_time_inr`, `amc_annual_inr`, `lease_monthly_inr`, `lease_deposit_inr` on `saas_plans`; cleaned tenant & admin names; `POST /api/tenants` auto-syncs `saas_subscriptions` + `tenant_settings`; `/api/session` returns `plan_name` & `license_type` |

**How Strict RLS Works:**  
Migrations run on the owner pool (`DATABASE_URL`). All HTTP handlers execute on `APP_DATABASE_URL` (`vaidya_app`, `NOBYPASSRLS`) inside `platform.WithTenantTx(...)`, which executes `SELECT set_config('app.tenant_id', $1, true)` per transaction. `/api/healthz?details=1` reports `"strict_rls": true`.

---

## 4. Authentication, Rate Limiting & RBAC

- **Web Sessions:** `HttpOnly`, `SameSite=Lax` cookie (`vn_session`, 8h TTL, `SESSION_COOKIE_SECURE=true` in production TLS).
- **Mobile Auth:** Bearer access token + 30-day rotating `refresh_tokens` stored in `flutter_secure_storage` (reusing an old refresh token returns `401`).
- **Rate Limiting (`server/admin/middleware.go`):**
  - Mobile Bearer requests are bucketed per token (`tok:<suffix>`).
  - Web browser requests are bucketed per session cookie (`sess:<suffix>`), preventing shared hospital Wi-Fi/NAT IPs from throttling staff with `429` during peak OPD rush.
  - Unauthenticated & `POST /api/auth/*` requests are bucketed per IP (`auth:<ip>`).
- **Server-Side Privilege-Escalation Guards:**
  - `auth.CanAssignRole`: Non-`SuperAdmin` cannot create/modify `SuperAdmin`; `HR` cannot create `HospitalAdmin`/`MedicalSuperintendent`.
  - `canManageFireSafety`: `SuperAdmin`, `HospitalAdmin`, `MedicalSuperintendent`, `Security`, `BiomedicalEngineer`, `NursingHead`, `Pharmacist`, `StoreManager`, `LabTech` (note: **any** non-Patient/Family staff can **trigger** a `Code Red` alarm, while only authorized roles can Acknowledge/Clear or manage equipment/drills).
  - `canManageOnboarding`: Restricted strictly to `SuperAdmin`, `HospitalAdmin`, `MedicalSuperintendent`, `Pharmacist`, `StoreManager`, `LabTech`, and `HR` (`Security` returns `403`).
- **Impersonation (`Login As`):** Allowed for `SuperAdmin`, `HospitalAdmin`, and `MedicalSuperintendent` (same tenant only for hospital admins; cannot impersonate higher roles). Original identity is tracked on `auth_sessions.orig_*` for 1-click return.

---

## 5. Key API Endpoints Summary

*(Full OpenAPI 3.0.3 YAML at `GET /api/openapi.yaml`; interactive explorer at `GET /api/docs`.)*

- **System & Public:** `GET /api/healthz?details=1`, `GET /api/public/hospitals/{slug}`, `POST /api/public/hospitals/{slug}/book`
- **Auth & Users:** `POST /api/login`, `POST /api/logout`, `POST /api/auth/refresh`, `POST /api/auth/otp/request`, `POST /api/auth/otp/verify`, `POST /api/auth/change-password`, `POST /api/auth/impersonate/{id}`, `POST /api/auth/stop-impersonation`, `GET /api/session`, `GET/POST /api/users` (`?tenant_id=all` for SuperAdmin; unit-scoped for dept leads), `PATCH /api/users/{id}`
- **Plans, Licensing & SuperAdmin:** `GET /api/plans/catalog`, `PUT /api/superadmin/plans/{plan_key}`, `GET /api/plans/my-usage`, `POST /api/billing/subscription/create-order`, `POST /api/billing/subscription/verify`, `GET /api/superadmin/overview`, `PUT /api/superadmin/subscriptions/{tenant_id}` (`Subscription` | `OneTime` | `Lease`), `POST /api/superadmin/tenants/{tenant_id}/status`, `POST /api/superadmin/broadcast`, `GET/POST /api/tenants` (auto-syncs `saas_subscriptions` + `tenant_settings`), `GET/PUT /api/settings/tenant-config`
- **Clinical & Blood Bank:** `GET /api/dashboard`, `GET/POST /api/clinical/patients`, `GET /api/clinical/patients/{id}/timeline`, `GET/POST/PATCH /api/clinical/opd`, `GET /api/clinical/wards`, `GET/POST /api/clinical/admissions`, `POST /api/clinical/admissions/{id}/discharge`, `GET/POST /api/clinical/ot`, `GET/POST /api/clinical/icu`, `GET/POST/PATCH /api/clinical/diagnostics`, `GET /api/clinical/terminology`, `POST /api/clinical/cdss/check`, `GET/POST /api/clinical/emergency`, `GET/POST /api/clinical/blood/{inventory|donors|issues}`
- **Pharmacy, Canteen & Finance:** `/api/pharmacy/{batches|indents|narcotics|purchase-orders|orders|short-book|excel.xlsx}`, `/api/ops/canteen{|/menu|/inventory|/purchases|/staff|/excel.xlsx}`, `/api/finance/{invoices|ledger|doctor-payouts|razorpay/*|tally.xml|zoho.csv|excel.xlsx}`, `/api/ops/tariffs`
- **HR, My Space & Audit:** `/api/hr/{employees|attendance|settings|holidays|roster|excel/payroll.xlsx}`, `/api/hr/me/{attendance|slips|leaves}`, `GET /api/admin/audit-logs`
- **Fire Safety & Onboarding:** `GET /api/ops/fire-safety/summary`, `POST /api/ops/fire-safety/alarms`, `PATCH /api/ops/fire-safety/alarms/{id}`, `POST/PATCH/DELETE /api/ops/fire-safety/equipment`, `POST /api/ops/fire-safety/drills`, `GET /api/onboarding/guide`, `POST /api/onboarding/guide/{step_key}`
- **Specialties, AI, Vault & PDFs:** `GET /api/specialties/packs`, `GET/POST /api/specialties/{pack}/records`, `GET/POST /api/specialties/requests`, `PATCH /api/specialties/requests/{id}`, `POST /api/specialties/requests/{id}/pay`, `GET /api/specialties/pathology/trend-pdf`, `GET /api/specialties/ivf/art-form-pdf`, `GET /api/ops/compliance/nabh-dossier-pdf`, `GET /api/pdf/invoice/{id}`, `GET/POST /api/files`, `POST /api/ai/{soap-from-voice|discharge-summary|clinical-ask|test-connection}`, `GET /api/ai/usage`
- **Mobile & Webhooks:** `GET /api/mobile/consumer/{locker|hospital/{slug}}`, `GET/POST/PATCH/DELETE /api/mobile/consumer/care-items`, `GET /api/mobile/doctor/summary`, `GET /api/mobile/field/tasks`, `POST /api/mobile/field/{events|sos}`, `POST /api/mobile/devices`, `GET/POST /api/webhooks/{whatsapp|razorpay}`

---

## 6. Hybrid AI Strategy (Gemini / OpenAI)

1. **Resolution Order (`server/ai/llm.go`):** Tenant's encrypted `provider_settings` (`provider = 'ai'`) → platform `.env` (`GEMINI_API_KEY` or `OPENAI_API_KEY`) → safe deterministic demo fallback (so demos never crash without live keys).
2. **Billing Modes:**
   - **Platform-Managed (`billing_mode: "platform"`):** Governed by `ai_monthly_quota` inside `ai_usage_logs`.
   - **BYOK (`billing_mode: "byok"`):** Encrypted with `PROVIDER_SECRETS_KEY` (AES-256-GCM); hospital retains direct vendor billing & data-residency control.
3. **Privacy:** `ai_usage_logs` stores metadata only (`vendor`, `model`, `feature`, `billing_mode`, `status`, `latency_ms`) — never patient transcripts or PII.

---

## 7. Security & Hardening

- **Secrets Hygiene:** `.env`, `firebase-service-account.json`, and `google-services.json` are excluded from git; Firebase service account mounts read-only into the API container.
- **Document Vault (`server/files/handler.go`):** Random storage keys in `/app/uploads`, 10 MB limit, magic-byte validation via `http.DetectContentType` (allows only PDF/JPEG/PNG — rejects spoofed `.exe`/`.pdf` files), RLS metadata ownership.
- **Web Security Headers (`frontend/nginx.conf`):** `Content-Security-Policy` (Razorpay allowlist), `Permissions-Policy`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `try_files $uri $uri/ /index.html;`.
- **Android Manifest (`mobile/vaidya_nidhi_app/android/app/src/`):** Production manifest declares `INTERNET`, `CAMERA`, `RECORD_AUDIO`, and `POST_NOTIFICATIONS` (HTTPS-only). `android:usesCleartextTraffic="true"` lives **exclusively in `src/debug/AndroidManifest.xml`** for emulator testing against `http://10.0.2.2:8091`.

---

## 8. Offline-First Edge Sync

- **Web PWA (`frontend/src/lib/offlineSync.js` + `public/sw.js`):** Queues offline mutations in IndexedDB (`vaidya_nidhi_edge_v1` / `mutations`) with idempotent `client_request_id` keys and auto-flushes to `POST /api/sync/delta` on `window.online`.
- **Flutter Field Ops (`lib/core/offline_queue.dart`):** Persists actions in `flutter_secure_storage` (`vn_field_ops_queue_v1`) during ward/basement signal drops; syncs cleanly via toolbar trigger.

---

## 9. CI/CD Pipeline (GitHub Actions)

Workflow: [`.github/workflows/ci.yml`](.github/workflows/ci.yml) (runs on `pull_request` & `push` to `main`):
- **`backend` (`Go API`):** `actions/checkout@v7` → `actions/setup-go@v7` (`cache: false`) → `go mod tidy` → `go vet ./...` → `go test ./...`
- **`frontend` (`React PWA`):** `actions/checkout@v7` → `actions/setup-node@v7` (Node `24`) → `npm install --no-audit --no-fund` → `npm run lint` (`scripts/lint.mjs`) → `npm test` (`smoke.test.mjs`) → `npm run build`
- **`mobile` (`Flutter Mobile`):** `actions/checkout@v7` → `subosito/flutter-action@v2` (`stable`, cached) → `flutter pub get` → `flutter analyze --no-fatal-infos` → `flutter test`

Latest verified `main` run: **[`52277533914`](https://github.com/vijaypalaskar/vaidya-nidhi/actions/runs/52277533914) — `success` (all 3 jobs green)**.

---

## 10. Verification Log (2026-12-28)

| Suite | Result | Notes |
|---|---|---|
| **GitHub Actions CI (`main` @ `1c55806`)** | **PASS (3/3 jobs)** | Run `52277533914`: Go API, React PWA & Flutter Mobile all green |
| **Official Smoke Suite (`scripts/smoke-e2e.ps1`)** | **14 / 14 PASS** | Healthz, OpenAPI, widgets, unauth `401`, CSP/nosniff/XFO headers |
| **Full Backend API E2E Matrix (12 suites)** | **194 / 194 PASS** | All **37** logins, RBAC/privesc denials, strict RLS isolation, 3 licensing models, 1-Click Onboarding, Impersonation, `.xlsx`/`%PDF`, `Code Red` Fire Safety, Onboarding Guide, AI, Vault magic-byte check |
| **Shared-NAT Cookie Burst (`v24`)** | **200 / 200 PASS** | `adm=100/100`, `sec=100/100`, **0 HTTP `429`s**; `Security` blocked (`403`) on onboarding override |
| **Multi-Role Live Browser Sweep** | **PASS · 0 console errors** | Verified clean History API URLs (no `#`), clean welcome headers + pill badges, Doctor, Pharmacy, One-Time Hospital, Lease Hospital, Pure SaaS SuperAdmin + `Login As`, Patient, Fire Safety & Onboarding Guide |
| **Flutter Static & Widget Suite** | **0 errors · 5/5 PASS** | `flutter analyze` (0 errors, 0 warnings); `Consumer`, `Doctor`, `FieldOps`, `AppTheme` |
| **Live Mobile API E2E Matrix (5 suites)** | **95 / 95 PASS** | Bearer auth, refresh rotation, FCM registration, Care Items CRUD, AI SOAP (MR/HI/EN), Field Ops, Code Violet SOS, Code Red, RLS, 100-call Bearer burst |
| **Live Android 17 Emulator (`emulator-5554`)** | **3 / 3 APKs PASS** | Built, installed, launched & signed in live against `10.0.2.2:8091` (`Doctor`, `Consumer`, `Field Ops`, `One-Time + AMC`, `Lease / Rent`, `Code Red` sheet & `Plan Catalog` sheet) — **0 logcat errors** |

---

## 11. Production Go-Live Checklist

1. Replace placeholder `WHATSAPP_*` and `ABDM_*` credentials in `.env` (or per-tenant **Integrations & AI**) and add live Gemini/OpenAI keys.
2. Set `SESSION_COOKIE_SECURE=true`, configure wildcard TLS reverse proxy (Caddy/Traefik) for custom hospital domains, and rotate all demo passwords from `setup.sql`.
3. Enable daily PostgreSQL backups (`docker compose --profile backup up -d backup`) and verify a restore drill.
4. Configure Android release signing keystore in `mobile/vaidya_nidhi_app/android/app/build.gradle.kts` (and iOS bundle signing when publishing to App Store).
5. Optional UX polish: align `endoworld` demo `mrr_paise` (`₹45,000` → `₹25,000`) and group `Field Ops` AppBar actions into a `PopupMenuButton` so `"Security Ops"` never truncates on narrow screens.
