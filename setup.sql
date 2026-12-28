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

    -- Demo Starter Plan Admin (khandagle) & Pro Plan Admin (apexcare) for 3-plan live demo
    INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
    SELECT id, 'khandagle.admin', 'Khandagle Hospital Admin (Starter)', 'admin@khandaglehospital.com', '9800000031', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'
    FROM tenants WHERE slug = 'khandagle'
    ON CONFLICT (tenant_id, username) DO NOTHING;

    INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, department, specialization, active, created_by)
    SELECT id, 'apex.admin', 'Apex Care Admin (Pro)', 'admin@apexcare.local', '9800000032', crypt('Vaidya@2026', gen_salt('bf', 10)), 'HospitalAdmin', 'Administration', '', TRUE, 'bootstrap'
    FROM tenants WHERE slug = 'apexcare'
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

    -- Seed realistic Endoworld Hospital multi-department staff roster (32 employees, idempotent)
    INSERT INTO hr_payroll_settings (tenant_id) VALUES (v_endo_tenant_id) ON CONFLICT (tenant_id) DO NOTHING;
    INSERT INTO staff_employees (tenant_id, employee_code, biometric_id, username, full_name, payroll_unit, department, designation, shift_name, phone, bank_account_no, ifsc_code, base_salary_paise, hra_paise, allowance_paise, pf_applicable, esic_applicable, pt_applicable, tds_applicable)
    VALUES
        -- Doctors (PF exempt, TDS applicable)
        (v_endo_tenant_id, 'EWH-001', '1001', 'dr.deshmukh', 'Dr. Arvind Deshmukh', 'Hospital', 'Doctors', 'Senior Cardiologist', 'Morning', '9800000003', '100200300001', 'SBIN0001234', 15000000, 0, 2000000, FALSE, FALSE, FALSE, TRUE),
        (v_endo_tenant_id, 'EWH-002', '1002', '', 'Dr. Pradeep Kulkarni', 'Hospital', 'Doctors', 'Physician (Internal Med)', 'Morning', '9800011002', '100200300002', 'SBIN0001234', 11000000, 0, 1500000, FALSE, FALSE, FALSE, TRUE),
        (v_endo_tenant_id, 'EWH-003', '1003', '', 'Dr. Sneha Patil', 'Hospital', 'Doctors', 'Gynecologist & OB', 'Rotating', '9800011003', '100200300003', 'SBIN0001234', 12000000, 0, 1000000, FALSE, FALSE, FALSE, TRUE),
        -- Assistant Doctors / RMOs
        (v_endo_tenant_id, 'EWH-004', '1004', 'rmo.ewh', 'Dr. Nikhil Deshpande', 'Hospital', 'Assistant Doctors', 'RMO (Emergency)', 'Night', '9800000017', '100200300004', 'SBIN0001234', 4500000, 1000000, 500000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-005', '1005', '', 'Dr. Rohit Chavan', 'Hospital', 'Assistant Doctors', 'RMO (Ward)', 'Evening', '9800011005', '100200300005', 'SBIN0001234', 4200000, 800000, 500000, TRUE, FALSE, TRUE, FALSE),
        -- Nursing (Sisters & Brothers)
        (v_endo_tenant_id, 'EWH-006', '1006', 'matron.ewh', 'Sr. Rekha Waghmare', 'Hospital', 'Nursing', 'Nursing Head (Matron)', 'Morning', '9800000019', '100200300006', 'SBIN0001234', 3200000, 1000000, 500000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-007', '1007', 'nurse.ewh', 'Sr. Snehal More', 'Hospital', 'Nursing', 'ICU Sister', 'Morning', '9800000009', '100200300007', 'SBIN0001234', 1800000, 600000, 300000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-008', '1008', '', 'Sr. Kavita Pawar', 'Hospital', 'Nursing', 'Ward A Sister', 'Evening', '9800011008', '100200300008', 'SBIN0001234', 1400000, 400000, 200000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-009', '1009', '', 'Br. Sachin Shinde', 'Hospital', 'Nursing', 'Male Ward Brother', 'Night', '9800011009', '100200300009', 'SBIN0001234', 1350000, 400000, 200000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-010', '1010', '', 'Br. Mahesh Gaikwad', 'Hospital', 'Nursing', 'Casualty Brother', 'Rotating', '9800011010', '100200300010', 'SBIN0001234', 1300000, 350000, 200000, TRUE, TRUE, TRUE, FALSE),
        -- OT Sisters & Brothers + Anesthetist
        (v_endo_tenant_id, 'EWH-011', '1011', '', 'Sr. Sunita Kale', 'Hospital', 'OT & ICU', 'OT Sister', 'Morning', '9800011011', '100200300011', 'SBIN0001234', 1900000, 600000, 300000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-012', '1012', '', 'Br. Akash Suryawanshi', 'Hospital', 'OT & ICU', 'OT Brother', 'Morning', '9800011012', '100200300012', 'SBIN0001234', 1450000, 400000, 200000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-013', '1013', 'anesth.ewh', 'Dr. Meera Gokhale', 'Hospital', 'OT & ICU', 'Anesthetist', 'Rotating', '9800000018', '100200300013', 'SBIN0001234', 10000000, 0, 1000000, FALSE, FALSE, FALSE, TRUE),
        -- Radiology, Front Office, Billing, Security & Housekeeping
        (v_endo_tenant_id, 'EWH-014', '1014', 'radio.ewh', 'Dr. Sameer Joshi', 'Hospital', 'Radiology', 'Radiologist', 'Morning', '9800000012', '100200300014', 'SBIN0001234', 9500000, 0, 500000, FALSE, FALSE, FALSE, TRUE),
        (v_endo_tenant_id, 'EWH-015', '1015', 'frontdesk.ewh', 'Priya Kulkarni', 'Hospital', 'Front Office', 'Reception Executive', 'Morning', '9800000004', '100200300015', 'SBIN0001234', 1200000, 400000, 200000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-016', '1016', 'billing.ewh', 'Pooja Sawant', 'Hospital', 'Billing', 'Billing Executive', 'Morning', '9800000013', '100200300016', 'SBIN0001234', 1600000, 500000, 200000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-017', '1017', 'cashier.ewh', 'Manish Tiwari', 'Hospital', 'Billing', 'Cashier', 'Evening', '9800000023', '100200300017', 'SBIN0001234', 1350000, 400000, 150000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-018', '1018', 'tpa.ewh', 'Sagar Kulkarni', 'Hospital', 'Billing', 'TPA / MJPJAY Desk', 'Morning', '9800000024', '100200300018', 'SBIN0001234', 1750000, 500000, 250000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-019', '1019', 'guard.ewh', 'Suresh Jadhav', 'Hospital', 'Security', 'Security Supervisor', 'Night', '9800000005', '100200300019', 'SBIN0001234', 1100000, 300000, 150000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-020', '1020', 'hk.ewh', 'Sunita Shinde', 'Hospital', 'Housekeeping', 'Housekeeping Supervisor', 'Morning', '9800000006', '100200300020', 'SBIN0001234', 1050000, 300000, 150000, TRUE, TRUE, TRUE, FALSE),
        -- Pathology Unit (Separate / Combined via Admin setting)
        (v_endo_tenant_id, 'PAT-001', '2001', 'lab.ewh', 'Dr. Kavita Bhosale', 'Pathology', 'Pathology', 'Pathologist', 'Morning', '9800000011', '100200300021', 'SBIN0001234', 7500000, 0, 1000000, FALSE, FALSE, FALSE, TRUE),
        (v_endo_tenant_id, 'PAT-002', '2002', 'phleb.ewh', 'Ajay Pawar', 'Pathology', 'Pathology', 'Phlebotomist', 'Morning', '9800000008', '100200300022', 'SBIN0001234', 1150000, 350000, 200000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'PAT-003', '2003', '', 'Nilesh More', 'Pathology', 'Pathology', 'Lab Technician', 'Evening', '9800012003', '100200300023', 'SBIN0001234', 1300000, 400000, 200000, TRUE, TRUE, TRUE, FALSE),
        -- Medical Store / Pharmacy Unit (Separate / Combined via Admin setting)
        (v_endo_tenant_id, 'MED-001', '3001', 'pharma.ewh', 'Nitin Kale', 'Pharmacy', 'Pharmacy', 'Chief Pharmacist', 'Morning', '9800000010', '100200300024', 'SBIN0001234', 2400000, 800000, 300000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'MED-002', '3002', '', 'Swapnil Deshmukh', 'Pharmacy', 'Pharmacy', 'Pharmacist (Shift 2)', 'Evening', '9800013002', '100200300025', 'SBIN0001234', 1500000, 400000, 200000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'MED-003', '3003', '', 'Neha Joshi', 'Pharmacy', 'Pharmacy', 'Pharmacy Assistant', 'Morning', '9800013003', '100200300026', 'SBIN0001234', 1050000, 300000, 150000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'MED-004', '3004', 'store.ewh', 'Ganesh Salunkhe', 'Pharmacy', 'Stores', 'Store Manager', 'Morning', '9800000022', '100200300027', 'SBIN0001234', 1800000, 500000, 250000, TRUE, FALSE, TRUE, FALSE),
        -- Canteen Unit (Separate / Combined via Admin setting, synced with canteen_staff)
        (v_endo_tenant_id, 'CAN-001', '4001', 'canteen.ewh', 'Ramesh Patil', 'Canteen', 'Canteen', 'Canteen Manager', 'Morning', '9800000007', '100200300028', 'SBIN0001234', 1600000, 400000, 200000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'CAN-002', '4002', '', 'Deepak Rathod', 'Canteen', 'Canteen', 'Head Cook', 'Morning', '9800014002', '100200300029', 'SBIN0001234', 1200000, 300000, 150000, TRUE, TRUE, TRUE, FALSE),
        (v_endo_tenant_id, 'CAN-003', '4003', '', 'Sanjay Kale', 'Canteen', 'Canteen', 'Assistant Cook', 'Evening', '9800014003', '100200300030', 'SBIN0001234', 950000, 250000, 100000, TRUE, TRUE, FALSE, FALSE),
        (v_endo_tenant_id, 'CAN-004', '4004', '', 'Savita Shinde', 'Canteen', 'Canteen', 'Kitchen Helper', 'Morning', '9800014004', '100200300031', 'SBIN0001234', 850000, 200000, 100000, FALSE, TRUE, FALSE, FALSE),
        (v_endo_tenant_id, 'CAN-005', '4005', '', 'Rahul Pawar', 'Canteen', 'Canteen', 'Diet Tray Runner', 'Evening', '9800014005', '100200300032', 'SBIN0001234', 900000, 200000, 100000, TRUE, TRUE, FALSE, FALSE)
    ON CONFLICT (tenant_id, employee_code) DO NOTHING;

    -- Link the remaining 9 active Endoworld demo logins so My Space is NEVER empty for any staff role
    INSERT INTO staff_employees (tenant_id, employee_code, biometric_id, username, full_name, payroll_unit, department, designation, sub_role, shift_name, phone, bank_account_no, ifsc_code, base_salary_paise, hra_paise, allowance_paise, pf_applicable, esic_applicable, pt_applicable, tds_applicable)
    VALUES
        (v_endo_tenant_id, 'EWH-021', '1021', 'endo.admin',  'Endoworld Hospital Admin', 'Hospital', 'Administration', 'Hospital Administrator', 'Hospital Admin', 'Morning', '9800000002', '100200300033', 'SBIN0001234', 9000000, 2000000, 1000000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-022', '1022', 'medsup.ewh',  'Dr. Rajeshwar Patil',      'Hospital', 'Administration', 'Medical Superintendent', 'Medical Superintendent', 'Morning', '9800000016', '100200300034', 'SBIN0001234', 14000000, 0, 2000000, FALSE, FALSE, FALSE, TRUE),
        (v_endo_tenant_id, 'EWH-023', '1023', 'hr.ewh',      'Vikram Raut',              'Hospital', 'Human Resources', 'HR Manager', 'HR Manager', 'Morning', '9800000014', '100200300035', 'SBIN0001234', 3800000, 1000000, 400000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-024', '1024', 'diet.ewh',    'Shweta Kadam',             'Canteen',  'Dietary',        'Clinical Dietitian', 'Diet Supervisor', 'Morning', '9800000020', '100200300036', 'SBIN0001234', 2400000, 600000, 300000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-025', '1025', 'physio.ewh',  'Amit Bhise',               'Hospital', 'Rehab',          'Physiotherapist', 'Physiotherapist', 'Morning', '9800000021', '100200300037', 'SBIN0001234', 2600000, 600000, 300000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-026', '1026', 'acct.ewh',    'Rohan Joshi',              'Hospital', 'Finance',        'Senior Accountant', 'Senior Accountant', 'Morning', '9800000025', '100200300038', 'SBIN0001234', 3400000, 800000, 400000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-027', '1027', 'mrd.ewh',     'Seema Gaikwad',            'Hospital', 'Medical Records','MRD Officer', 'MRD Officer', 'Morning', '9800000026', '100200300039', 'SBIN0001234', 1800000, 400000, 200000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-028', '1028', 'biomed.ewh',  'Prasad Chivate',           'Hospital', 'Biomedical',     'Biomedical Engineer', 'Biomedical Engineer', 'Morning', '9800000027', '100200300040', 'SBIN0001234', 3000000, 700000, 300000, TRUE, FALSE, TRUE, FALSE),
        (v_endo_tenant_id, 'EWH-029', '1029', 'amb.ewh',     'Sanjay More',              'Hospital', 'Emergency',      'Ambulance Driver', 'Ambulance Driver', 'Rotating', '9800000028', '100200300041', 'SBIN0001234', 1150000, 300000, 150000, TRUE, TRUE, TRUE, FALSE)
    ON CONFLICT (tenant_id, employee_code) DO NOTHING;

    -- Backfill meaningful sub_roles on existing staff_employees & user_accounts
    UPDATE staff_employees SET sub_role = designation WHERE tenant_id = v_endo_tenant_id AND sub_role = '';
    UPDATE user_accounts u SET sub_role = e.sub_role
      FROM staff_employees e
      WHERE u.tenant_id = v_endo_tenant_id AND e.tenant_id = v_endo_tenant_id AND u.username = e.username AND u.sub_role = '';

    -- Seed Hospital Holiday Calendar (idempotent)
    INSERT INTO hospital_holidays (tenant_id, holiday_date, name, holiday_type)
    VALUES
        (v_endo_tenant_id, '2026-01-26', 'Republic Day', 'Public'),
        (v_endo_tenant_id, '2026-03-19', 'Gudi Padwa', 'Festival'),
        (v_endo_tenant_id, '2026-05-01', 'Maharashtra Day', 'Public'),
        (v_endo_tenant_id, '2026-08-15', 'Independence Day', 'Public'),
        (v_endo_tenant_id, '2026-10-02', 'Gandhi Jayanti', 'Public'),
        (v_endo_tenant_id, '2026-11-08', 'Diwali (Laxmi Pujan)', 'Festival'),
        (v_endo_tenant_id, '2026-12-25', 'Christmas Day', 'Festival')
    ON CONFLICT (tenant_id, holiday_date) DO NOTHING;

    -- Seed Employee Documents & Expiring Licenses (triggers Notification Bell!)
    IF NOT EXISTS (SELECT 1 FROM employee_documents WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO employee_documents (tenant_id, employee_id, doc_type, doc_number, expiry_date, verified, notes)
        SELECT v_endo_tenant_id, id,
               CASE WHEN designation LIKE '%Doctor%' OR designation LIKE '%Cardio%' OR designation LIKE '%Anest%' OR designation LIKE '%Radio%' OR designation LIKE '%Pathologist%' THEN 'MMC_Reg'
                    WHEN designation LIKE '%Sister%' OR designation LIKE '%Brother%' OR designation LIKE '%Matron%' THEN 'MNC_Reg'
                    WHEN payroll_unit = 'Pharmacy' THEN 'PharmacyLicense'
                    ELSE 'PoliceVerification' END,
               'REG-' || employee_code,
               CASE WHEN employee_code IN ('EWH-007','MED-001','EWH-019') THEN CURRENT_DATE + 18 ELSE CURRENT_DATE + 320 END,
               TRUE,
               'Verified hospital compliance record'
        FROM staff_employees WHERE tenant_id = v_endo_tenant_id;
    END IF;

    -- Seed 2 previous months of historical payroll (2026-10, 2026-11) for Previous Salary History & 12-mo charts
    INSERT INTO payroll_runs (
        tenant_id, employee_id, payroll_month, payroll_unit, department, employee_name, role_name,
        total_days, days_present, days_absent, gross_paise, pf_paise, pf_applied_pct,
        esic_paise, esic_applied_pct, pt_paise, tds_paise, net_paise, status, locked, created_by
    )
    SELECT v_endo_tenant_id, e.id, m.mo, e.payroll_unit, e.department, e.full_name, e.designation,
           m.days, m.days - (CASE WHEN e.employee_code IN ('EWH-008','CAN-003') THEN 1 ELSE 0 END),
           CASE WHEN e.employee_code IN ('EWH-008','CAN-003') THEN 1 ELSE 0 END,
           (e.base_salary_paise + e.hra_paise + e.allowance_paise),
           CASE WHEN e.pf_applicable THEN ROUND(e.base_salary_paise * 0.12)::bigint ELSE 0 END,
           CASE WHEN e.pf_applicable THEN 12.0 ELSE 0 END,
           CASE WHEN e.esic_applicable AND (e.base_salary_paise + e.hra_paise + e.allowance_paise) <= 2100000 THEN ROUND((e.base_salary_paise + e.hra_paise + e.allowance_paise) * 0.0075)::bigint ELSE 0 END,
           CASE WHEN e.esic_applicable AND (e.base_salary_paise + e.hra_paise + e.allowance_paise) <= 2100000 THEN 0.75 ELSE 0 END,
           CASE WHEN e.pt_applicable AND (e.base_salary_paise + e.hra_paise + e.allowance_paise) >= 1000000 THEN 20000 ELSE 0 END,
           CASE WHEN e.tds_applicable THEN ROUND((e.base_salary_paise + e.hra_paise + e.allowance_paise) * 0.10)::bigint ELSE 0 END,
           (e.base_salary_paise + e.hra_paise + e.allowance_paise)
             - (CASE WHEN e.pf_applicable THEN ROUND(e.base_salary_paise * 0.12)::bigint ELSE 0 END)
             - (CASE WHEN e.esic_applicable AND (e.base_salary_paise + e.hra_paise + e.allowance_paise) <= 2100000 THEN ROUND((e.base_salary_paise + e.hra_paise + e.allowance_paise) * 0.0075)::bigint ELSE 0 END)
             - (CASE WHEN e.pt_applicable AND (e.base_salary_paise + e.hra_paise + e.allowance_paise) >= 1000000 THEN 20000 ELSE 0 END)
             - (CASE WHEN e.tds_applicable THEN ROUND((e.base_salary_paise + e.hra_paise + e.allowance_paise) * 0.10)::bigint ELSE 0 END),
           'Paid', TRUE, 'hr.ewh'
    FROM staff_employees e
    CROSS JOIN (VALUES ('2026-10', 31), ('2026-11', 30)) AS m(mo, days)
    WHERE e.tenant_id = v_endo_tenant_id
    ON CONFLICT (tenant_id, employee_id, payroll_month) WHERE employee_id IS NOT NULL DO NOTHING;

    -- Seed recent 5 days of attendance for all employees so My Attendance is populated for every role
    INSERT INTO staff_attendance (tenant_id, employee_id, attendance_date, shift_name, status, check_in_time, check_out_time, is_night_shift, source, marked_by)
    SELECT v_endo_tenant_id, e.id, CURRENT_DATE - g.d,
           CASE WHEN e.shift_name = 'Night' THEN 'Night' ELSE 'Morning' END,
           'Present',
           CASE WHEN e.shift_name = 'Night' THEN '22:00' ELSE '09:02' END,
           CASE WHEN e.shift_name = 'Night' THEN '06:05' ELSE '17:10' END,
           (e.shift_name = 'Night'),
           'Biometric', 'ESSL-MAIN-01'
    FROM staff_employees e
    CROSS JOIN generate_series(1, 5) AS g(d)
    WHERE e.tenant_id = v_endo_tenant_id
    ON CONFLICT (tenant_id, employee_id, attendance_date) DO NOTHING;

    -- Seed historical Canteen orders across Today, Yesterday, Last Month & Last Year for charts & period filters
    IF (SELECT COUNT(*) FROM canteen_orders WHERE tenant_id = v_endo_tenant_id) < 6 THEN
        INSERT INTO canteen_orders (tenant_id, order_channel, bed_code, diet_type, items, total_paise, delivery_status, delivered_by, created_at)
        VALUES
            (v_endo_tenant_id, 'IPDDiet', 'ICU-1', 'Diabetic', '[{"name":"Diabetic Moong Khichdi","qty":1}]'::jsonb, 14000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '1 hour'),
            (v_endo_tenant_id, 'VisitorPOS', '', 'Normal', '[{"name":"Special Veg Thali","qty":2}]'::jsonb, 26000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '2 hours'),
            (v_endo_tenant_id, 'StaffCoupon', '', 'Normal', '[{"name":"Masala Tea & Poha","qty":4}]'::jsonb, 16000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '1 day'),
            (v_endo_tenant_id, 'WhatsAppRoom', 'PVT-201', 'Soft', '[{"name":"Dal Rice & Soup","qty":1}]'::jsonb, 18000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '1 day'),
            (v_endo_tenant_id, 'VisitorPOS', '', 'Normal', '[{"name":"Veg Thali","qty":8}]'::jsonb, 96000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '32 days'),
            (v_endo_tenant_id, 'IPDDiet', 'GEN-102', 'Renal', '[{"name":"Low-Sodium Renal Meal","qty":5}]'::jsonb, 75000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '35 days'),
            (v_endo_tenant_id, 'VisitorPOS', '', 'Normal', '[{"name":"Corporate Diet Catering","qty":25}]'::jsonb, 350000, 'Delivered', 'canteen.ewh', NOW() - INTERVAL '370 days');
    END IF;

    -- Seed Canteen menu items if empty
    IF NOT EXISTS (SELECT 1 FROM canteen_menu_items WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO canteen_menu_items (tenant_id, name, category, diet_tag, price_paise, available)
        VALUES
            (v_endo_tenant_id, 'Special Veg Thali', 'Lunch', 'Normal', 13000, TRUE),
            (v_endo_tenant_id, 'Diabetic Moong Khichdi', 'Diet', 'Diabetic', 14000, TRUE),
            (v_endo_tenant_id, 'Renal Low-Salt Dal Rice', 'Diet', 'Renal', 15000, TRUE),
            (v_endo_tenant_id, 'Kanda Poha & Tea', 'Breakfast', 'Normal', 5000, TRUE),
            (v_endo_tenant_id, 'Vegetable Clear Soup', 'Dinner', 'Liquid', 9000, TRUE);
    END IF;

    -- Seed historical Pharmacy orders across Today, Yesterday, Last Month & Last Year
    IF (SELECT COUNT(*) FROM pharmacy_orders WHERE tenant_id = v_endo_tenant_id) < 4 THEN
        INSERT INTO pharmacy_orders (tenant_id, order_no, patient_name, patient_phone, doctor_name, items, total_paise, status, notes, created_by, created_at)
        VALUES
            (v_endo_tenant_id, 'RX-HIST-001', 'Asha Kulkarni', '9822011111', 'dr.deshmukh', '[{"name":"Tab Telmisartan 40mg"}]'::jsonb, 42000, 'Dispensed', 'Today Rx', 'pharma.ewh', NOW() - INTERVAL '2 hours'),
            (v_endo_tenant_id, 'RX-HIST-002', 'Rajesh Deshpande', '9822022222', 'dr.deshmukh', '[{"name":"Tab Metformin 500mg"}]'::jsonb, 68000, 'Dispensed', 'Yesterday Rx', 'pharma.ewh', NOW() - INTERVAL '1 day'),
            (v_endo_tenant_id, 'RX-HIST-003', 'Meena Jadhav', '9822033333', 'dr.deshmukh', '[{"name":"Inj Ceftriaxone 1g"}]'::jsonb, 145000, 'Dispensed', 'Last Month Rx', 'pharma.ewh', NOW() - INTERVAL '33 days'),
            (v_endo_tenant_id, 'RX-HIST-004', 'Suresh Pawar', '9822044444', 'dr.deshmukh', '[{"name":"Cardiac Kit"}]'::jsonb, 325000, 'Dispensed', 'Last Year Rx', 'pharma.ewh', NOW() - INTERVAL '372 days');
    END IF;

    -- Seed Pharmacy Short-Book demo items & Canteen Wastage demo rows
    IF NOT EXISTS (SELECT 1 FROM pharmacy_short_book WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO pharmacy_short_book (tenant_id, drug_name, generic_name, requested_qty, requested_by, priority, status, notes)
        VALUES
            (v_endo_tenant_id, 'Inj Meropenem 1g', 'Meropenem', 20, 'dr.deshmukh', 'Urgent', 'Pending', 'ICU reserve'),
            (v_endo_tenant_id, 'Tab Rosuvastatin 20mg', 'Rosuvastatin', 100, 'pharma.ewh', 'Normal', 'Ordered', 'Monthly OPD stock');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM canteen_wastage WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO canteen_wastage (tenant_id, waste_date, item_name, quantity, unit, est_loss_paise, reason, recorded_by)
        VALUES
            (v_endo_tenant_id, CURRENT_DATE - 1, 'Mixed Dal (Evening)', 1.5, 'kg', 18000, 'Leftover', 'canteen.ewh'),
            (v_endo_tenant_id, CURRENT_DATE - 3, 'Tomatoes', 2.0, 'kg', 9000, 'Spoilage', 'canteen.ewh');
    END IF;

    -- v15 Enterprise Parity Seeds: SuperAdmin sub-role, Tariffs, NABH Incidents, Branding, SaaS Subscriptions
    UPDATE user_accounts SET sub_role = 'Platform Owner' WHERE tenant_id = v_super_tenant_id AND username = 'super.admin' AND sub_role = '';

    INSERT INTO hospital_tariffs (tenant_id, item_code, category, name, self_rate_paise, tpa_rate_paise, mjpjay_rate_paise, ward_category)
    VALUES
        (v_endo_tenant_id, 'OPD-CARD', 'OPD', 'Cardiology Specialist Consultation', 80000, 100000, 50000, 'All'),
        (v_endo_tenant_id, 'BED-GEN',  'Bed', 'General Ward Daily Bed Charge', 180000, 220000, 150000, 'General'),
        (v_endo_tenant_id, 'BED-ICU',  'ICU', 'ICU Wing Bed + Monitoring Charge', 850000, 950000, 600000, 'ICU'),
        (v_endo_tenant_id, 'PKG-ANGIO','SurgeryPackage', 'Coronary Angiography Package', 1800000, 2400000, 1500000, 'CCU'),
        (v_endo_tenant_id, 'PKG-CAT',  'SurgeryPackage', 'Phaco Cataract w/ IOL Package', 2200000, 2800000, 1800000, 'DayCare'),
        (v_endo_tenant_id, 'LAB-CBC',  'Lab', 'Complete Blood Count (CBC)', 35000, 45000, 25000, 'All'),
        (v_endo_tenant_id, 'RAD-MRI',  'Radiology', 'MRI Brain Plain', 550000, 680000, 400000, 'All')
    ON CONFLICT (tenant_id, item_code) DO NOTHING;

    IF NOT EXISTS (SELECT 1 FROM quality_incidents WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO quality_incidents (tenant_id, incident_no, incident_date, category, severity, department, description, capa_notes, status, reported_by)
        VALUES
            (v_endo_tenant_id, 'INC-2026-001', CURRENT_DATE - 2, 'NearMiss', 'Low', 'Pharmacy', 'Look-alike sound-alike vial spotted during morning audit', 'Separated into red LASA shelf', 'Closed', 'pharma.ewh'),
            (v_endo_tenant_id, 'INC-2026-002', CURRENT_DATE - 1, 'NeedleStick', 'Moderate', 'ICU', 'Minor sharp disposal incident during shift handover', 'Post-exposure prophylaxis checklist completed', 'Investigating', 'nurse.ewh');
    END IF;

    INSERT INTO hospital_branding (tenant_id, tagline, address, phone, email, gstin, nabh_number, brand_color)
    VALUES
        (v_endo_tenant_id, 'Super Specialty Heart, Gastro & Endo Care', 'Cidco N-2, Chhatrapati Sambhajinagar, Maharashtra', '+91 240 248 1100', 'care@endoworldhospital.com', '27AABCE1234F1Z5', 'NABH-SHCO-2026-412', '#0f766e')
    ON CONFLICT (tenant_id) DO NOTHING;

    INSERT INTO saas_subscriptions (tenant_id, plan_name, mrr_paise, max_beds, max_users, ai_monthly_quota)
    VALUES
        (v_endo_tenant_id, 'Enterprise', 4500000, 250, 400, 15000),
        (v_khand_tenant_id, 'Pro', 2500000, 100, 150, 5000)
    ON CONFLICT (tenant_id) DO NOTHING;

    -- v16 Enable all 18 specialty packs for Endoworld demo
    INSERT INTO tenant_specialties (tenant_id, pack_key, enabled)
    VALUES
        (v_endo_tenant_id, 'neurology', TRUE),
        (v_endo_tenant_id, 'maternity_labor', TRUE),
        (v_endo_tenant_id, 'endocrinology', TRUE),
        (v_endo_tenant_id, 'dermatology', TRUE),
        (v_endo_tenant_id, 'ent', TRUE),
        (v_endo_tenant_id, 'gastroenterology', TRUE),
        (v_endo_tenant_id, 'pulmonology', TRUE),
        (v_endo_tenant_id, 'urology_nephrology', TRUE)
    ON CONFLICT (tenant_id, pack_key) DO NOTHING;

    -- v16 Seed Enterprise Ops Plus modules (idempotent)
    IF NOT EXISTS (SELECT 1 FROM mgps_logs WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO mgps_logs (tenant_id, gas_type, manifold_psi, jumbo_full, jumbo_empty, d_type_full, status, notes, logged_by)
        VALUES
            (v_endo_tenant_id, 'O2', 58.5, 14, 4, 18, 'Normal', 'Morning manifold check OK', 'biomed.ewh'),
            (v_endo_tenant_id, 'N2O', 52.0, 3, 1, 4, 'Low', 'Refill order queued with gas vendor', 'biomed.ewh');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM hospital_licenses WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO hospital_licenses (tenant_id, license_name, authority, license_no, valid_until, status)
        VALUES
            (v_endo_tenant_id, 'Fire Safety NOC', 'Chhatrapati Sambhajinagar Municipal Corp', 'FIRE-CSN-2026-88', CURRENT_DATE + 45, 'ExpiringSoon'),
            (v_endo_tenant_id, 'MPCB Bio-Medical Waste Consent', 'MPCB Maharashtra', 'MPCB-BMW-4102', CURRENT_DATE + 290, 'Active'),
            (v_endo_tenant_id, 'AERB X-Ray & CT License', 'Atomic Energy Regulatory Board', 'AERB-MH-9921', CURRENT_DATE + 380, 'Active'),
            (v_endo_tenant_id, 'NDPS Narcotics License', 'FDA Maharashtra', 'NDPS-CSN-109', CURRENT_DATE + 180, 'Active');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM oncall_roster WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO oncall_roster (tenant_id, department, doctor_name, phone, shift_label)
        VALUES
            (v_endo_tenant_id, 'Cardiology', 'Dr. Arvind Deshmukh', '9800000003', 'Night On-Call'),
            (v_endo_tenant_id, 'Anesthesia', 'Dr. Meera Gokhale', '9800000018', '24x7 OT On-Call'),
            (v_endo_tenant_id, 'Emergency / RMO', 'Dr. Nikhil Deshpande', '9800000017', 'Night Duty');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM hai_surveillance WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO hai_surveillance (tenant_id, report_month, ward_name, indicator, events_count, device_days, rate_value, notes, recorded_by)
        VALUES
            (v_endo_tenant_id, '2026-12', 'ICU', 'HandHygiene', 88, 100, 88.0, 'WHO 5-moments audit compliance', 'matron.ewh'),
            (v_endo_tenant_id, '2026-12', 'ICU', 'CLABSI', 1, 420, 2.38, 'Within NABH benchmark', 'matron.ewh');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM fleet_vehicles WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO fleet_vehicles (tenant_id, vehicle_no, vehicle_type, insurance_expiry, puc_expiry, fitness_expiry, oxygen_ready, aed_ready, status)
        VALUES
            (v_endo_tenant_id, 'MH-20-AB-1081', 'ALS Ambulance', CURRENT_DATE + 180, CURRENT_DATE + 90, CURRENT_DATE + 240, TRUE, TRUE, 'Ready'),
            (v_endo_tenant_id, 'MH-20-AB-1082', 'BLS Ambulance', CURRENT_DATE + 40, CURRENT_DATE + 60, CURRENT_DATE + 150, TRUE, FALSE, 'Ready');
    END IF;
    IF NOT EXISTS (SELECT 1 FROM patient_feedback WHERE tenant_id = v_endo_tenant_id) THEN
        INSERT INTO patient_feedback (tenant_id, patient_name, department, rating, comments, pro_followup_status)
        VALUES
            (v_endo_tenant_id, 'Asha Kulkarni', 'Cardiology', 5, 'Very smooth discharge & caring nursing staff', 'GoogleReviewSent'),
            (v_endo_tenant_id, 'Rajesh Deshpande', 'Billing', 3, 'TPA pre-auth took longer than expected', 'Escalated');
    END IF;
END $$;

COMMIT;
