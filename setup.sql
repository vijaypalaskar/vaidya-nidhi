-- One-shot initial Super-Admin & Chhatrapati Sambhajinagar demo tenant bootstrap for Vaidya Nidhi.
-- Run with psql AFTER the Go API has applied SQL migrations:
--   Get-Content .\setup.sql | docker compose exec -T db psql -U vaidya -d vaidyanidhi -v ON_ERROR_STOP=1
-- Do NOT commit real production credentials back into setup.sql.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

BEGIN;

SELECT pg_advisory_xact_lock(91002026);

DO $$
DECLARE
    v_super_tenant_id UUID;
    v_endo_tenant_id  UUID;
    v_khand_tenant_id UUID;
BEGIN
    -- 1. Platform / Super-Admin tenant
    INSERT INTO tenants (slug, name, custom_domain, city, state, theme_primary, theme_accent, abdm_hip_id, plan, status)
    VALUES ('platform', 'Vaidya Nidhi SaaS Control Plane', 'admin.vaidyanidhi.local', 'Chhatrapati Sambhajinagar', 'Maharashtra', '#0F766E', '#0EA5E9', 'IN0000000000', 'Enterprise', 'Active')
    ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
    RETURNING id INTO v_super_tenant_id;

    -- 2. Demo Hospital 1: Endoworld Hospital
    INSERT INTO tenants (slug, name, custom_domain, city, state, theme_primary, theme_accent, abdm_hip_id, razorpay_account_id, phone, address, gstin, receipt_prefix, plan, status)
    VALUES ('endoworld', 'Endoworld Hospital', 'endoworldhospital.com', 'Chhatrapati Sambhajinagar', 'Maharashtra', '#0F766E', '#E0A96D', 'IN2710001001', 'acc_demo_endoworld', '+91-240-2350001', 'Kranti Chowk, Chhatrapati Sambhajinagar, MH 431005', '27AABCE1234F1Z5', 'EWH', 'Enterprise', 'Active')
    ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
    RETURNING id INTO v_endo_tenant_id;

    -- 3. Demo Hospital 2: Khandagle Hospital
    INSERT INTO tenants (slug, name, custom_domain, city, state, theme_primary, theme_accent, abdm_hip_id, razorpay_account_id, phone, address, gstin, receipt_prefix, plan, status)
    VALUES ('khandagle', 'Khandagle Hospital & Maternity', 'khandaglehospital.in', 'Chhatrapati Sambhajinagar', 'Maharashtra', '#1D4ED8', '#14B8A6', 'IN2710001002', 'acc_demo_khandagle', '+91-240-2350002', 'CIDCO N-5, Chhatrapati Sambhajinagar, MH 431003', '27AABCK5678G1Z2', 'KHM', 'Pro', 'Active')
    ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
    RETURNING id INTO v_khand_tenant_id;

    -- Enable specialty packs for Endoworld (demo)
    INSERT INTO tenant_specialties (tenant_id, pack_key, enabled)
    VALUES
        (v_endo_tenant_id, 'cardiology', TRUE),
        (v_endo_tenant_id, 'pathology', TRUE),
        (v_endo_tenant_id, 'orthopedics', TRUE),
        (v_endo_tenant_id, 'pediatrics_nicu', TRUE),
        (v_endo_tenant_id, 'oncology_dialysis', TRUE),
        (v_khand_tenant_id, 'ivf_gynec', TRUE),
        (v_khand_tenant_id, 'pediatrics_nicu', TRUE),
        (v_khand_tenant_id, 'pathology', TRUE)
    ON CONFLICT (tenant_id, pack_key) DO NOTHING;

    -- Bootstrap accounts (idempotent)
    INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
    VALUES
        (v_super_tenant_id, 'super.admin', 'Vaidya Nidhi Super Admin', 'super@vaidyanidhi.local', '9800000001', crypt('Vaidya@2026', gen_salt('bf', 10)), 'SuperAdmin', 'Platform', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'endo.admin',  'Endoworld Hospital Admin', 'admin@endoworldhospital.com', '9800000002', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'dr.deshmukh', 'Dr. Arvind Deshmukh', 'arvind@endoworldhospital.com', '9800000003', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Doctor', 'Cardiology', 'MD, DM Cardiology', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'frontdesk.ewh', 'Priya Kulkarni', 'reception@endoworldhospital.com', '9800000004', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Reception', 'OPD', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'guard.ewh',   'Suresh Jadhav', 'security@endoworldhospital.com', '9800000005', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Security', 'Gate & Safety', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'hk.ewh',      'Sunita Shinde', 'hk@endoworldhospital.com', '9800000006', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Housekeeping', 'Housekeeping', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'canteen.ewh', 'Ramesh Patil', 'canteen@endoworldhospital.com', '9800000007', crypt('Vaidya@2026', gen_salt('bf', 10)), 'CanteenStaff', 'Dietary', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'phleb.ewh',   'Ajay Pawar', 'lab@endoworldhospital.com', '9800000008', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Phlebotomist', 'Pathology', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'patient.demo','Rahul Joshi', 'rahul.demo@vaidyanidhi.local', '9876543210', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Patient', '', '', TRUE, 'bootstrap'),
        -- Remaining 8 roles (all 17 roles now have demo logins)
        (v_endo_tenant_id,  'nurse.ewh',   'Snehal More', 'nurse@endoworldhospital.com', '9800000009', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Nurse', 'ICU', 'BSc Nursing', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'pharma.ewh',  'Nitin Kale', 'pharmacy@endoworldhospital.com', '9800000010', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Pharmacist', 'Pharmacy', 'B.Pharm', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'lab.ewh',     'Kavita Bhosale', 'pathology@endoworldhospital.com', '9800000011', crypt('Vaidya@2026', gen_salt('bf', 10)), 'LabTech', 'Pathology', 'DMLT', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'radio.ewh',   'Dr. Sameer Joshi', 'radiology@endoworldhospital.com', '9800000012', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Radiologist', 'Radiology', 'MD Radiology', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'billing.ewh', 'Pooja Sawant', 'billing@endoworldhospital.com', '9800000013', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Billing', 'Accounts', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'hr.ewh',      'Vikram Raut', 'hr@endoworldhospital.com', '9800000014', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HR', 'Human Resources', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'gp.ewh',      'Dr. Anil Chavan', 'gp@vaidyanidhi.local', '9800000015', crypt('Vaidya@2026', gen_salt('bf', 10)), 'ReferringGP', 'Referral Network', 'MBBS', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'family.demo', 'Anjali Joshi', 'anjali.demo@vaidyanidhi.local', '9876543211', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Family', '', '', TRUE, 'bootstrap'),
        -- Remaining 13 Palash-aligned hospital roles (all 30 roles now have demo logins)
        (v_endo_tenant_id,  'medsup.ewh',  'Dr. Rajeshwar Patil', 'medsup@endoworldhospital.com', '9800000016', crypt('Vaidya@2026', gen_salt('bf', 10)), 'MedicalSuperintendent', 'Administration', 'MD Hospital Admin', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'rmo.ewh',     'Dr. Nikhil Deshpande', 'rmo@endoworldhospital.com', '9800000017', crypt('Vaidya@2026', gen_salt('bf', 10)), 'AssistantDoctor', 'Emergency', 'MBBS RMO', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'anesth.ewh',  'Dr. Meera Gokhale', 'anesthesia@endoworldhospital.com', '9800000018', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Anesthetist', 'OT & ICU', 'MD Anesthesia', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'matron.ewh',  'Rekha Waghmare', 'nursinghead@endoworldhospital.com', '9800000019', crypt('Vaidya@2026', gen_salt('bf', 10)), 'NursingHead', 'Nursing Admin', 'MSc Nursing', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'diet.ewh',    'Shweta Kadam', 'diet@endoworldhospital.com', '9800000020', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Dietitian', 'Dietary', 'MSc Clinical Nutrition', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'physio.ewh',  'Amit Bhise', 'physio@endoworldhospital.com', '9800000021', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Physiotherapist', 'Rehab', 'MPT Ortho', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'store.ewh',   'Ganesh Salunkhe', 'store@endoworldhospital.com', '9800000022', crypt('Vaidya@2026', gen_salt('bf', 10)), 'StoreManager', 'Central Store', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'cashier.ewh', 'Manish Tiwari', 'cashier@endoworldhospital.com', '9800000023', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Cashier', 'Billing Desk', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'tpa.ewh',     'Sagar Kulkarni', 'tpa@endoworldhospital.com', '9800000024', crypt('Vaidya@2026', gen_salt('bf', 10)), 'TPADesk', 'Insurance & MJPJAY', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'acct.ewh',    'Rohan Joshi', 'accounts@endoworldhospital.com', '9800000025', crypt('Vaidya@2026', gen_salt('bf', 10)), 'Accountant', 'Finance', 'M.Com / Tally', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'mrd.ewh',     'Seema Gaikwad', 'mrd@endoworldhospital.com', '9800000026', crypt('Vaidya@2026', gen_salt('bf', 10)), 'MRD', 'Medical Records', '', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'biomed.ewh',  'Prasad Chivate', 'biomed@endoworldhospital.com', '9800000027', crypt('Vaidya@2026', gen_salt('bf', 10)), 'BiomedicalEngineer', 'Biomedical', 'BE Biomedical', TRUE, 'bootstrap'),
        (v_endo_tenant_id,  'amb.ewh',     'Sanjay More', 'ambulance@endoworldhospital.com', '9800000028', crypt('Vaidya@2026', gen_salt('bf', 10)), 'AmbulanceDriver', 'Emergency', '', TRUE, 'bootstrap')
    ON CONFLICT (tenant_id, username) DO NOTHING;

    -- Seed Wards & Beds for Endoworld demo
    INSERT INTO wards (tenant_id, name, floor, ward_type, daily_rate_paise)
    VALUES
        (v_endo_tenant_id, 'ICU Wing A', '2nd Floor', 'ICU', 850000),
        (v_endo_tenant_id, 'General Male Ward', '1st Floor', 'General', 180000),
        (v_endo_tenant_id, 'Deluxe Private Rooms', '3rd Floor', 'Private', 520000),
        (v_endo_tenant_id, 'NICU', '2nd Floor', 'NICU', 700000)
    ON CONFLICT DO NOTHING;

    INSERT INTO beds (tenant_id, ward_id, bed_code, status)
    SELECT w.tenant_id, w.id, w.ward_type || '-' || n::TEXT, CASE WHEN n = 1 THEN 'Occupied' WHEN n = 2 THEN 'Cleaning' ELSE 'Available' END
    FROM wards w CROSS JOIN generate_series(1, 4) AS n
    WHERE w.tenant_id = v_endo_tenant_id
    ON CONFLICT (tenant_id, bed_code) DO NOTHING;

    -- Demo Patients & Clinical/Ops Records for Chhatrapati Sambhajinagar hospital demos (idempotent)
    IF NOT EXISTS (SELECT 1 FROM patients WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO patients (tenant_id, uhid, full_name, phone, age_years, gender, blood_group, abha_number, allergies, address)
        VALUES
            (v_endo_tenant_id, 'EWH-26001', 'Asha Deshpande', '9822011101', 54, 'Female', 'B+', '91-4521-8890-1101', 'Penicillin', 'Ulkanagari, Chhatrapati Sambhajinagar'),
            (v_endo_tenant_id, 'EWH-26002', 'Rajesh Pawar',   '9822011102', 61, 'Male',   'O+', '91-4521-8890-1102', 'None',       'CIDCO N-3, Chhatrapati Sambhajinagar'),
            (v_endo_tenant_id, 'EWH-26003', 'Aarav Kulkarni', '9822011103', 4,  'Male',   'A+', '91-4521-8890-1103', 'None',       'Garkheda, Chhatrapati Sambhajinagar'),
            (v_endo_tenant_id, 'EWH-26004', 'Sunita Jadhav',  '9822011104', 36, 'Female', 'AB+','91-4521-8890-1104', 'Sulfa',      'Waluj MIDC, Chhatrapati Sambhajinagar');

        INSERT INTO opd_visits (tenant_id, patient_id, doctor_username, department, token_number, channel, status, chief_complaint, fee_paise, payment_status)
        SELECT v_endo_tenant_id, id, 'dr.deshmukh', 'Cardiology', ROW_NUMBER() OVER (ORDER BY id),
               CASE uhid WHEN 'EWH-26001' THEN 'WhatsApp' WHEN 'EWH-26002' THEN 'WebWidget' WHEN 'EWH-26003' THEN 'ABDMScanShare' ELSE 'WalkIn' END,
               CASE uhid WHEN 'EWH-26001' THEN 'InConsult' ELSE 'Waiting' END,
               CASE uhid WHEN 'EWH-26001' THEN 'Exertional dyspnea & chest discomfort' WHEN 'EWH-26002' THEN 'Hypertension follow-up' WHEN 'EWH-26003' THEN 'Fever & cough 3 days' ELSE 'Routine health check' END,
               60000, 'Paid'
        FROM patients WHERE tenant_id = v_endo_tenant_id;

        INSERT INTO ipd_admissions (tenant_id, ipd_number, patient_id, attending_doctor, bed_id, admission_type, diagnosis, diet_order, status)
        SELECT v_endo_tenant_id, 'IPD-26001', p.id, 'dr.deshmukh',
               (SELECT id FROM beds WHERE tenant_id = v_endo_tenant_id AND bed_code = 'ICU-1' LIMIT 1),
               'TPA', 'Acute Coronary Syndrome (NSTEMI)', 'Diabetic', 'Admitted'
        FROM patients p WHERE p.tenant_id = v_endo_tenant_id AND p.uhid = 'EWH-26002';

        INSERT INTO ot_schedules (tenant_id, patient_id, ot_room, procedure_name, surgeon_username, anesthetist_username, scheduled_at, cssd_tray_code, status)
        SELECT v_endo_tenant_id, p.id, 'Cath Lab 1', 'Coronary Angiography + PTCA', 'dr.deshmukh', 'dr.joshi', NOW() + INTERVAL '3 hours', 'CSSD-CL-204', 'Scheduled'
        FROM patients p WHERE p.tenant_id = v_endo_tenant_id AND p.uhid = 'EWH-26002';

        INSERT INTO diagnostic_orders (tenant_id, patient_id, ordered_by, order_kind, test_name, sample_barcode, status, is_home_collection, collection_address)
        SELECT v_endo_tenant_id, p.id, 'dr.deshmukh', 'LIS', 'Troponin-I + Lipid Profile', 'SMP-26001', 'PendingApproval', FALSE, ''
        FROM patients p WHERE p.tenant_id = v_endo_tenant_id AND p.uhid = 'EWH-26001';

        INSERT INTO pharmacy_batches (tenant_id, sku, drug_name, generic_name, batch_number, expiry_date, quantity, reorder_level, mrp_paise, schedule_class, supplier_name)
        VALUES
            (v_endo_tenant_id, 'DRG-ASP75', 'Ecosprin 75mg', 'Aspirin', 'B-26A1', CURRENT_DATE + 180, 420, 50, 500, 'H', 'Sahyadri Pharma'),
            (v_endo_tenant_id, 'DRG-ATO40', 'Atorva 40mg', 'Atorvastatin', 'B-26B2', CURRENT_DATE + 240, 18, 25, 21000, 'H', 'Ajanta Medico'),
            (v_endo_tenant_id, 'DRG-FENT',  'Fentanyl 50mcg Inj', 'Fentanyl', 'N-26X9', CURRENT_DATE + 120, 12, 10, 18500, 'X_Narcotic', 'Cipla Critical Care');

        INSERT INTO invoices (tenant_id, invoice_number, patient_id, department, subtotal_paise, gst_paise, discount_paise, total_paise, paid_paise, payer_type, tpa_name, tpa_status, doctor_username, doctor_share_paise, status, created_by)
        SELECT v_endo_tenant_id, 'EWH-INV-001', p.id, 'Cardiology', 4500000, 225000, 0, 4725000, 4725000, 'TPA', 'Star Health TPA', 'Approved', 'dr.deshmukh', 1350000, 'Paid', 'frontdesk.ewh'
        FROM patients p WHERE p.tenant_id = v_endo_tenant_id AND p.uhid = 'EWH-26002';

        INSERT INTO ledger_entries (tenant_id, voucher_no, account_code, account_name, entry_type, amount_paise, reference_type, reference_id, narration, posted_by)
        VALUES
            (v_endo_tenant_id, 'EWH-INV-001', '1010', 'Bank - Razorpay Route', 'DEBIT', 4725000, 'INVOICE', '1', 'TPA settlement for Rajesh Pawar', 'frontdesk.ewh'),
            (v_endo_tenant_id, 'EWH-INV-001', '4100', 'Hospital Service Revenue', 'CREDIT', 4725000, 'INVOICE', '1', 'Cardiology IPD package', 'frontdesk.ewh');

        INSERT INTO canteen_orders (tenant_id, order_channel, bed_code, diet_type, items, total_paise, delivery_status)
        VALUES
            (v_endo_tenant_id, 'IPDDiet', 'ICU-1', 'Diabetic', '[{"name":"Moong Dal Khichdi","qty":1}]'::jsonb, 12000, 'Preparing'),
            (v_endo_tenant_id, 'VisitorPOS', '', 'Normal', '[{"name":"Masala Tea","qty":2},{"name":"Poha","qty":1}]'::jsonb, 8500, 'Delivered');

        INSERT INTO outsourced_contracts (tenant_id, service_type, vendor_name, contact_phone, contract_monthly_paise, headcount_required, penalty_per_shortfall_paise, pf_esic_verified, police_verified_count, valid_until, status)
        VALUES
            (v_endo_tenant_id, 'Security', 'Marathwada Guard Services', '9823001100', 18500000, 12, 80000, TRUE, 12, CURRENT_DATE + 300, 'Active'),
            (v_endo_tenant_id, 'Housekeeping', 'SwachhCare Facility', '9823002200', 22000000, 18, 60000, TRUE, 16, CURRENT_DATE + 240, 'Active'),
            (v_endo_tenant_id, 'BMW', 'Aurangabad BioWaste Solutions', '9823003300', 4500000, 2, 100000, TRUE, 2, CURRENT_DATE + 180, 'Active');

        INSERT INTO compliance_records (tenant_id, record_kind, reference_no, title, due_date, status, created_by)
        VALUES
            (v_endo_tenant_id, 'ABDM_M2', 'HIP-IN2710001001', 'ABDM Care Context Linking Audit', CURRENT_DATE + 15, 'Verified', 'endo.admin'),
            (v_endo_tenant_id, 'PCPNDT_FormF', 'FORMF-2026-09', 'Monthly USG Form F Submission', CURRENT_DATE + 5, 'Open', 'endo.admin'),
            (v_endo_tenant_id, 'BiomedicalAMC', 'AMC-VENT-04', 'Drager ICU Ventilator Annual Calibration', CURRENT_DATE + 40, 'Verified', 'endo.admin');
    END IF;
END $$;

COMMIT;
