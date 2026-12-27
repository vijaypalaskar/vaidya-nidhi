package auth

import "testing"

func TestCanAccessRBAC(t *testing.T) {
	if !CanAccess("SuperAdmin", "POST", "/api/tenants") {
		t.Fatal("SuperAdmin must create tenants")
	}
	if CanAccess("Patient", "POST", "/api/tenants") {
		t.Fatal("Patient must not create tenants")
	}
	if CanAccess("Patient", "GET", "/api/clinical/patients") {
		t.Fatal("Patient must not list hospital patients")
	}
	if !CanAccess("Patient", "GET", "/api/mobile/consumer/locker") {
		t.Fatal("Patient must access consumer health locker")
	}
	if !CanAccess("Doctor", "POST", "/api/ai/soap-from-voice") {
		t.Fatal("Doctor must access AI SOAP scribe")
	}
	if !CanAccess("Security", "POST", "/api/mobile/field/sos") {
		t.Fatal("Security must trigger Code Violet SOS")
	}
	if !CanAccess("Patient", "POST", "/api/mobile/devices") || !CanAccess("Doctor", "POST", "/api/mobile/devices") {
		t.Fatal("Mobile roles must register FCM tokens")
	}
	if !CanAccess("BiomedicalEngineer", "GET", "/api/ops/assets") {
		t.Fatal("BiomedicalEngineer must access biomedical assets")
	}
	if CanAccess("Reception", "POST", "/api/ops/vouchers") {
		t.Fatal("Reception must not create expense vouchers")
	}
	if !CanAccess("Cashier", "POST", "/api/ops/vouchers") {
		t.Fatal("Cashier must access expense vouchers")
	}
	if !CanAccess("HR", "GET", "/api/hr/employees") || !CanAccess("HR", "POST", "/api/hr/payroll/generate-bulk") {
		t.Fatal("HR must access employee directory and bulk payroll")
	}
	if !CanAccess("Security", "GET", "/api/hr/me/slips") || !CanAccess("Nurse", "GET", "/api/hr/me/attendance") {
		t.Fatal("All staff must access My Space self-service")
	}
	if CanAccess("Security", "GET", "/api/hr/employees") || CanAccess("Reception", "GET", "/api/hr/payroll") {
		t.Fatal("Non-HR staff must not access full HR payroll")
	}
	if !CanAccess("CanteenStaff", "GET", "/api/hr/employees") {
		t.Fatal("CanteenStaff must access unit-scoped HR endpoints")
	}
	if CanAccess("Patient", "GET", "/api/hr/me/slips") {
		t.Fatal("Patient must not access staff My Space")
	}
}

func TestCanAssignRole(t *testing.T) {
	if !CanAssignRole("SuperAdmin", "SuperAdmin") {
		t.Fatal("SuperAdmin must be able to assign SuperAdmin")
	}
	if CanAssignRole("HospitalAdmin", "SuperAdmin") {
		t.Fatal("HospitalAdmin must NOT escalate to SuperAdmin")
	}
	if !CanAssignRole("HospitalAdmin", "AssistantDoctor") {
		t.Fatal("HospitalAdmin must assign hospital roles")
	}
	if CanAssignRole("HR", "HospitalAdmin") || CanAssignRole("HR", "SuperAdmin") || CanAssignRole("HR", "MedicalSuperintendent") {
		t.Fatal("HR must NOT assign admin roles")
	}
	if !CanAssignRole("HR", "Nurse") {
		t.Fatal("HR must assign staff roles")
	}
	if CanAssignRole("Doctor", "Nurse") {
		t.Fatal("Doctor must NOT assign roles")
	}
}
