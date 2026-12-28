package admin

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type migration struct {
	version int
	name    string
	sql     string
}

var migrations = []migration{
	{
		version: 1,
		name:    "multi_tenant_core_and_auth",
		sql: `
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    custom_domain TEXT UNIQUE,
    city TEXT NOT NULL DEFAULT 'Chhatrapati Sambhajinagar',
    state TEXT NOT NULL DEFAULT 'Maharashtra',
    phone TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    gstin TEXT NOT NULL DEFAULT '',
    receipt_prefix TEXT NOT NULL DEFAULT 'VN',
    theme_primary TEXT NOT NULL DEFAULT '#0F766E',
    theme_accent TEXT NOT NULL DEFAULT '#E0A96D',
    logo_url TEXT NOT NULL DEFAULT '',
    abdm_hip_id TEXT NOT NULL DEFAULT '',
    razorpay_account_id TEXT NOT NULL DEFAULT '',
    whatsapp_phone_id TEXT NOT NULL DEFAULT '',
    plan TEXT NOT NULL DEFAULT 'Standard' CHECK (plan IN ('Starter','Pro','Enterprise')),
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Trial','Suspended')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tenant_specialties (
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    pack_key TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, pack_key)
);

CREATE TABLE IF NOT EXISTS user_accounts (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    username TEXT NOT NULL,
    full_name TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN (
        'SuperAdmin','HospitalAdmin','Doctor','Nurse','Reception','Pharmacist',
        'LabTech','Radiologist','Billing','HR','Security','Housekeeping',
        'CanteenStaff','Phlebotomist','Patient','Family','ReferringGP'
    )),
    department TEXT NOT NULL DEFAULT '',
    specialization TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by TEXT NOT NULL DEFAULT 'system',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, username)
);
CREATE INDEX IF NOT EXISTS user_accounts_phone_idx ON user_accounts (phone);

CREATE TABLE IF NOT EXISTS auth_sessions (
    token_hash TEXT PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    username TEXT NOT NULL,
    role TEXT NOT NULL,
    full_name TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS auth_sessions_user_idx ON auth_sessions (tenant_id, username);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    token_hash TEXT PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    username TEXT NOT NULL,
    role TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS otp_challenges (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    phone TEXT NOT NULL,
    code_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS provider_settings (
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (provider IN ('whatsapp','sms','email','ai','abdm','razorpay','s3')),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    secrets_encrypted BYTEA,
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, provider)
);

CREATE TABLE IF NOT EXISTS mobile_devices (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    username TEXT NOT NULL,
    role TEXT NOT NULL,
    app_kind TEXT NOT NULL DEFAULT 'consumer' CHECK (app_kind IN ('consumer','doctor','field_ops')),
    platform TEXT NOT NULL DEFAULT 'android',
    fcm_token TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, fcm_token)
);

CREATE TABLE IF NOT EXISTS activity_log (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    actor TEXT NOT NULL,
    actor_role TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS activity_log_tenant_idx ON activity_log (tenant_id, created_at DESC);
`,
	},
	{
		version: 2,
		name:    "clinical_opd_ipd_ot_icu_lis_ris",
		sql: `
CREATE TABLE IF NOT EXISTS patients (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    uhid TEXT NOT NULL,
    full_name TEXT NOT NULL,
    phone TEXT NOT NULL DEFAULT '',
    dob DATE,
    age_years INT NOT NULL DEFAULT 0,
    gender TEXT NOT NULL DEFAULT 'Other' CHECK (gender IN ('Male','Female','Other')),
    blood_group TEXT NOT NULL DEFAULT '',
    abha_number TEXT NOT NULL DEFAULT '',
    abha_address TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    allergies TEXT NOT NULL DEFAULT '',
    emergency_contact TEXT NOT NULL DEFAULT '',
    family_group_id TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, uhid)
);
CREATE INDEX IF NOT EXISTS patients_phone_idx ON patients (tenant_id, phone);
CREATE INDEX IF NOT EXISTS patients_name_idx ON patients (tenant_id, LOWER(full_name));

CREATE TABLE IF NOT EXISTS opd_visits (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id BIGINT NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    doctor_username TEXT NOT NULL,
    department TEXT NOT NULL DEFAULT '',
    visit_date DATE NOT NULL DEFAULT CURRENT_DATE,
    token_number INT NOT NULL,
    channel TEXT NOT NULL DEFAULT 'WalkIn' CHECK (channel IN ('WalkIn','WebWidget','WhatsApp','ConsumerApp','ABDMScanShare','ReferringGP')),
    status TEXT NOT NULL DEFAULT 'Waiting' CHECK (status IN ('Waiting','InConsult','Completed','NoShow','Cancelled')),
    chief_complaint TEXT NOT NULL DEFAULT '',
    soap_notes JSONB NOT NULL DEFAULT '{}'::jsonb,
    prescriptions JSONB NOT NULL DEFAULT '[]'::jsonb,
    vitals JSONB NOT NULL DEFAULT '{}'::jsonb,
    fee_paise BIGINT NOT NULL DEFAULT 0,
    payment_status TEXT NOT NULL DEFAULT 'Pending' CHECK (payment_status IN ('Pending','Paid','Waived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS opd_visits_queue_idx ON opd_visits (tenant_id, visit_date, doctor_username, token_number);

CREATE TABLE IF NOT EXISTS wards (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    floor TEXT NOT NULL DEFAULT 'Ground',
    ward_type TEXT NOT NULL DEFAULT 'General' CHECK (ward_type IN ('General','SemiPrivate','Private','ICU','NICU','CCU','DayCare','Emergency')),
    daily_rate_paise BIGINT NOT NULL DEFAULT 0,
    UNIQUE (tenant_id, name)
);

CREATE TABLE IF NOT EXISTS beds (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    ward_id BIGINT NOT NULL REFERENCES wards(id) ON DELETE CASCADE,
    bed_code TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'Available' CHECK (status IN ('Available','Occupied','Cleaning','Maintenance','Reserved')),
    current_admission_id BIGINT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, bed_code)
);

CREATE TABLE IF NOT EXISTS ipd_admissions (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    ipd_number TEXT NOT NULL,
    patient_id BIGINT NOT NULL REFERENCES patients(id),
    attending_doctor TEXT NOT NULL,
    bed_id BIGINT REFERENCES beds(id),
    admission_type TEXT NOT NULL DEFAULT 'Routine' CHECK (admission_type IN ('Routine','Emergency','MJPJAY','TPA')),
    diagnosis TEXT NOT NULL DEFAULT '',
    diet_order TEXT NOT NULL DEFAULT 'Normal' CHECK (diet_order IN ('Normal','Diabetic','Renal','Soft','Liquid','NPO','Pediatric')),
    vitals_log JSONB NOT NULL DEFAULT '[]'::jsonb,
    med_admin_log JSONB NOT NULL DEFAULT '[]'::jsonb,
    discharge_summary TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Admitted' CHECK (status IN ('Admitted','DischargeRequested','Cleared','Discharged')),
    gate_pass_code TEXT NOT NULL DEFAULT '',
    admitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    discharged_at TIMESTAMPTZ,
    UNIQUE (tenant_id, ipd_number)
);

CREATE TABLE IF NOT EXISTS ot_schedules (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id BIGINT NOT NULL REFERENCES patients(id),
    admission_id BIGINT REFERENCES ipd_admissions(id),
    ot_room TEXT NOT NULL,
    procedure_name TEXT NOT NULL,
    surgeon_username TEXT NOT NULL,
    anesthetist_username TEXT NOT NULL DEFAULT '',
    scheduled_at TIMESTAMPTZ NOT NULL,
    who_checklist JSONB NOT NULL DEFAULT '{}'::jsonb,
    cssd_tray_code TEXT NOT NULL DEFAULT '',
    anesthesia_notes TEXT NOT NULL DEFAULT '',
    consumables JSONB NOT NULL DEFAULT '[]'::jsonb,
    status TEXT NOT NULL DEFAULT 'Scheduled' CHECK (status IN ('Scheduled','PreOp','InSurgery','Completed','Cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS icu_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    admission_id BIGINT NOT NULL REFERENCES ipd_admissions(id) ON DELETE CASCADE,
    ventilator_mode TEXT NOT NULL DEFAULT '',
    fio2 NUMERIC(5,2) DEFAULT 0,
    spo2 NUMERIC(5,2) DEFAULT 0,
    bp_systolic INT DEFAULT 0,
    bp_diastolic INT DEFAULT 0,
    heart_rate INT DEFAULT 0,
    urine_output_ml INT DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    recorded_by TEXT NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS diagnostic_orders (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id BIGINT NOT NULL REFERENCES patients(id),
    ordered_by TEXT NOT NULL,
    order_kind TEXT NOT NULL CHECK (order_kind IN ('LIS','RIS')),
    test_name TEXT NOT NULL,
    sample_barcode TEXT NOT NULL DEFAULT '',
    dicom_study_uid TEXT NOT NULL DEFAULT '',
    analyzer_ref TEXT NOT NULL DEFAULT '',
    results JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'Ordered' CHECK (status IN ('Ordered','SampleCollected','InProgress','PendingApproval','Approved','Dispatched')),
    approved_by TEXT NOT NULL DEFAULT '',
    is_home_collection BOOLEAN NOT NULL DEFAULT FALSE,
    collection_address TEXT NOT NULL DEFAULT '',
    phlebotomist_username TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
	},
	{
		version: 3,
		name:    "pharmacy_finance_tpa_route_ledger",
		sql: `
CREATE TABLE IF NOT EXISTS pharmacy_batches (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    sku TEXT NOT NULL,
    drug_name TEXT NOT NULL,
    generic_name TEXT NOT NULL DEFAULT '',
    batch_number TEXT NOT NULL,
    expiry_date DATE NOT NULL,
    quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    reorder_level INT NOT NULL DEFAULT 20,
    mrp_paise BIGINT NOT NULL DEFAULT 0,
    schedule_class TEXT NOT NULL DEFAULT 'OTC' CHECK (schedule_class IN ('OTC','H','H1','X_Narcotic')),
    gst_percent NUMERIC(5,2) NOT NULL DEFAULT 12.00,
    supplier_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, sku, batch_number)
);

CREATE TABLE IF NOT EXISTS pharmacy_indents (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    ward_name TEXT NOT NULL,
    patient_id BIGINT REFERENCES patients(id),
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    status TEXT NOT NULL DEFAULT 'Requested' CHECK (status IN ('Requested','Issued','Cancelled')),
    requested_by TEXT NOT NULL,
    issued_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS narcotics_register (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    batch_id BIGINT REFERENCES pharmacy_batches(id),
    drug_name TEXT NOT NULL,
    patient_id BIGINT REFERENCES patients(id),
    prescribing_doctor TEXT NOT NULL,
    quantity_dispensed INT NOT NULL,
    dispensed_by TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    dispensed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS purchase_orders (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    po_number TEXT NOT NULL,
    vendor_name TEXT NOT NULL,
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    total_paise BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft','Approved','Received','Cancelled')),
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, po_number)
);

CREATE TABLE IF NOT EXISTS invoices (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_number TEXT NOT NULL,
    patient_id BIGINT REFERENCES patients(id),
    admission_id BIGINT REFERENCES ipd_admissions(id),
    department TEXT NOT NULL DEFAULT 'OPD',
    line_items JSONB NOT NULL DEFAULT '[]'::jsonb,
    subtotal_paise BIGINT NOT NULL DEFAULT 0,
    gst_paise BIGINT NOT NULL DEFAULT 0,
    discount_paise BIGINT NOT NULL DEFAULT 0,
    total_paise BIGINT NOT NULL DEFAULT 0,
    paid_paise BIGINT NOT NULL DEFAULT 0,
    payer_type TEXT NOT NULL DEFAULT 'Self' CHECK (payer_type IN ('Self','TPA','MJPJAY','Corporate','Split')),
    tpa_name TEXT NOT NULL DEFAULT '',
    tpa_status TEXT NOT NULL DEFAULT '' ,
    doctor_share_paise BIGINT NOT NULL DEFAULT 0,
    doctor_username TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Open' CHECK (status IN ('Open','PartiallyPaid','Paid','Void')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, invoice_number)
);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    voucher_no TEXT NOT NULL,
    account_code TEXT NOT NULL,
    account_name TEXT NOT NULL,
    entry_type TEXT NOT NULL CHECK (entry_type IN ('DEBIT','CREDIT')),
    amount_paise BIGINT NOT NULL CHECK (amount_paise >= 0),
    reference_type TEXT NOT NULL DEFAULT '',
    reference_id TEXT NOT NULL DEFAULT '',
    narration TEXT NOT NULL DEFAULT '',
    posted_by TEXT NOT NULL,
    posted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS ledger_entries_tenant_idx ON ledger_entries (tenant_id, posted_at DESC);

CREATE TABLE IF NOT EXISTS razorpay_orders (
    order_id TEXT PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_id BIGINT REFERENCES invoices(id),
    amount_paise BIGINT NOT NULL,
    route_account_id TEXT NOT NULL DEFAULT '',
    route_transfer_paise BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Created' CHECK (status IN ('Created','Paid','Failed')),
    payment_id TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
	},
	{
		version: 4,
		name:    "canteen_vendors_compliance_fieldops_specialties",
		sql: `
CREATE TABLE IF NOT EXISTS canteen_orders (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    order_channel TEXT NOT NULL CHECK (order_channel IN ('IPDDiet','VisitorPOS','StaffCoupon','WhatsAppRoom')),
    patient_id BIGINT REFERENCES patients(id),
    bed_code TEXT NOT NULL DEFAULT '',
    diet_type TEXT NOT NULL DEFAULT 'Normal',
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    total_paise BIGINT NOT NULL DEFAULT 0,
    delivery_status TEXT NOT NULL DEFAULT 'Preparing' CHECK (delivery_status IN ('Preparing','Dispatched','Delivered','Cancelled')),
    delivered_by TEXT NOT NULL DEFAULT '',
    qr_confirmed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS outsourced_contracts (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    service_type TEXT NOT NULL CHECK (service_type IN ('Security','Housekeeping','Canteen','Laundry','BMW')),
    vendor_name TEXT NOT NULL,
    contact_phone TEXT NOT NULL DEFAULT '',
    contract_monthly_paise BIGINT NOT NULL DEFAULT 0,
    headcount_required INT NOT NULL DEFAULT 1,
    penalty_per_shortfall_paise BIGINT NOT NULL DEFAULT 50000,
    pf_esic_verified BOOLEAN NOT NULL DEFAULT FALSE,
    police_verified_count INT NOT NULL DEFAULT 0,
    valid_until DATE,
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Expiring','Suspended')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS contractor_attendance (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    contract_id BIGINT NOT NULL REFERENCES outsourced_contracts(id) ON DELETE CASCADE,
    shift_date DATE NOT NULL DEFAULT CURRENT_DATE,
    shift_name TEXT NOT NULL DEFAULT 'Morning',
    present_count INT NOT NULL DEFAULT 0,
    shortfall_count INT NOT NULL DEFAULT 0,
    penalty_paise BIGINT NOT NULL DEFAULT 0,
    verified_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS compliance_records (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    record_kind TEXT NOT NULL CHECK (record_kind IN ('ABDM_M1','ABDM_M2','ABDM_M3','NHCX','BiomedicalAMC','PCPNDT_FormF','MTP_Register','BirthExport','DeathExport','NABH_Audit')),
    reference_no TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    due_date DATE,
    status TEXT NOT NULL DEFAULT 'Open' CHECK (status IN ('Open','Submitted','Verified','Overdue')),
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS field_ops_events (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK (category IN (
        'VisitorPass','GatePassScan','NICUMatch','PatrolCheckpoint','AmbulanceLog',
        'CodeVioletSOS','BedCleaned','HygieneQR','MealTrayQR','HomeSampleScan'
    )),
    actor_username TEXT NOT NULL,
    actor_role TEXT NOT NULL,
    reference_code TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'Open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS field_ops_tenant_idx ON field_ops_events (tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS specialty_records (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    pack_key TEXT NOT NULL,
    patient_id BIGINT REFERENCES patients(id),
    title TEXT NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS specialty_records_pack_idx ON specialty_records (tenant_id, pack_key, created_at DESC);

CREATE TABLE IF NOT EXISTS health_locker_items (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_phone TEXT NOT NULL,
    abha_address TEXT NOT NULL DEFAULT '',
    hospital_name TEXT NOT NULL,
    record_type TEXT NOT NULL CHECK (record_type IN ('Prescription','LabReport','DischargeSummary','Imaging','Invoice','Vaccination','Tracker')),
    title TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    file_url TEXT NOT NULL DEFAULT '',
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sync_mutations (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_request_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    operation TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    applied_by TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, client_request_id)
);

CREATE TABLE IF NOT EXISTS uploaded_documents (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    filename TEXT NOT NULL,
    content_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL,
    storage_key TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'general',
    uploaded_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`,
	},
	{
		version: 5,
		name:    "enable_postgresql_row_level_security",
		sql: `
-- Enforce tenant isolation using app.tenant_id GUC set inside platform.WithTenantTx().
-- Super-admin / migration / login lookups run without restricting tenant when app.tenant_id is empty/unset
-- (application layer strictly scopes queries with tenant_id AND sets app.tenant_id in tenant transactions).
DO $$
DECLARE
    tbl TEXT;
    rls_tables TEXT[] := ARRAY[
        'tenant_specialties','user_accounts','auth_sessions','refresh_tokens','otp_challenges',
        'provider_settings','mobile_devices','activity_log','patients','opd_visits','wards','beds',
        'ipd_admissions','ot_schedules','icu_logs','diagnostic_orders','pharmacy_batches',
        'pharmacy_indents','narcotics_register','purchase_orders','invoices','ledger_entries',
        'razorpay_orders','canteen_orders','outsourced_contracts','contractor_attendance',
        'compliance_records','field_ops_events','specialty_records','health_locker_items',
        'sync_mutations','uploaded_documents'
    ];
BEGIN
    FOREACH tbl IN ARRAY rls_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
    END LOOP;
END $$;
`,
	},
	{
		version: 6,
		name:    "ai_usage_logs_and_rls",
		sql: `
CREATE TABLE IF NOT EXISTS ai_usage_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    actor_username TEXT NOT NULL DEFAULT '',
    vendor TEXT NOT NULL,
    model TEXT NOT NULL,
    feature TEXT NOT NULL,
    billing_mode TEXT NOT NULL DEFAULT 'platform',
    status TEXT NOT NULL DEFAULT 'ok',
    latency_ms INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS ai_usage_tenant_month_idx ON ai_usage_logs (tenant_id, created_at DESC);
ALTER TABLE ai_usage_logs ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON ai_usage_logs;
CREATE POLICY tenant_isolation ON ai_usage_logs
    USING (NULLIF(current_setting('app.tenant_id', true), '') IS NULL OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
`,
	},
	{
		version: 7,
		name:    "phase2_roles_checklists_ops_partner_mode",
		sql: `
-- 1. Pharmacy Partner Mode on tenants
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS tenant_type TEXT NOT NULL DEFAULT 'hospital'
    CHECK (tenant_type IN ('hospital','pharmacy_partner','lab_partner'));
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS parent_tenant_id UUID REFERENCES tenants(id) ON DELETE SET NULL;
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS drug_license_no TEXT NOT NULL DEFAULT '';

-- 2. Expand hospital roles (30 Palash-aligned roles)
ALTER TABLE user_accounts DROP CONSTRAINT IF EXISTS user_accounts_role_check;
ALTER TABLE user_accounts ADD CONSTRAINT user_accounts_role_check CHECK (role IN (
    'SuperAdmin','HospitalAdmin','MedicalSuperintendent','Doctor','AssistantDoctor',
    'Anesthetist','Nurse','NursingHead','Dietitian','Physiotherapist','Reception',
    'Pharmacist','StoreManager','LabTech','Radiologist','Billing','Cashier',
    'TPADesk','Accountant','MRD','BiomedicalEngineer','HR','Security',
    'Housekeeping','CanteenStaff','Phlebotomist','AmbulanceDriver',
    'ReferringGP','Patient','Family'
));

-- 3. Customizable per-tenant role permissions matrix
CREATE TABLE IF NOT EXISTS role_permissions (
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    permissions JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, role)
);

-- 4. OTP attempt lockout column
ALTER TABLE otp_challenges ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;

-- 5. Admit & 5-Department Discharge Checklists on ipd_admissions
ALTER TABLE ipd_admissions ADD COLUMN IF NOT EXISTS admit_checklist JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE ipd_admissions ADD COLUMN IF NOT EXISTS discharge_checklist JSONB NOT NULL DEFAULT '{}'::jsonb;

-- 6. Nursing Vitals/Fluid I/O & MAR (Medication Administration Record)
CREATE TABLE IF NOT EXISTS nursing_vitals (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    admission_id BIGINT NOT NULL REFERENCES ipd_admissions(id) ON DELETE CASCADE,
    temp_f NUMERIC(4,1) DEFAULT 98.6,
    bp_systolic INT DEFAULT 120,
    bp_diastolic INT DEFAULT 80,
    pulse INT DEFAULT 76,
    spo2 INT DEFAULT 98,
    fluid_in_ml INT DEFAULT 0,
    fluid_out_ml INT DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    recorded_by TEXT NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS mar_entries (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    admission_id BIGINT NOT NULL REFERENCES ipd_admissions(id) ON DELETE CASCADE,
    drug_name TEXT NOT NULL,
    dose TEXT NOT NULL,
    route TEXT NOT NULL DEFAULT 'Oral',
    status TEXT NOT NULL DEFAULT 'Given' CHECK (status IN ('Scheduled','Given','Held','Refused')),
    given_by TEXT NOT NULL,
    given_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. Biomedical Assets & AMC/CMC tracker
CREATE TABLE IF NOT EXISTS biomedical_assets (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_code TEXT NOT NULL,
    name TEXT NOT NULL,
    department TEXT NOT NULL DEFAULT 'ICU',
    manufacturer TEXT NOT NULL DEFAULT '',
    serial_no TEXT NOT NULL DEFAULT '',
    amc_vendor TEXT NOT NULL DEFAULT '',
    amc_expiry DATE,
    last_calibrated DATE,
    next_calibration DATE,
    status TEXT NOT NULL DEFAULT 'Operational' CHECK (status IN ('Operational','UnderMaintenance','CalibrationDue','Breakdown','Retired')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, asset_code)
);

-- 8. Helpdesk / Patient Grievance & Internal Maintenance Tickets
CREATE TABLE IF NOT EXISTS helpdesk_tickets (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    ticket_no TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('PatientFeedback','Maintenance','IT','Biomedical','BillingQuery','Safety')),
    priority TEXT NOT NULL DEFAULT 'Medium' CHECK (priority IN ('Low','Medium','High','Critical')),
    location TEXT NOT NULL DEFAULT '',
    subject TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    assigned_to TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Open' CHECK (status IN ('Open','InProgress','Resolved','Closed')),
    sla_due_at TIMESTAMPTZ,
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, ticket_no)
);

-- 9. Hospital Circulars, Notices & Broadcasts
CREATE TABLE IF NOT EXISTS hospital_notices (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    audience TEXT NOT NULL DEFAULT 'AllStaff' CHECK (audience IN ('AllStaff','Doctors','Nursing','FrontDesk','FieldOps')),
    priority TEXT NOT NULL DEFAULT 'Normal' CHECK (priority IN ('Normal','Urgent','Critical')),
    published_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 10. Alert & Notification Channel Policies
CREATE TABLE IF NOT EXISTS alert_policies (
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    event_key TEXT NOT NULL,
    channels JSONB NOT NULL DEFAULT '{"fcm":true,"whatsapp":false,"sms":false}'::jsonb,
    quiet_hours_bypass BOOLEAN NOT NULL DEFAULT FALSE,
    monthly_cap INT NOT NULL DEFAULT 5000,
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, event_key)
);

-- 11. Petty Cash & Purchase Approval Expense Vouchers (dual approval)
CREATE TABLE IF NOT EXISTS expense_vouchers (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    voucher_no TEXT NOT NULL,
    vendor_name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'Supplies',
    amount_paise BIGINT NOT NULL CHECK (amount_paise > 0),
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Approved','Rejected','Paid')),
    requested_by TEXT NOT NULL,
    approved_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, voucher_no)
);

-- 12. Automated WhatsApp / Follow-Up / Vaccine Reminder Schedules
CREATE TABLE IF NOT EXISTS reminder_schedules (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('Vaccine','IVFScan','FollowUp','AMCExpiry')),
    recipient_name TEXT NOT NULL,
    recipient_phone TEXT NOT NULL,
    message TEXT NOT NULL,
    due_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Sent','Skipped')),
    last_error TEXT NOT NULL DEFAULT '',
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Enable PostgreSQL Row-Level Security on all new Phase 2 tables
DO $$
DECLARE
    tbl TEXT;
    new_rls TEXT[] := ARRAY[
        'role_permissions','nursing_vitals','mar_entries','biomedical_assets',
        'helpdesk_tickets','hospital_notices','alert_policies','expense_vouchers','reminder_schedules'
    ];
BEGIN
    FOREACH tbl IN ARRAY new_rls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
    END LOOP;
END $$;
`,
	},
	{
		version: 8,
		name:    "non_superuser_vaidya_app_role",
		sql: `
-- Create dedicated non-superuser runtime role (NOBYPASSRLS) so PostgreSQL physically enforces RLS.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'vaidya_app') THEN
        CREATE ROLE vaidya_app LOGIN PASSWORD 'vaidya_app_local_change_me'
            NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE;
    END IF;
END $$;
GRANT USAGE ON SCHEMA public TO vaidya_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO vaidya_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO vaidya_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO vaidya_app;
`,
	},
	{
		version: 9,
		name:    "safe_rls_nullif_policies",
		sql: `
-- PostgreSQL OR does not guarantee short-circuit evaluation; use NULLIF(..., '')::uuid
-- so pooled non-superuser connections where set_config('app.tenant_id', ..., true) reverts
-- to '' never fail with SQLSTATE 22P02 (invalid input syntax for type uuid: "").
DO $$
DECLARE
    rec RECORD;
BEGIN
    FOR rec IN SELECT tablename FROM pg_policies WHERE schemaname = 'public' AND policyname = 'tenant_isolation' LOOP
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', rec.tablename);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            rec.tablename
        );
    END LOOP;
END $$;
`,
	},
	{
		version: 10,
		name:    "phase3_claims_care_items",
		sql: `
-- Split-billing & MJPJAY/TPA claim pipeline columns on invoices
ALTER TABLE invoices
    ADD COLUMN IF NOT EXISTS patient_share_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS payer_share_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS claim_stage TEXT NOT NULL DEFAULT 'None'
        CHECK (claim_stage IN ('None','PreAuth','Query','Approved','Settled','Rejected')),
    ADD COLUMN IF NOT EXISTS preauth_no TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS claim_notes TEXT NOT NULL DEFAULT '';

-- Live Consumer App care items (Vaccination Tracker, Pill Reminders, Family ABHA Cards)
CREATE TABLE IF NOT EXISTS consumer_care_items (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    owner_username TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('Vaccine','PillReminder','ABHACard')),
    member_name TEXT NOT NULL DEFAULT 'Self',
    title TEXT NOT NULL,
    schedule_info TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Due','Completed')),
    meta JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE consumer_care_items ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON consumer_care_items;
CREATE POLICY tenant_isolation ON consumer_care_items
    USING (NULLIF(current_setting('app.tenant_id', true), '') IS NULL OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
GRANT SELECT, INSERT, UPDATE, DELETE ON consumer_care_items TO vaidya_app;
GRANT USAGE, SELECT ON SEQUENCE consumer_care_items_id_seq TO vaidya_app;
`,
	},
	{
		version: 11,
		name:    "phase4_canteen_pharmacy_orders",
		sql: `
-- Canteen Menu & Rates
CREATE TABLE IF NOT EXISTS canteen_menu_items (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'Lunch' CHECK (category IN ('Breakfast','Lunch','Dinner','Diet','Beverage','Snack')),
    diet_tag TEXT NOT NULL DEFAULT 'Normal',
    price_paise BIGINT NOT NULL DEFAULT 0,
    available BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Kitchen Grocery, Vegetable & Raw Material Stock
CREATE TABLE IF NOT EXISTS canteen_inventory (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    item_name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'Groceries' CHECK (category IN ('Vegetables','Groceries','Dairy','Gas','Packaging','Other')),
    quantity NUMERIC(10,2) NOT NULL DEFAULT 0,
    unit TEXT NOT NULL DEFAULT 'kg',
    reorder_level NUMERIC(10,2) NOT NULL DEFAULT 5,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Kitchen Supplier Orders (Groceries, Vegetables, Dairy, etc.)
CREATE TABLE IF NOT EXISTS canteen_purchases (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    vendor_name TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'Vegetables',
    item_summary TEXT NOT NULL,
    total_paise BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Ordered','Received','Cancelled')),
    ordered_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Canteen Staff & Shift Attendance
CREATE TABLE IF NOT EXISTS canteen_staff (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    full_name TEXT NOT NULL,
    role_title TEXT NOT NULL DEFAULT 'Cook',
    shift_name TEXT NOT NULL DEFAULT 'Morning',
    phone TEXT NOT NULL DEFAULT '',
    attendance_status TEXT NOT NULL DEFAULT 'Present' CHECK (attendance_status IN ('Present','Absent','Off')),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Pharmacy Orders & Patient Prescription Uploads (Full CRUD + History)
CREATE TABLE IF NOT EXISTS pharmacy_orders (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    order_no TEXT NOT NULL,
    patient_name TEXT NOT NULL,
    patient_phone TEXT NOT NULL DEFAULT '',
    doctor_name TEXT NOT NULL DEFAULT '',
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    total_paise BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Draft','Pending','Dispensed','Cancelled')),
    prescription_file_id BIGINT REFERENCES uploaded_documents(id) ON DELETE SET NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, order_no)
);

DO $$
DECLARE
    tbl TEXT;
    p4_tables TEXT[] := ARRAY['canteen_menu_items','canteen_inventory','canteen_purchases','canteen_staff','pharmacy_orders'];
BEGIN
    FOREACH tbl IN ARRAY p4_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON SEQUENCE canteen_menu_items_id_seq, canteen_inventory_id_seq, canteen_purchases_id_seq, canteen_staff_id_seq, pharmacy_orders_id_seq TO vaidya_app;
`,
	},
	{
		version: 12,
		name:    "wave1_doctor_pharmacy_pro",
		sql: `
-- Doctor Desk Pro
ALTER TABLE opd_visits
    ADD COLUMN IF NOT EXISTS icd10_code TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS sent_to_pharmacy BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS doctor_schedules (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    doctor_username TEXT NOT NULL,
    day_of_week TEXT NOT NULL DEFAULT 'Mon',
    start_time TEXT NOT NULL DEFAULT '10:00',
    end_time TEXT NOT NULL DEFAULT '14:00',
    slot_minutes INT NOT NULL DEFAULT 15,
    opd_fee_paise BIGINT NOT NULL DEFAULT 50000,
    is_leave BOOLEAN NOT NULL DEFAULT FALSE,
    leave_note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rx_templates (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    diagnosis TEXT NOT NULL DEFAULT '',
    icd10_code TEXT NOT NULL DEFAULT '',
    medicines JSONB NOT NULL DEFAULT '[]'::jsonb,
    lab_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cross_consult_requests (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id BIGINT REFERENCES patients(id),
    from_doctor TEXT NOT NULL,
    to_doctor TEXT NOT NULL,
    department TEXT NOT NULL DEFAULT '',
    reason TEXT NOT NULL,
    response TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Requested' CHECK (status IN ('Requested','Seen','Closed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ipd_progress_notes (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    admission_id BIGINT NOT NULL REFERENCES ipd_admissions(id) ON DELETE CASCADE,
    author_username TEXT NOT NULL,
    note_text TEXT NOT NULL,
    plan_text TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Pharmacy ERP Pro
CREATE TABLE IF NOT EXISTS pharmacy_grn (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    grn_no TEXT NOT NULL,
    vendor_name TEXT NOT NULL,
    invoice_no TEXT NOT NULL DEFAULT '',
    drug_name TEXT NOT NULL,
    generic_name TEXT NOT NULL DEFAULT '',
    batch_number TEXT NOT NULL,
    expiry_date DATE NOT NULL,
    qty INT NOT NULL DEFAULT 0,
    free_qty INT NOT NULL DEFAULT 0,
    ptr_paise BIGINT NOT NULL DEFAULT 0,
    mrp_paise BIGINT NOT NULL DEFAULT 0,
    gst_percent NUMERIC(5,2) NOT NULL DEFAULT 12.00,
    total_paise BIGINT NOT NULL DEFAULT 0,
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pharmacy_returns (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    return_no TEXT NOT NULL,
    patient_name TEXT NOT NULL,
    drug_name TEXT NOT NULL,
    batch_number TEXT NOT NULL DEFAULT '',
    qty INT NOT NULL DEFAULT 1,
    refund_paise BIGINT NOT NULL DEFAULT 0,
    restocked BOOLEAN NOT NULL DEFAULT TRUE,
    reason TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pharmacy_stock_transfers (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    transfer_no TEXT NOT NULL,
    from_store TEXT NOT NULL DEFAULT 'MainPharmacy',
    to_store TEXT NOT NULL DEFAULT 'IPDPharmacy',
    drug_name TEXT NOT NULL,
    batch_number TEXT NOT NULL DEFAULT '',
    qty INT NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'Transferred' CHECK (status IN ('Requested','Transferred','Received')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Wave 2: Canteen Pro, Blood Bank, Emergency/MLC, CSSD
CREATE TABLE IF NOT EXISTS canteen_recipes (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    menu_item_name TEXT NOT NULL,
    ingredient_name TEXT NOT NULL,
    qty_per_plate NUMERIC(10,3) NOT NULL DEFAULT 0.1,
    unit TEXT NOT NULL DEFAULT 'kg',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS blood_donors (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    donor_name TEXT NOT NULL,
    phone TEXT NOT NULL DEFAULT '',
    blood_group TEXT NOT NULL,
    age INT NOT NULL DEFAULT 25,
    last_donated DATE,
    screening_status TEXT NOT NULL DEFAULT 'Cleared' CHECK (screening_status IN ('Pending','Cleared','Deferred')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS blood_inventory (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    bag_code TEXT NOT NULL,
    blood_group TEXT NOT NULL,
    component TEXT NOT NULL DEFAULT 'PRBC' CHECK (component IN ('WholeBlood','PRBC','FFP','Platelets','Cryo')),
    units INT NOT NULL DEFAULT 1,
    expiry_date DATE NOT NULL,
    screened_safe BOOLEAN NOT NULL DEFAULT TRUE,
    status TEXT NOT NULL DEFAULT 'Available' CHECK (status IN ('Available','Reserved','Issued','Discarded','Expired')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS blood_issues (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    bag_id BIGINT REFERENCES blood_inventory(id) ON DELETE SET NULL,
    bag_code TEXT NOT NULL,
    blood_group TEXT NOT NULL,
    patient_name TEXT NOT NULL,
    cross_match_status TEXT NOT NULL DEFAULT 'Compatible',
    issued_by TEXT NOT NULL DEFAULT '',
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS emergency_cases (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    case_no TEXT NOT NULL,
    patient_name TEXT NOT NULL,
    age_gender TEXT NOT NULL DEFAULT 'Unknown',
    phone TEXT NOT NULL DEFAULT '',
    triage_level TEXT NOT NULL DEFAULT 'Yellow' CHECK (triage_level IN ('Red','Yellow','Green','Black')),
    chief_complaint TEXT NOT NULL DEFAULT '',
    is_mlc BOOLEAN NOT NULL DEFAULT FALSE,
    police_station TEXT NOT NULL DEFAULT '',
    mlc_number TEXT NOT NULL DEFAULT '',
    brought_by TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Admitted','TransferredToOT','Discharged','Expired')),
    attending_doctor TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cssd_cycles (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    batch_code TEXT NOT NULL,
    tray_code TEXT NOT NULL,
    autoclave_no TEXT NOT NULL DEFAULT 'AC-1',
    temp_celsius INT NOT NULL DEFAULT 134,
    duration_min INT NOT NULL DEFAULT 30,
    indicator_status TEXT NOT NULL DEFAULT 'Pass' CHECK (indicator_status IN ('Pending','Pass','Fail')),
    tray_status TEXT NOT NULL DEFAULT 'Autoclaved' CHECK (tray_status IN ('Dirty','Washing','Autoclaved','Issued')),
    issued_to_ot TEXT NOT NULL DEFAULT '',
    operator_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Wave 3: Central Stores/Linen, HR Payroll & Leave, Cash Shift Handover, Advance Deposits, Digital Consent
CREATE TABLE IF NOT EXISTS store_items (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    store_type TEXT NOT NULL DEFAULT 'Surgical' CHECK (store_type IN ('Surgical','General','Linen','Engineering')),
    item_code TEXT NOT NULL,
    item_name TEXT NOT NULL,
    quantity INT NOT NULL DEFAULT 0,
    unit TEXT NOT NULL DEFAULT 'pcs',
    reorder_level INT NOT NULL DEFAULT 10,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS store_movements (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    item_id BIGINT REFERENCES store_items(id) ON DELETE CASCADE,
    item_name TEXT NOT NULL,
    store_type TEXT NOT NULL,
    action TEXT NOT NULL CHECK (action IN ('Issued','Received','SentToWash','ReturnedClean','Condemned')),
    department TEXT NOT NULL DEFAULT '',
    qty INT NOT NULL DEFAULT 1,
    notes TEXT NOT NULL DEFAULT '',
    actor_username TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS staff_leaves (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_username TEXT NOT NULL,
    employee_name TEXT NOT NULL,
    leave_type TEXT NOT NULL DEFAULT 'Casual' CHECK (leave_type IN ('Casual','Sick','Earned','Unpaid')),
    from_date DATE NOT NULL,
    to_date DATE NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Approved','Rejected')),
    decided_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payroll_runs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    payroll_month TEXT NOT NULL,
    employee_name TEXT NOT NULL,
    role_name TEXT NOT NULL DEFAULT '',
    gross_paise BIGINT NOT NULL DEFAULT 0,
    pf_paise BIGINT NOT NULL DEFAULT 0,
    esic_paise BIGINT NOT NULL DEFAULT 0,
    pt_paise BIGINT NOT NULL DEFAULT 0,
    canteen_deduct_paise BIGINT NOT NULL DEFAULT 0,
    net_paise BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft','Approved','Paid')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cash_shifts (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    cashier_username TEXT NOT NULL,
    shift_name TEXT NOT NULL DEFAULT 'Morning',
    opening_float_paise BIGINT NOT NULL DEFAULT 0,
    cash_collected_paise BIGINT NOT NULL DEFAULT 0,
    upi_collected_paise BIGINT NOT NULL DEFAULT 0,
    card_collected_paise BIGINT NOT NULL DEFAULT 0,
    denominations JSONB NOT NULL DEFAULT '{}'::jsonb,
    closing_cash_paise BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Open' CHECK (status IN ('Open','HandedOver')),
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS patient_deposits (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id BIGINT REFERENCES patients(id),
    patient_name TEXT NOT NULL,
    receipt_no TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'Deposit' CHECK (kind IN ('Deposit','Refund','Adjusted')),
    mode TEXT NOT NULL DEFAULT 'UPI',
    amount_paise BIGINT NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS consent_records (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_id BIGINT REFERENCES patients(id),
    patient_name TEXT NOT NULL,
    consent_type TEXT NOT NULL DEFAULT 'Admission',
    signed_by_name TEXT NOT NULL,
    signature_data TEXT NOT NULL DEFAULT '',
    recorded_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
DECLARE
    tbl TEXT;
    all_new TEXT[] := ARRAY[
        'doctor_schedules','rx_templates','cross_consult_requests','ipd_progress_notes',
        'pharmacy_grn','pharmacy_returns','pharmacy_stock_transfers',
        'canteen_recipes','blood_donors','blood_inventory','blood_issues',
        'emergency_cases','cssd_cycles',
        'store_items','store_movements','staff_leaves','payroll_runs',
        'cash_shifts','patient_deposits','consent_records'
    ];
BEGIN
    FOREACH tbl IN ARRAY all_new LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
`,
	},
	{
		version: 13,
		name:    "hr_payroll_multipage_all_enhancements",
		sql: `
-- Per-tenant Hospital Admin Payroll Settings (Separate vs Combined + Global Formula Rules)
CREATE TABLE IF NOT EXISTS hr_payroll_settings (
    tenant_id UUID PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    canteen_mode TEXT NOT NULL DEFAULT 'separate' CHECK (canteen_mode IN ('separate','combined')),
    pathology_mode TEXT NOT NULL DEFAULT 'separate' CHECK (pathology_mode IN ('separate','combined')),
    pharmacy_mode TEXT NOT NULL DEFAULT 'separate' CHECK (pharmacy_mode IN ('separate','combined')),
    pf_rate_pct NUMERIC(5,2) NOT NULL DEFAULT 12.00,
    esic_rate_pct NUMERIC(5,2) NOT NULL DEFAULT 0.75,
    esic_gross_ceiling_paise BIGINT NOT NULL DEFAULT 2100000,
    pt_amount_paise BIGINT NOT NULL DEFAULT 20000,
    pt_min_gross_paise BIGINT NOT NULL DEFAULT 1000000,
    ot_multiplier NUMERIC(4,2) NOT NULL DEFAULT 1.50,
    standard_work_hours NUMERIC(4,2) NOT NULL DEFAULT 8.00,
    grace_minutes INT NOT NULL DEFAULT 15,
    late_marks_per_half_day INT NOT NULL DEFAULT 3,
    night_allowance_paise BIGINT NOT NULL DEFAULT 20000,
    tds_doctor_pct NUMERIC(5,2) NOT NULL DEFAULT 10.00,
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Unified Employee Master covering Doctors, RMOs, Sisters, Brothers, OT Sisters/Brothers,
-- Pathology, Radiology, Pharmacy/Medical, Canteen, Billing, Front Office, Security & Housekeeping
CREATE TABLE IF NOT EXISTS staff_employees (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_code TEXT NOT NULL,
    biometric_id TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    full_name TEXT NOT NULL,
    payroll_unit TEXT NOT NULL DEFAULT 'Hospital' CHECK (payroll_unit IN ('Hospital','Canteen','Pathology','Pharmacy')),
    department TEXT NOT NULL DEFAULT 'Nursing',
    designation TEXT NOT NULL DEFAULT 'Staff Nurse (Sister)',
    shift_name TEXT NOT NULL DEFAULT 'Morning' CHECK (shift_name IN ('Morning','Evening','Night','Rotating')),
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    bank_account_no TEXT NOT NULL DEFAULT '',
    ifsc_code TEXT NOT NULL DEFAULT '',
    pan_no TEXT NOT NULL DEFAULT '',
    uan_no TEXT NOT NULL DEFAULT '',
    base_salary_paise BIGINT NOT NULL DEFAULT 0,
    hra_paise BIGINT NOT NULL DEFAULT 0,
    allowance_paise BIGINT NOT NULL DEFAULT 0,
    pf_applicable BOOLEAN NOT NULL DEFAULT TRUE,
    esic_applicable BOOLEAN NOT NULL DEFAULT TRUE,
    pt_applicable BOOLEAN NOT NULL DEFAULT TRUE,
    pf_rate_override NUMERIC(5,2),
    esic_rate_override NUMERIC(5,2),
    pt_amount_override_paise BIGINT,
    ot_multiplier_override NUMERIC(4,2),
    tds_applicable BOOLEAN NOT NULL DEFAULT FALSE,
    canteen_staff_id BIGINT REFERENCES canteen_staff(id) ON DELETE SET NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    joined_on DATE DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, employee_code)
);

-- Daily Shift & Biometric Attendance Register (supports double-shift 16h, late marks, night duty & lock)
CREATE TABLE IF NOT EXISTS staff_attendance (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id BIGINT NOT NULL REFERENCES staff_employees(id) ON DELETE CASCADE,
    attendance_date DATE NOT NULL DEFAULT CURRENT_DATE,
    shift_name TEXT NOT NULL DEFAULT 'Morning',
    status TEXT NOT NULL DEFAULT 'Present' CHECK (status IN ('Present','Absent','HalfDay','Leave','WeekOff')),
    check_in_time TEXT NOT NULL DEFAULT '',
    check_out_time TEXT NOT NULL DEFAULT '',
    late_minutes INT NOT NULL DEFAULT 0,
    is_late BOOLEAN NOT NULL DEFAULT FALSE,
    is_night_shift BOOLEAN NOT NULL DEFAULT FALSE,
    is_double_shift BOOLEAN NOT NULL DEFAULT FALSE,
    overtime_hours NUMERIC(5,2) NOT NULL DEFAULT 0,
    source TEXT NOT NULL DEFAULT 'Manual' CHECK (source IN ('Manual','Biometric','ADMS','LeaveAuto','CanteenSync')),
    locked BOOLEAN NOT NULL DEFAULT FALSE,
    marked_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, employee_id, attendance_date)
);

-- Raw punch feed from eSSL / ZKTeco / BioMax ADMS push webhook or CSV import
CREATE TABLE IF NOT EXISTS biometric_punches (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    biometric_id TEXT NOT NULL,
    device_sn TEXT NOT NULL DEFAULT 'ADMS-1',
    punch_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    punch_type TEXT NOT NULL DEFAULT 'IN',
    raw_payload TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Employee Advances & Loan EMI Deduction Tracker
CREATE TABLE IF NOT EXISTS staff_advances_loans (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id BIGINT NOT NULL REFERENCES staff_employees(id) ON DELETE CASCADE,
    kind TEXT NOT NULL DEFAULT 'Advance' CHECK (kind IN ('Advance','Loan')),
    principal_paise BIGINT NOT NULL DEFAULT 0,
    monthly_emi_paise BIGINT NOT NULL DEFAULT 0,
    remaining_paise BIGINT NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Closed')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Employee Document Vault & License / Vaccination Expiry Alerts
CREATE TABLE IF NOT EXISTS employee_documents (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id BIGINT NOT NULL REFERENCES staff_employees(id) ON DELETE CASCADE,
    doc_type TEXT NOT NULL CHECK (doc_type IN ('MNC_Reg','MMC_Reg','PharmacyLicense','Aadhaar','PAN','PoliceVerification','HepBVaccine','Contract','Other')),
    doc_number TEXT NOT NULL DEFAULT '',
    expiry_date DATE,
    file_id BIGINT REFERENCES uploaded_documents(id) ON DELETE SET NULL,
    verified BOOLEAN NOT NULL DEFAULT TRUE,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Bonus, Gratuity, Leave Encashment & Full-and-Final (F&F) Settlements
CREATE TABLE IF NOT EXISTS ff_settlements (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id BIGINT NOT NULL REFERENCES staff_employees(id) ON DELETE CASCADE,
    kind TEXT NOT NULL DEFAULT 'Bonus' CHECK (kind IN ('Bonus','DiwaliBonus','Gratuity','LeaveEncashment','FullAndFinal')),
    gross_paise BIGINT NOT NULL DEFAULT 0,
    recovery_paise BIGINT NOT NULL DEFAULT 0,
    net_paise BIGINT NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Draft' CHECK (status IN ('Draft','Approved','Paid')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Extend payroll_runs with full formula audit fields, lock, TDS, advances, night shift & share timestamp
ALTER TABLE payroll_runs
    ADD COLUMN IF NOT EXISTS employee_id BIGINT REFERENCES staff_employees(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS payroll_unit TEXT NOT NULL DEFAULT 'Hospital',
    ADD COLUMN IF NOT EXISTS department TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS total_days NUMERIC(5,1) NOT NULL DEFAULT 30,
    ADD COLUMN IF NOT EXISTS days_present NUMERIC(5,1) NOT NULL DEFAULT 30,
    ADD COLUMN IF NOT EXISTS days_absent NUMERIC(5,1) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS late_deduct_days NUMERIC(5,1) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS night_shifts INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS night_allowance_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS overtime_hours NUMERIC(6,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS overtime_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS doctor_share_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS tds_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS advance_deduct_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS bonus_paise BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS pf_applied_pct NUMERIC(5,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS esic_applied_pct NUMERIC(5,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS locked BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS unlock_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS slip_sent_at TIMESTAMPTZ;

CREATE UNIQUE INDEX IF NOT EXISTS payroll_runs_tenant_emp_month_uidx
    ON payroll_runs (tenant_id, employee_id, payroll_month)
    WHERE employee_id IS NOT NULL;

DO $$
DECLARE
    tbl TEXT;
    hr_tbls TEXT[] := ARRAY[
        'hr_payroll_settings','staff_employees','staff_attendance',
        'biometric_punches','staff_advances_loans','employee_documents','ff_settlements'
    ];
BEGIN
    FOREACH tbl IN ARRAY hr_tbls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
`,
	},
	{
		version: 14,
		name:    "subroles_history_roster_holidays_revisions_wastage_shortbook_audit",
		sql: `
-- 1. Department sub-roles on user_accounts and staff_employees
ALTER TABLE user_accounts ADD COLUMN IF NOT EXISTS sub_role TEXT NOT NULL DEFAULT '';
ALTER TABLE staff_employees ADD COLUMN IF NOT EXISTS sub_role TEXT NOT NULL DEFAULT '';

-- 2. Weekly Shift Roster Planner
CREATE TABLE IF NOT EXISTS shift_roster (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id BIGINT NOT NULL REFERENCES staff_employees(id) ON DELETE CASCADE,
    roster_date DATE NOT NULL,
    shift_name TEXT NOT NULL DEFAULT 'Morning' CHECK (shift_name IN ('Morning','Evening','Night','WeekOff','Holiday')),
    notes TEXT NOT NULL DEFAULT '',
    planned_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, employee_id, roster_date)
);

-- 3. Hospital Holiday & Festival Calendar (paid holidays)
CREATE TABLE IF NOT EXISTS hospital_holidays (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    holiday_date DATE NOT NULL,
    name TEXT NOT NULL,
    holiday_type TEXT NOT NULL DEFAULT 'Public' CHECK (holiday_type IN ('Public','Festival','Hospital')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, holiday_date)
);

-- 4. Salary Revision & Increment History
CREATE TABLE IF NOT EXISTS salary_revisions (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id BIGINT NOT NULL REFERENCES staff_employees(id) ON DELETE CASCADE,
    effective_date DATE NOT NULL DEFAULT CURRENT_DATE,
    old_gross_paise BIGINT NOT NULL DEFAULT 0,
    new_gross_paise BIGINT NOT NULL DEFAULT 0,
    new_base_paise BIGINT NOT NULL DEFAULT 0,
    new_hra_paise BIGINT NOT NULL DEFAULT 0,
    new_allowance_paise BIGINT NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT 'Annual Increment',
    changed_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 5. Canteen Daily Wastage & Spoilage Log
CREATE TABLE IF NOT EXISTS canteen_wastage (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    waste_date DATE NOT NULL DEFAULT CURRENT_DATE,
    item_name TEXT NOT NULL,
    quantity NUMERIC(10,2) NOT NULL DEFAULT 1,
    unit TEXT NOT NULL DEFAULT 'kg',
    est_loss_paise BIGINT NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT 'Leftover',
    recorded_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. Pharmacy Short-Book (Out-of-Stock / Requested Medicines Wish-List)
CREATE TABLE IF NOT EXISTS pharmacy_short_book (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    drug_name TEXT NOT NULL,
    generic_name TEXT NOT NULL DEFAULT '',
    requested_qty INT NOT NULL DEFAULT 10,
    requested_by TEXT NOT NULL DEFAULT '',
    priority TEXT NOT NULL DEFAULT 'Normal' CHECK (priority IN ('Low','Normal','Urgent')),
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Ordered','Received')),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. Admin Activity & Security Audit Logs
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    actor_username TEXT NOT NULL DEFAULT '',
    actor_role TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id TEXT NOT NULL DEFAULT '',
    details TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS audit_logs_tenant_created_idx ON audit_logs (tenant_id, created_at DESC);

DO $$
DECLARE
    tbl TEXT;
    v14_tbls TEXT[] := ARRAY[
        'shift_roster','hospital_holidays','salary_revisions',
        'canteen_wastage','pharmacy_short_book','audit_logs'
    ];
BEGIN
    FOREACH tbl IN ARRAY v14_tbls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
`,
	},
	{
		version: 15,
		name:    "v15_enterprise_parity_tariffs_incidents_branding_saas",
		sql: `
-- 1. Tariff & Surgery Package Rate Master (matches Akhil Miracle HIS & Palash)
CREATE TABLE IF NOT EXISTS hospital_tariffs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    item_code TEXT NOT NULL,
    category TEXT NOT NULL DEFAULT 'OPD' CHECK (category IN ('OPD','Bed','Lab','Radiology','SurgeryPackage','Procedure','ICU')),
    name TEXT NOT NULL,
    self_rate_paise BIGINT NOT NULL DEFAULT 0,
    tpa_rate_paise BIGINT NOT NULL DEFAULT 0,
    mjpjay_rate_paise BIGINT NOT NULL DEFAULT 0,
    ward_category TEXT NOT NULL DEFAULT 'All',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, item_code)
);

-- 2. NABH / NABL / JCI Quality & Incident Reporting Register
CREATE TABLE IF NOT EXISTS quality_incidents (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    incident_no TEXT NOT NULL,
    incident_date DATE NOT NULL DEFAULT CURRENT_DATE,
    category TEXT NOT NULL DEFAULT 'MedicationError' CHECK (category IN ('MedicationError','NeedleStick','PatientFall','Infection','EquipmentFailure','NearMiss','Complaint')),
    severity TEXT NOT NULL DEFAULT 'Low' CHECK (severity IN ('Low','Moderate','High','Sentinel')),
    department TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL,
    capa_notes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Open' CHECK (status IN ('Open','Investigating','Closed')),
    reported_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Hospital Branding & Printable Letterhead Settings
CREATE TABLE IF NOT EXISTS hospital_branding (
    tenant_id UUID PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    tagline TEXT NOT NULL DEFAULT 'Compassionate Multispecialty Care',
    address TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    gstin TEXT NOT NULL DEFAULT '',
    nabh_number TEXT NOT NULL DEFAULT '',
    brand_color TEXT NOT NULL DEFAULT '#0f766e',
    logo_data_url TEXT NOT NULL DEFAULT '',
    footer_note TEXT NOT NULL DEFAULT 'Get well soon · Computer-generated document',
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. SaaS SuperAdmin Subscription Plans, Quotas & Feature Flags
CREATE TABLE IF NOT EXISTS saas_subscriptions (
    tenant_id UUID PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    plan_name TEXT NOT NULL DEFAULT 'Pro' CHECK (plan_name IN ('Starter','Pro','Enterprise')),
    mrr_paise BIGINT NOT NULL DEFAULT 2500000,
    max_beds INT NOT NULL DEFAULT 150,
    max_users INT NOT NULL DEFAULT 200,
    ai_monthly_quota INT NOT NULL DEFAULT 5000,
    renewal_date DATE DEFAULT (CURRENT_DATE + 365),
    feature_flags JSONB NOT NULL DEFAULT '{"canteen":true,"blood_bank":true,"biometric":true,"whatsapp_bot":true,"kiosk":true,"specialties":true}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
DECLARE
    tbl TEXT;
    v15_tbls TEXT[] := ARRAY['hospital_tariffs','quality_incidents','hospital_branding','saas_subscriptions'];
BEGIN
    FOREACH tbl IN ARRAY v15_tbls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
`,
	},
	{
		version: 16,
		name:    "v16_complete_hospital_os_12_ops_tables",
		sql: `
-- 1. Medical Gas Pipeline (MGPS) & Oxygen Cylinder Logs
CREATE TABLE IF NOT EXISTS mgps_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    log_date DATE NOT NULL DEFAULT CURRENT_DATE,
    gas_type TEXT NOT NULL DEFAULT 'O2' CHECK (gas_type IN ('O2','N2O','Air','Vacuum','CO2')),
    manifold_psi NUMERIC(6,1) NOT NULL DEFAULT 58.0,
    jumbo_full INT NOT NULL DEFAULT 0,
    jumbo_empty INT NOT NULL DEFAULT 0,
    d_type_full INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Normal' CHECK (status IN ('Normal','Low','RefillOrdered','Critical')),
    notes TEXT NOT NULL DEFAULT '',
    logged_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Death & Mortuary Register (Form 4/4A MCCD)
CREATE TABLE IF NOT EXISTS mortuary_register (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    reg_no TEXT NOT NULL,
    patient_name TEXT NOT NULL,
    death_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cause_icd10 TEXT NOT NULL DEFAULT '',
    mccd_issued BOOLEAN NOT NULL DEFAULT FALSE,
    is_mlc BOOLEAN NOT NULL DEFAULT FALSE,
    police_noc_received BOOLEAN NOT NULL DEFAULT FALSE,
    freezer_slot TEXT NOT NULL DEFAULT '',
    released_to TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'InMortuary' CHECK (status IN ('InMortuary','Released','HandedToPolice')),
    recorded_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Infection Control (HICC / HAI Surveillance)
CREATE TABLE IF NOT EXISTS hai_surveillance (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    report_month TEXT NOT NULL,
    ward_name TEXT NOT NULL DEFAULT 'ICU',
    indicator TEXT NOT NULL DEFAULT 'HandHygiene' CHECK (indicator IN ('CLABSI','CAUTI','VAP','SSI','HandHygiene','NeedleStick')),
    events_count INT NOT NULL DEFAULT 0,
    device_days INT NOT NULL DEFAULT 100,
    rate_value NUMERIC(6,2) NOT NULL DEFAULT 0,
    notes TEXT NOT NULL DEFAULT '',
    recorded_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. On-Call Doctor Duty Board
CREATE TABLE IF NOT EXISTS oncall_roster (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    duty_date DATE NOT NULL DEFAULT CURRENT_DATE,
    department TEXT NOT NULL,
    doctor_name TEXT NOT NULL,
    phone TEXT NOT NULL DEFAULT '',
    shift_label TEXT NOT NULL DEFAULT 'Night On-Call',
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Backup','Swapped')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 5. Patient Transport / Porter Dispatch
CREATE TABLE IF NOT EXISTS porter_tasks (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_name TEXT NOT NULL,
    from_location TEXT NOT NULL,
    to_location TEXT NOT NULL,
    transport_mode TEXT NOT NULL DEFAULT 'Wheelchair' CHECK (transport_mode IN ('Wheelchair','Stretcher','Bed','OxygenTrolley')),
    assigned_to TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Requested' CHECK (status IN ('Requested','InTransit','Completed')),
    requested_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. Purchase RFQ & 3-Quote Vendor Comparison
CREATE TABLE IF NOT EXISTS purchase_rfqs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    rfq_no TEXT NOT NULL,
    item_summary TEXT NOT NULL,
    vendor_1 TEXT NOT NULL DEFAULT '',
    quote_1_paise BIGINT NOT NULL DEFAULT 0,
    vendor_2 TEXT NOT NULL DEFAULT '',
    quote_2_paise BIGINT NOT NULL DEFAULT 0,
    vendor_3 TEXT NOT NULL DEFAULT '',
    quote_3_paise BIGINT NOT NULL DEFAULT 0,
    selected_vendor TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Open' CHECK (status IN ('Open','Awarded','ConvertedPO')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. Statutory Hospital License Vault (Fire NOC, MPCB, AERB, Lift, NDPS, Blood Bank)
CREATE TABLE IF NOT EXISTS hospital_licenses (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    license_name TEXT NOT NULL,
    authority TEXT NOT NULL DEFAULT '',
    license_no TEXT NOT NULL DEFAULT '',
    valid_until DATE,
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','ExpiringSoon','Expired','RenewalInProgress')),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 8. Shift-to-Shift SBAR Handover Notes
CREATE TABLE IF NOT EXISTS sbar_handovers (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    ward_name TEXT NOT NULL DEFAULT 'ICU',
    patient_name TEXT NOT NULL,
    situation TEXT NOT NULL,
    background TEXT NOT NULL DEFAULT '',
    assessment TEXT NOT NULL DEFAULT '',
    recommendation TEXT NOT NULL DEFAULT '',
    from_staff TEXT NOT NULL DEFAULT '',
    acknowledged_by TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Acknowledged')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 9. Corporate Tie-Up, Camp & Referral CRM
CREATE TABLE IF NOT EXISTS crm_campaigns (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind TEXT NOT NULL DEFAULT 'HealthCamp' CHECK (kind IN ('HealthCamp','CorporateMOU','GPReferral','DigitalLead')),
    title TEXT NOT NULL,
    partner_name TEXT NOT NULL DEFAULT '',
    campaign_date DATE DEFAULT CURRENT_DATE,
    leads_count INT NOT NULL DEFAULT 0,
    converted_opd INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Planned','Active','Completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 10. Discharge Feedback, NPS & Google Review Booster
CREATE TABLE IF NOT EXISTS patient_feedback (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_name TEXT NOT NULL,
    department TEXT NOT NULL DEFAULT 'IPD',
    rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comments TEXT NOT NULL DEFAULT '',
    pro_followup_status TEXT NOT NULL DEFAULT 'None' CHECK (pro_followup_status IN ('None','Escalated','Resolved','GoogleReviewSent')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 11. PMJAY / CMRF / Hospital Charity Trust Fund
CREATE TABLE IF NOT EXISTS charity_cases (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    patient_name TEXT NOT NULL,
    scheme TEXT NOT NULL DEFAULT 'PMJAY' CHECK (scheme IN ('PMJAY','MJPJAY','CMRF','HospitalTrust','StaffConcession')),
    bill_amount_paise BIGINT NOT NULL DEFAULT 0,
    concession_paise BIGINT NOT NULL DEFAULT 0,
    approved_by TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Approved','Rejected','Settled')),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 12. Ambulance Fleet Fitness & Equipment Log
CREATE TABLE IF NOT EXISTS fleet_vehicles (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    vehicle_no TEXT NOT NULL,
    vehicle_type TEXT NOT NULL DEFAULT 'ALS Ambulance',
    insurance_expiry DATE,
    puc_expiry DATE,
    fitness_expiry DATE,
    oxygen_ready BOOLEAN NOT NULL DEFAULT TRUE,
    aed_ready BOOLEAN NOT NULL DEFAULT TRUE,
    status TEXT NOT NULL DEFAULT 'Ready' CHECK (status IN ('Ready','OnTrip','Maintenance')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
DECLARE
    tbl TEXT;
    v16_tbls TEXT[] := ARRAY[
        'mgps_logs','mortuary_register','hai_surveillance','oncall_roster','porter_tasks',
        'purchase_rfqs','hospital_licenses','sbar_handovers','crm_campaigns',
        'patient_feedback','charity_cases','fleet_vehicles'
    ];
BEGIN
    FOREACH tbl IN ARRAY v16_tbls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
`,
	},
	{
		version: 17,
		name:    "v19_plans_specialty_requests_impersonation",
		sql: `
-- Editable SaaS plan catalog (single source of truth for UI, caps & upgrade checkout)
CREATE TABLE IF NOT EXISTS saas_plans (
    plan_key TEXT PRIMARY KEY,
    display_name TEXT NOT NULL,
    tagline TEXT NOT NULL DEFAULT '',
    monthly_inr NUMERIC(12,2) NOT NULL DEFAULT 0,
    annual_inr NUMERIC(12,2) NOT NULL DEFAULT 0,
    max_beds INT NOT NULL DEFAULT 30,
    max_users INT NOT NULL DEFAULT 25,
    max_specialties INT NOT NULL DEFAULT 3,
    ai_monthly_quota INT NOT NULL DEFAULT 1000,
    features JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INT NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO saas_plans (plan_key, display_name, tagline, monthly_inr, annual_inr, max_beds, max_users, max_specialties, ai_monthly_quota, features, sort_order)
VALUES
    ('Starter', 'Starter', 'Clinic & Small Nursing Home', 7500, 75000, 30, 25, 3, 1000,
     '["OPD, EMR, IPD & Billing","Basic Pharmacy Stock","Attendance Tracking","Patient Health Locker App","3 Specialty Packs Included","1,000 AI Calls / month"]'::jsonb, 1),
    ('Pro', 'Pro', 'Multi-Specialty Hospital', 14500, 145000, 100, 120, 10, 5000,
     '["Everything in Starter","Full Pharmacy POS & Canteen Suite","Formula Payroll & Biometric Sync","Core 6 Command Center Plus Modules","All 3 Mobile Apps + Lobby Kiosk","10 Specialty Packs Included","WhatsApp Bot & ABDM/FHIR R4"]'::jsonb, 2),
    ('Enterprise', 'Enterprise', 'Large & Multi-Branch Hospital Group', 25000, 250000, 9999, 9999, 18, 25000,
     '["Everything in Pro","Unlimited Beds & Staff Users","All 18 Specialty Packs Unlocked","All 12 Command Center Plus Modules","White-Label Mobile Apps & Domain","Dedicated SLA & Multi-Branch Rollup","25,000+ AI Calls / month (BYOK)"]'::jsonb, 3)
ON CONFLICT (plan_key) DO NOTHING;

-- Specialty Pack Enable Requests (Hospital Admin requests -> SuperAdmin approves/rejects)
CREATE TABLE IF NOT EXISTS specialty_pack_requests (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    pack_key TEXT NOT NULL,
    requested_by TEXT NOT NULL DEFAULT '',
    reason TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Approved','Rejected')),
    admin_note TEXT NOT NULL DEFAULT '',
    decided_by TEXT NOT NULL DEFAULT '',
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Subscription Upgrade Payment History (Razorpay / Sandbox)
CREATE TABLE IF NOT EXISTS subscription_payments (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plan_key TEXT NOT NULL,
    billing_cycle TEXT NOT NULL DEFAULT 'monthly' CHECK (billing_cycle IN ('monthly','annual')),
    amount_paise BIGINT NOT NULL DEFAULT 0,
    razorpay_order_id TEXT NOT NULL DEFAULT '',
    razorpay_payment_id TEXT NOT NULL DEFAULT '',
    payment_mode TEXT NOT NULL DEFAULT 'Razorpay',
    status TEXT NOT NULL DEFAULT 'Pending' CHECK (status IN ('Pending','Paid','Failed')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at TIMESTAMPTZ
);

-- Track impersonation origin directly on auth_sessions for safe 1-click Return to Admin
ALTER TABLE auth_sessions ADD COLUMN IF NOT EXISTS orig_tenant_id UUID;
ALTER TABLE auth_sessions ADD COLUMN IF NOT EXISTS orig_username TEXT NOT NULL DEFAULT '';
ALTER TABLE auth_sessions ADD COLUMN IF NOT EXISTS orig_role TEXT NOT NULL DEFAULT '';
ALTER TABLE auth_sessions ADD COLUMN IF NOT EXISTS orig_full_name TEXT NOT NULL DEFAULT '';

-- Ensure Starter/Pro/Enterprise subscriptions exist for seeded tenants
INSERT INTO saas_subscriptions (tenant_id, plan_name, mrr_paise, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'Enterprise', 2500000, 9999, 9999, 25000, '{"canteen":true,"blood_bank":true,"biometric":true,"whatsapp_bot":true,"kiosk":true}'::jsonb
FROM tenants WHERE slug = 'endoworld'
ON CONFLICT (tenant_id) DO UPDATE SET plan_name='Enterprise', max_beds=9999, max_users=9999, ai_monthly_quota=25000;

UPDATE tenants SET plan = 'Enterprise' WHERE slug = 'endoworld';

INSERT INTO saas_subscriptions (tenant_id, plan_name, mrr_paise, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'Starter', 750000, 30, 25, 1000, '{"canteen":false,"blood_bank":false,"biometric":false,"whatsapp_bot":false,"kiosk":false}'::jsonb
FROM tenants WHERE slug = 'khandagle'
ON CONFLICT (tenant_id) DO UPDATE SET plan_name='Starter', mrr_paise=750000, max_beds=30, max_users=25, ai_monthly_quota=1000;

UPDATE tenants SET plan = 'Starter' WHERE slug = 'khandagle';

-- Seed demo Pro hospital (apexcare) for instant 3-plan live demo
INSERT INTO tenants (slug, name, custom_domain, city, theme_primary, theme_accent, abdm_hip_id, receipt_prefix, plan, tenant_type, status)
VALUES ('apexcare', 'Apex Care Hospital (Pro Demo)', 'apexcare.local', 'Chhatrapati Sambhajinagar', '#0284C7', '#0F766E', 'IN271000APEX', 'APX', 'Pro', 'hospital', 'Active')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO saas_subscriptions (tenant_id, plan_name, mrr_paise, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'Pro', 1450000, 100, 120, 5000, '{"canteen":true,"blood_bank":true,"biometric":true,"whatsapp_bot":true,"kiosk":true}'::jsonb
FROM tenants WHERE slug = 'apexcare'
ON CONFLICT (tenant_id) DO NOTHING;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'khandagle.admin', 'Khandagle Hospital Admin (Starter)', 'admin@khandaglehospital.com', '9800000031', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'khandagle'
ON CONFLICT (tenant_id, username) DO NOTHING;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'apex.admin', 'Apex Care Admin (Pro)', 'admin@apexcare.local', '9800000032', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'apexcare'
ON CONFLICT (tenant_id, username) DO NOTHING;

DO $$
DECLARE
    tbl TEXT;
    v17_tbls TEXT[] := ARRAY['specialty_pack_requests','subscription_payments'];
BEGIN
    FOREACH tbl IN ARRAY v17_tbls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT SELECT, INSERT, UPDATE, DELETE ON saas_plans TO vaidya_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;
`,
	},
	{
		version: 18,
		name:    "v19_pharmacy_plans_paid_addons_broadcast",
		sql: `
-- Add plan category (hospital vs pharmacy) and per-pack paid/free request columns
ALTER TABLE saas_plans ADD COLUMN IF NOT EXISTS plan_category TEXT NOT NULL DEFAULT 'hospital';
UPDATE saas_plans SET plan_category = 'hospital' WHERE plan_key IN ('Starter','Pro','Enterprise');

INSERT INTO saas_plans (plan_key, display_name, tagline, monthly_inr, annual_inr, max_beds, max_users, max_specialties, ai_monthly_quota, features, sort_order, plan_category)
VALUES
    ('PharmacyLite', 'Medical Store Lite', 'Standalone Pharmacy / Chemist Shop', 2999, 29990, 0, 8, 0, 300,
     '["FIFO Batch & Expiry Tracking","Fast POS Billing & GST Reports","Rx Order CRUD & Upload","Short-Book Reorder List","Schedule H / H1 / X Register","1-Click Excel & Tally Export"]'::jsonb, 10, 'pharmacy'),
    ('PharmacyPro', 'Pharmacy Store Pro', 'Multi-Counter / Attached Hospital Medical', 4999, 49990, 0, 25, 0, 1000,
     '["Everything in Medical Store Lite","Hospital Ward Indent Auto-Sync","Razorpay Route Separate GST Split","Sub-Store Transfers & GRN POs","Staff Attendance & Separate Payroll","WhatsApp Refill & Bill Alerts"]'::jsonb, 11, 'pharmacy')
ON CONFLICT (plan_key) DO NOTHING;

-- Allow paid or free approval for specific specialty pack requests
ALTER TABLE specialty_pack_requests ADD COLUMN IF NOT EXISTS billing_mode TEXT NOT NULL DEFAULT 'Free';
ALTER TABLE specialty_pack_requests ADD COLUMN IF NOT EXISTS amount_inr NUMERIC(10,2) NOT NULL DEFAULT 0;
ALTER TABLE specialty_pack_requests ADD COLUMN IF NOT EXISTS payment_status TEXT NOT NULL DEFAULT 'NA';
ALTER TABLE specialty_pack_requests ADD COLUMN IF NOT EXISTS payment_id TEXT NOT NULL DEFAULT '';

-- Relax plan CHECK constraints on BOTH tenants & saas_subscriptions BEFORE inserting pharmacy plans
ALTER TABLE tenants DROP CONSTRAINT IF EXISTS tenants_plan_check;
ALTER TABLE tenants ADD CONSTRAINT tenants_plan_check CHECK (plan IN ('Starter','Pro','Enterprise','PharmacyLite','PharmacyPro'));
ALTER TABLE saas_subscriptions DROP CONSTRAINT IF EXISTS saas_subscriptions_plan_name_check;
ALTER TABLE saas_subscriptions ADD CONSTRAINT saas_subscriptions_plan_name_check CHECK (plan_name IN ('Starter','Pro','Enterprise','PharmacyLite','PharmacyPro'));

-- Seed Pharmacy Demo tenant (medplus.demo) for standalone medical store plan demo
INSERT INTO tenants (slug, name, custom_domain, city, theme_primary, theme_accent, receipt_prefix, plan, tenant_type, status)
VALUES ('medstore', 'Shree Ganesh Medical Store (Demo)', 'medstore.local', 'Chhatrapati Sambhajinagar', '#0F766E', '#0284C7', 'SGM', 'PharmacyPro', 'pharmacy_partner', 'Active')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO saas_subscriptions (tenant_id, plan_name, mrr_paise, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'PharmacyPro', 499900, 0, 25, 1000, '{"canteen":false,"blood_bank":false,"biometric":false,"whatsapp_bot":true,"kiosk":false}'::jsonb
FROM tenants WHERE slug = 'medstore'
ON CONFLICT (tenant_id) DO NOTHING;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'medstore.admin', 'Shree Ganesh Medical Admin', 'admin@medstore.local', '9800000033', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Pharmacist', 'Pharmacy', 'B.Pharm', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'medstore'
ON CONFLICT (tenant_id, username) DO NOTHING;
`,
	},
	{
		version: 19,
		name:    "v19_onetime_license_and_tenant_settings",
		sql: `
-- Support One-Time Perpetual License + Annual AMC alongside Monthly/Annual SaaS Subscriptions
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS license_type TEXT NOT NULL DEFAULT 'Subscription';
ALTER TABLE saas_subscriptions DROP CONSTRAINT IF EXISTS saas_subscriptions_license_type_check;
ALTER TABLE saas_subscriptions ADD CONSTRAINT saas_subscriptions_license_type_check CHECK (license_type IN ('Subscription','OneTime'));
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS one_time_fee_paise BIGINT NOT NULL DEFAULT 0;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS amc_annual_paise BIGINT NOT NULL DEFAULT 0;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS amc_valid_until DATE;

-- Per-Tenant Settings Vault (adapts for Hospital vs Medical/Pharmacy Store vs Lab Partner)
CREATE TABLE IF NOT EXISTS tenant_settings (
    tenant_id UUID PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE tenant_settings ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON tenant_settings;
CREATE POLICY tenant_isolation ON tenant_settings USING (NULLIF(current_setting('app.tenant_id', true), '') IS NULL OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
GRANT SELECT, INSERT, UPDATE, DELETE ON tenant_settings TO vaidya_app;

-- Default sample One-Time Perpetual license demo flag on endoworld (or keep Enterprise Subscription; leave editable!)
INSERT INTO tenant_settings (tenant_id, config, updated_by)
SELECT id, '{"invoice_prefix":"EWH","gst_percent":0,"opd_prefix":"OPD","default_consult_fee":500,"thermal_paper":"80mm","payroll_mode":"Separate","require_discharge_checklist":true}'::jsonb, 'bootstrap'
FROM tenants WHERE slug = 'endoworld'
ON CONFLICT (tenant_id) DO NOTHING;

INSERT INTO tenant_settings (tenant_id, config, updated_by)
SELECT id, '{"invoice_prefix":"SGM","drug_license_no":"MH-CSN-20B-4410","gstin":"27AAECS1234F1Z5","gst_percent":12,"expiry_alert_days":90,"low_stock_alert_qty":10,"require_rx_schedule_h":true,"thermal_paper":"80mm","home_delivery":true}'::jsonb, 'bootstrap'
FROM tenants WHERE slug = 'medstore'
ON CONFLICT (tenant_id) DO NOTHING;
`,
	},
	{
		version: 20,
		name:    "v20_lease_onetime_demos_fire_onboarding",
		sql: `
-- 1. Support Lease / Rent alongside Subscription (SaaS) and OneTime (Perpetual + AMC)
ALTER TABLE saas_subscriptions DROP CONSTRAINT IF EXISTS saas_subscriptions_license_type_check;
ALTER TABLE saas_subscriptions ADD CONSTRAINT saas_subscriptions_license_type_check CHECK (license_type IN ('Subscription','OneTime','Lease'));
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS lease_monthly_paise BIGINT NOT NULL DEFAULT 0;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS lease_deposit_paise BIGINT NOT NULL DEFAULT 0;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS lease_start_date DATE;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS lease_end_date DATE;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS lease_lockin_months INT NOT NULL DEFAULT 12;
ALTER TABLE saas_subscriptions ADD COLUMN IF NOT EXISTS lease_note TEXT NOT NULL DEFAULT '';

-- 2. Seed dedicated Demo Tenants & Accounts for One-Time (+ AMC) and Lease/Rent (Hospital + Medical/Pharmacy)
INSERT INTO tenants (slug, name, custom_domain, city, theme_primary, theme_accent, abdm_hip_id, receipt_prefix, plan, tenant_type, status)
VALUES
    ('siddharth', 'Siddharth Hospital (One-Time + AMC)', 'siddharth.local', 'Chhatrapati Sambhajinagar', '#0F766E', '#D97706', 'IN271000SIDD', 'SID', 'Enterprise', 'hospital', 'Active'),
    ('caremed',   'CarePlus Medical (One-Time + AMC)',    'caremed.local',   'Chhatrapati Sambhajinagar', '#0369A1', '#0F766E', '',             'CPM', 'PharmacyPro', 'pharmacy_partner', 'Active'),
    ('citylife',  'CityLife Hospital (Lease / Rent)',     'citylife.local',  'Chhatrapati Sambhajinagar', '#7C3AED', '#0F766E', 'IN271000CITY', 'CLH', 'Pro', 'hospital', 'Active'),
    ('leasemed',  'Metro Pharmacy (Lease / Rent)',        'leasemed.local',  'Chhatrapati Sambhajinagar', '#B45309', '#0F766E', '',             'MTP', 'PharmacyLite', 'pharmacy_partner', 'Active')
ON CONFLICT (slug) DO NOTHING;

UPDATE tenants SET drug_license_no = 'MH-CSN-20B-4410' WHERE slug = 'medstore' AND COALESCE(drug_license_no,'') = '';
UPDATE tenants SET drug_license_no = 'MH-CSN-20B-7721' WHERE slug = 'caremed'  AND COALESCE(drug_license_no,'') = '';
UPDATE tenants SET drug_license_no = 'MH-CSN-20B-8834' WHERE slug = 'leasemed' AND COALESCE(drug_license_no,'') = '';

INSERT INTO saas_subscriptions (tenant_id, plan_name, license_type, mrr_paise, one_time_fee_paise, amc_annual_paise, amc_valid_until, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'Enterprise', 'OneTime', 0, 35000000, 4500000, '2027-12-31'::date, 9999, 9999, 25000, '{"canteen":true,"blood_bank":true,"biometric":true,"whatsapp_bot":true,"kiosk":true}'::jsonb
FROM tenants WHERE slug = 'siddharth'
ON CONFLICT (tenant_id) DO UPDATE SET license_type='OneTime', one_time_fee_paise=35000000, amc_annual_paise=4500000, amc_valid_until='2027-12-31'::date;

INSERT INTO saas_subscriptions (tenant_id, plan_name, license_type, mrr_paise, one_time_fee_paise, amc_annual_paise, amc_valid_until, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'PharmacyPro', 'OneTime', 0, 7500000, 1200000, '2027-12-31'::date, 0, 25, 1000, '{"canteen":false,"blood_bank":false,"biometric":false,"whatsapp_bot":true,"kiosk":false}'::jsonb
FROM tenants WHERE slug = 'caremed'
ON CONFLICT (tenant_id) DO UPDATE SET license_type='OneTime', one_time_fee_paise=7500000, amc_annual_paise=1200000, amc_valid_until='2027-12-31'::date;

INSERT INTO saas_subscriptions (tenant_id, plan_name, license_type, mrr_paise, lease_monthly_paise, lease_deposit_paise, lease_start_date, lease_end_date, lease_lockin_months, lease_note, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'Pro', 'Lease', 0, 1800000, 5000000, '2026-01-01'::date, '2028-12-31'::date, 12, 'Turnkey Hospital Software + Cloud Lease (36 mo)', 100, 120, 5000, '{"canteen":true,"blood_bank":true,"biometric":true,"whatsapp_bot":true,"kiosk":true}'::jsonb
FROM tenants WHERE slug = 'citylife'
ON CONFLICT (tenant_id) DO UPDATE SET license_type='Lease', lease_monthly_paise=1800000, lease_deposit_paise=5000000, lease_start_date='2026-01-01'::date, lease_end_date='2028-12-31'::date, lease_lockin_months=12;

INSERT INTO saas_subscriptions (tenant_id, plan_name, license_type, mrr_paise, lease_monthly_paise, lease_deposit_paise, lease_start_date, lease_end_date, lease_lockin_months, lease_note, max_beds, max_users, ai_monthly_quota, feature_flags)
SELECT id, 'PharmacyLite', 'Lease', 0, 350000, 1000000, '2026-01-01'::date, '2027-12-31'::date, 6, 'Monthly Pharmacy Rental incl. POS & GST Updates', 0, 8, 300, '{"canteen":false,"blood_bank":false,"biometric":false,"whatsapp_bot":true,"kiosk":false}'::jsonb
FROM tenants WHERE slug = 'leasemed'
ON CONFLICT (tenant_id) DO UPDATE SET license_type='Lease', lease_monthly_paise=350000, lease_deposit_paise=1000000, lease_start_date='2026-01-01'::date, lease_end_date='2027-12-31'::date, lease_lockin_months=6;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'siddharth.admin', 'Siddharth Hospital Admin (One-Time)', 'admin@siddharth.local', '9800000041', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'siddharth'
ON CONFLICT (tenant_id, username) DO NOTHING;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'caremed.admin', 'CarePlus Medical Admin (One-Time)', 'admin@caremed.local', '9800000042', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Pharmacist', 'Pharmacy', 'B.Pharm', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'caremed'
ON CONFLICT (tenant_id, username) DO NOTHING;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'citylife.admin', 'CityLife Hospital Admin (Lease)', 'admin@citylife.local', '9800000043', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'citylife'
ON CONFLICT (tenant_id, username) DO NOTHING;

INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
SELECT id, 'leasemed.admin', 'Metro Pharmacy Admin (Lease)', 'admin@leasemed.local', '9800000044', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Pharmacist', 'Pharmacy', 'D.Pharm', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'leasemed'
ON CONFLICT (tenant_id, username) DO NOTHING;

INSERT INTO tenant_settings (tenant_id, config, updated_by)
SELECT id, '{"invoice_prefix":"SID","gst_percent":0,"opd_prefix":"OPD","default_consult_fee":600,"thermal_paper":"80mm","payroll_mode":"Separate","require_discharge_checklist":true}'::jsonb, 'bootstrap'
FROM tenants WHERE slug = 'siddharth' ON CONFLICT (tenant_id) DO NOTHING;

INSERT INTO tenant_settings (tenant_id, config, updated_by)
SELECT id, '{"invoice_prefix":"CPM","drug_license_no":"MH-CSN-20B-7721","gstin":"27AAECC7721F1Z2","gst_percent":12,"expiry_alert_days":90,"low_stock_alert_qty":10,"require_rx_schedule_h":true,"thermal_paper":"80mm","home_delivery":true}'::jsonb, 'bootstrap'
FROM tenants WHERE slug = 'caremed' ON CONFLICT (tenant_id) DO NOTHING;

INSERT INTO tenant_settings (tenant_id, config, updated_by)
SELECT id, '{"invoice_prefix":"CLH","gst_percent":0,"opd_prefix":"OPD","default_consult_fee":400,"thermal_paper":"80mm","payroll_mode":"Combined","require_discharge_checklist":true}'::jsonb, 'bootstrap'
FROM tenants WHERE slug = 'citylife' ON CONFLICT (tenant_id) DO NOTHING;

INSERT INTO tenant_settings (tenant_id, config, updated_by)
SELECT id, '{"invoice_prefix":"MTP","drug_license_no":"MH-CSN-20B-8834","gstin":"27AAECM8834F1Z9","gst_percent":12,"expiry_alert_days":60,"low_stock_alert_qty":15,"require_rx_schedule_h":true,"thermal_paper":"58mm","home_delivery":false}'::jsonb, 'bootstrap'
FROM tenants WHERE slug = 'leasemed' ON CONFLICT (tenant_id) DO NOTHING;

-- 3. Fire Safety Alarm (Code Red), Equipment & Mock Drill Tables
CREATE TABLE IF NOT EXISTS fire_alarms (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    alarm_code TEXT NOT NULL,
    zone_name TEXT NOT NULL,
    floor_label TEXT NOT NULL DEFAULT 'Ground Floor',
    severity TEXT NOT NULL DEFAULT 'Emergency' CHECK (severity IN ('Drill','Warning','Emergency')),
    trigger_source TEXT NOT NULL DEFAULT 'ManualSOS' CHECK (trigger_source IN ('ManualSOS','SmokePanel','HeatDetector','MockDrill')),
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active' CHECK (status IN ('Active','Acknowledged','Cleared')),
    triggered_by TEXT NOT NULL DEFAULT '',
    acknowledged_by TEXT NOT NULL DEFAULT '',
    cleared_by TEXT NOT NULL DEFAULT '',
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged_at TIMESTAMPTZ,
    cleared_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS fire_equipment (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    asset_tag TEXT NOT NULL,
    equipment_type TEXT NOT NULL DEFAULT 'Extinguisher-ABC'
        CHECK (equipment_type IN ('Extinguisher-ABC','Extinguisher-CO2','Extinguisher-Foam','Hydrant','SmokeDetector','SprinklerPanel','EmergencyExit','AlarmPanel')),
    floor_zone TEXT NOT NULL,
    last_inspected DATE,
    next_due_date DATE,
    status TEXT NOT NULL DEFAULT 'OK' CHECK (status IN ('OK','DueSoon','Expired','NeedsRefill')),
    notes TEXT NOT NULL DEFAULT '',
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, asset_tag)
);

CREATE TABLE IF NOT EXISTS fire_drills (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    drill_date DATE NOT NULL DEFAULT CURRENT_DATE,
    zone_name TEXT NOT NULL,
    participants_count INT NOT NULL DEFAULT 0,
    evacuation_seconds INT NOT NULL DEFAULT 0,
    coordinator TEXT NOT NULL DEFAULT '',
    observations TEXT NOT NULL DEFAULT '',
    passed BOOLEAN NOT NULL DEFAULT TRUE,
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Onboarding Guide Step Overrides
CREATE TABLE IF NOT EXISTS onboarding_step_overrides (
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    step_key TEXT NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT TRUE,
    completed_by TEXT NOT NULL DEFAULT '',
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, step_key)
);

DO $$
DECLARE
    tbl TEXT;
    v20_tbls TEXT[] := ARRAY['fire_alarms','fire_equipment','fire_drills','onboarding_step_overrides'];
BEGIN
    FOREACH tbl IN ARRAY v20_tbls LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (NULLIF(current_setting(''app.tenant_id'', true), '''') IS NULL OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::uuid)',
            tbl
        );
        EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON %I TO vaidya_app', tbl);
    END LOOP;
END $$;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vaidya_app;

-- Seed sample Fire Safety equipment & 1 mock drill for Endoworld Hospital + Medstore
INSERT INTO fire_equipment (tenant_id, asset_tag, equipment_type, floor_zone, last_inspected, next_due_date, status, notes, updated_by)
SELECT id, v.tag, v.etype, v.zone, CURRENT_DATE - 30, CURRENT_DATE + v.due_days, v.st, v.notes, 'bootstrap'
FROM tenants t, (VALUES
    ('FE-GF-01', 'Extinguisher-ABC', 'Ground Floor · OPD Lobby', 180, 'OK', '6kg Dry Powder, pressure gauge green'),
    ('FE-1F-02', 'Extinguisher-CO2', '1st Floor · ICU Corridor', 12, 'DueSoon', '4.5kg CO2 electrical panel protection'),
    ('FE-2F-03', 'Hydrant', '2nd Floor · OT Complex', 90, 'OK', 'Hose reel + landing valve pressure tested'),
    ('FP-GF-01', 'AlarmPanel', 'Ground Floor · Security Desk', 60, 'OK', 'Main addressable MCP & zone panel'),
    ('EE-1F-01', 'EmergencyExit', '1st Floor · East Staircase', 30, 'OK', 'Illuminated signage + crash bar clear')
) AS v(tag, etype, zone, due_days, st, notes)
WHERE t.slug = 'endoworld'
ON CONFLICT (tenant_id, asset_tag) DO NOTHING;

INSERT INTO fire_drills (tenant_id, drill_date, zone_name, participants_count, evacuation_seconds, coordinator, observations, passed, created_by)
SELECT id, CURRENT_DATE - 45, 'OPD & 1st Floor Ward', 28, 195, 'Security Officer & Matron', 'Evacuation completed within 4 min NABH target; assembly point Gate B', TRUE, 'bootstrap'
FROM tenants WHERE slug = 'endoworld'
AND NOT EXISTS (SELECT 1 FROM fire_drills fd WHERE fd.tenant_id = tenants.id);

INSERT INTO fire_equipment (tenant_id, asset_tag, equipment_type, floor_zone, last_inspected, next_due_date, status, notes, updated_by)
SELECT id, 'MED-FE-01', 'Extinguisher-ABC', 'Main Counter & Cold Storage', CURRENT_DATE - 20, CURRENT_DATE + 160, 'OK', '6kg ABC near electrical meter', 'bootstrap'
FROM tenants WHERE slug IN ('medstore', 'caremed', 'leasemed')
ON CONFLICT (tenant_id, asset_tag) DO NOTHING;
`,
	},
	{
		version: 21,
		name:    "v22_catalog_licensing_defaults_and_clean_names",
		sql: `
-- Add editable default One-Time, Annual AMC, Lease Monthly & Security Deposit fees to saas_plans catalog
ALTER TABLE saas_plans ADD COLUMN IF NOT EXISTS one_time_inr NUMERIC(12,2) NOT NULL DEFAULT 0;
ALTER TABLE saas_plans ADD COLUMN IF NOT EXISTS amc_annual_inr NUMERIC(12,2) NOT NULL DEFAULT 0;
ALTER TABLE saas_plans ADD COLUMN IF NOT EXISTS lease_monthly_inr NUMERIC(12,2) NOT NULL DEFAULT 0;
ALTER TABLE saas_plans ADD COLUMN IF NOT EXISTS lease_deposit_inr NUMERIC(12,2) NOT NULL DEFAULT 0;

UPDATE saas_plans SET one_time_inr=150000, amc_annual_inr=22000, lease_monthly_inr=9500,  lease_deposit_inr=25000 WHERE plan_key='Starter';
UPDATE saas_plans SET one_time_inr=250000, amc_annual_inr=36000, lease_monthly_inr=18000, lease_deposit_inr=50000 WHERE plan_key='Pro';
UPDATE saas_plans SET one_time_inr=350000, amc_annual_inr=48000, lease_monthly_inr=28000, lease_deposit_inr=75000 WHERE plan_key='Enterprise';
UPDATE saas_plans SET one_time_inr=45000,  amc_annual_inr=8000,  lease_monthly_inr=3500,  lease_deposit_inr=10000 WHERE plan_key='PharmacyLite';
UPDATE saas_plans SET one_time_inr=75000,  amc_annual_inr=12000, lease_monthly_inr=6000,  lease_deposit_inr=18000 WHERE plan_key='PharmacyPro';

-- Replace demo parenthetical tags in tenant & user display names with clean real-world names
UPDATE tenants SET name = 'Siddharth Hospital'         WHERE slug = 'siddharth';
UPDATE tenants SET name = 'CityLife Hospital'          WHERE slug = 'citylife';
UPDATE tenants SET name = 'CarePlus Medical'           WHERE slug = 'caremed';
UPDATE tenants SET name = 'Metro Pharmacy'             WHERE slug = 'leasemed';
UPDATE tenants SET name = 'Apex Care Hospital'         WHERE slug = 'apexcare';
UPDATE tenants SET name = 'Shree Ganesh Medical Store' WHERE slug = 'medstore';

UPDATE user_accounts SET full_name = 'Siddharth Hospital Admin' WHERE username = 'siddharth.admin';
UPDATE user_accounts SET full_name = 'CityLife Hospital Admin'  WHERE username = 'citylife.admin';
UPDATE user_accounts SET full_name = 'CarePlus Store Admin'     WHERE username = 'caremed.admin';
UPDATE user_accounts SET full_name = 'Metro Pharmacy Admin'     WHERE username = 'leasemed.admin';
UPDATE user_accounts SET full_name = 'Apex Care Admin'          WHERE username = 'apex.admin';
UPDATE user_accounts SET full_name = 'Khandagle Hospital Admin' WHERE username = 'khandagle.admin';
`,
	},
}

func initializeDatabase(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	for _, m := range migrations {
		var applied bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, m.version).Scan(&applied); err != nil {
			return fmt.Errorf("check migration %d: %w", m.version, err)
		}
		if applied {
			continue
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", m.version, err)
		}
		if _, err := tx.Exec(ctx, m.sql); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %d (%s): %w", m.version, m.name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`, m.version, m.name); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %d: %w", m.version, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.version, err)
		}
	}
	return nil
}
