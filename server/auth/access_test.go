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
}
