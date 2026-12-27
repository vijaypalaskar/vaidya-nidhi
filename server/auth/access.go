package auth

import (
	"net/http"
	"strings"
)

// CanAccess enforces strict per-role, per-path allow-lists across Web, Super-Admin, and 3 Mobile Apps.
func CanAccess(role, method, path string) bool {
	if role == "SuperAdmin" {
		return true
	}
	if path == "/api/session" && method == http.MethodGet {
		return role != ""
	}
	if path == "/api/mobile/devices" && method == http.MethodPost {
		return role != ""
	}
	if strings.HasPrefix(path, "/api/tenants") {
		return path == "/api/tenants/current" && method == http.MethodGet
	}
	if role == "HospitalAdmin" {
		return true
	}
	// Mobile app routes
	if strings.HasPrefix(path, "/api/mobile/consumer/") {
		return role == "Patient" || role == "Family" || role == "Doctor"
	}
	if strings.HasPrefix(path, "/api/mobile/doctor/") {
		return role == "Doctor"
	}
	if strings.HasPrefix(path, "/api/mobile/field/") {
		return role == "Security" || role == "Housekeeping" || role == "CanteenStaff" || role == "Phlebotomist" || role == "Nurse"
	}
	// Staff web routes
	switch role {
	case "Doctor", "Nurse":
		return strings.HasPrefix(path, "/api/clinical/") ||
			strings.HasPrefix(path, "/api/specialties/") ||
			strings.HasPrefix(path, "/api/ai/") ||
			strings.HasPrefix(path, "/api/files/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			strings.HasPrefix(path, "/api/pharmacy/indents") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Reception":
		return strings.HasPrefix(path, "/api/clinical/patients") ||
			strings.HasPrefix(path, "/api/clinical/opd") ||
			strings.HasPrefix(path, "/api/clinical/wards") ||
			strings.HasPrefix(path, "/api/clinical/beds") ||
			strings.HasPrefix(path, "/api/clinical/admissions") ||
			strings.HasPrefix(path, "/api/finance/invoices") ||
			strings.HasPrefix(path, "/api/sync/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Pharmacist":
		return strings.HasPrefix(path, "/api/pharmacy/") ||
			strings.HasPrefix(path, "/api/sync/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "LabTech", "Radiologist":
		return strings.HasPrefix(path, "/api/clinical/diagnostics") ||
			strings.HasPrefix(path, "/api/clinical/dicom/") ||
			strings.HasPrefix(path, "/api/specialties/") ||
			strings.HasPrefix(path, "/api/files/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Billing":
		return strings.HasPrefix(path, "/api/finance/") ||
			strings.HasPrefix(path, "/api/sync/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "HR":
		return strings.HasPrefix(path, "/api/ops/contracts") ||
			strings.HasPrefix(path, "/api/ops/compliance") ||
			strings.HasPrefix(path, "/api/users") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "ReferringGP":
		return (path == "/api/clinical/patients" && method == http.MethodGet) ||
			(path == "/api/clinical/opd" && (method == http.MethodGet || method == http.MethodPost))
	case "Security", "Housekeeping", "CanteenStaff", "Phlebotomist":
		return strings.HasPrefix(path, "/api/ops/canteen") ||
			strings.HasPrefix(path, "/api/mobile/field/")
	case "Patient", "Family":
		return strings.HasPrefix(path, "/api/mobile/consumer/") ||
			strings.HasPrefix(path, "/api/pdf/")
	default:
		return false
	}
}
