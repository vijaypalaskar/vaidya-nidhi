package auth

import (
	"net/http"
	"strings"
)

// CanAssignRole enforces server-side privilege-escalation prevention.
func CanAssignRole(actorRole, targetRole string) bool {
	if actorRole == "SuperAdmin" {
		return targetRole != ""
	}
	if actorRole == "HospitalAdmin" {
		return targetRole != "" && targetRole != "SuperAdmin"
	}
	if actorRole == "HR" {
		return targetRole != "" && targetRole != "SuperAdmin" && targetRole != "HospitalAdmin" && targetRole != "MedicalSuperintendent"
	}
	return false
}

// CanAccess enforces strict per-role, per-path allow-lists across all 30 Palash-aligned roles.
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
	if path == "/api/events/stream" && method == http.MethodGet {
		return role != ""
	}
	if path == "/api/ops/notices" && method == http.MethodGet {
		return role != ""
	}
	if (path == "/api/analytics/dashboard" || path == "/api/notifications/summary" || path == "/api/auth/change-password" || path == "/api/auth/stop-impersonation" || path == "/api/plans/catalog" || path == "/api/plans/my-usage" || path == "/api/settings/tenant-config" || path == "/api/hr/holidays" || (path == "/api/settings/branding" && method == http.MethodGet) || (path == "/api/ops/tariffs" && method == http.MethodGet)) && role != "" {
		if path == "/api/hr/holidays" && method != http.MethodGet {
			return role == "HospitalAdmin" || role == "MedicalSuperintendent" || role == "HR"
		}
		return true
	}
	if (strings.HasPrefix(path, "/api/ops/fire-safety/") || strings.HasPrefix(path, "/api/onboarding/guide")) && role != "" && role != "Patient" && role != "Family" {
		return true
	}
	if strings.HasPrefix(path, "/api/billing/subscription/") && (role == "Pharmacist" || role == "StoreManager") {
		return true
	}
	if strings.HasPrefix(path, "/api/auth/impersonate/") && (role == "HospitalAdmin" || role == "MedicalSuperintendent") {
		return true
	}
	if strings.HasPrefix(path, "/api/ops/incidents") && role != "" && role != "Patient" && role != "Family" {
		return true
	}
	if (path == "/api/clinical/terminology" || strings.HasPrefix(path, "/api/ops/oncall") || strings.HasPrefix(path, "/api/ops/porters") || strings.HasPrefix(path, "/api/ops/sbar") || strings.HasPrefix(path, "/api/ops/feedback")) && role != "" && role != "Patient" && role != "Family" {
		return true
	}
	if (strings.HasPrefix(path, "/api/ops/mgps") || strings.HasPrefix(path, "/api/ops/mortuary") || strings.HasPrefix(path, "/api/ops/hai") || strings.HasPrefix(path, "/api/ops/rfqs") || strings.HasPrefix(path, "/api/ops/licenses") || strings.HasPrefix(path, "/api/ops/crm") || strings.HasPrefix(path, "/api/ops/charity") || strings.HasPrefix(path, "/api/ops/fleet") || path == "/api/ops/compliance/nabh-dossier-pdf") && role != "" && role != "Patient" && role != "Family" {
		return true
	}
	if path == "/api/clinical/cdss/check" && (role == "Doctor" || role == "AssistantDoctor" || role == "Anesthetist" || role == "Pharmacist") {
		return true
	}
	if strings.HasPrefix(path, "/api/pharmacy/short-book") && (role == "Doctor" || role == "AssistantDoctor" || role == "Nurse" || role == "NursingHead") {
		return true
	}
	// Self-service "My Space" (Attendance, Leave apply, Salary Slips & PDF, Documents) for all logged-in staff
	if role != "" && role != "Patient" && role != "Family" {
		if strings.HasPrefix(path, "/api/hr/me/") || (path == "/api/ops/leaves" && method == http.MethodPost) {
			return true
		}
		if strings.HasPrefix(path, "/api/hr/payroll/") && strings.HasSuffix(path, "/slip-pdf") && method == http.MethodGet {
			return true
		}
	}
	if strings.HasPrefix(path, "/api/tenants") {
		return path == "/api/tenants/current" && method == http.MethodGet
	}
	if role == "HospitalAdmin" || role == "MedicalSuperintendent" {
		return true
	}
	// Mobile app routes
	if strings.HasPrefix(path, "/api/mobile/consumer/") {
		return role == "Patient" || role == "Family" || role == "Doctor"
	}
	if strings.HasPrefix(path, "/api/mobile/doctor/") {
		return role == "Doctor" || role == "AssistantDoctor" || role == "Anesthetist"
	}
	if strings.HasPrefix(path, "/api/mobile/field/") {
		return role == "Security" || role == "Housekeeping" || role == "CanteenStaff" ||
			role == "Phlebotomist" || role == "Nurse" || role == "NursingHead" || role == "AmbulanceDriver"
	}
	switch role {
	case "Doctor", "AssistantDoctor", "Anesthetist", "Nurse", "NursingHead", "Physiotherapist":
		return strings.HasPrefix(path, "/api/clinical/") ||
			strings.HasPrefix(path, "/api/specialties/") ||
			strings.HasPrefix(path, "/api/ai/") ||
			strings.HasPrefix(path, "/api/files/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			strings.HasPrefix(path, "/api/pharmacy/indents") ||
			strings.HasPrefix(path, "/api/ops/helpdesk") ||
			strings.HasPrefix(path, "/api/ops/notices") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Dietitian":
		return strings.HasPrefix(path, "/api/ops/canteen") ||
			strings.HasPrefix(path, "/api/hr/") ||
			strings.HasPrefix(path, "/api/clinical/admissions") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Reception":
		return strings.HasPrefix(path, "/api/clinical/patients") ||
			strings.HasPrefix(path, "/api/clinical/opd") ||
			strings.HasPrefix(path, "/api/clinical/wards") ||
			strings.HasPrefix(path, "/api/clinical/beds") ||
			strings.HasPrefix(path, "/api/clinical/admissions") ||
			strings.HasPrefix(path, "/api/clinical/emergency") ||
			strings.HasPrefix(path, "/api/clinical/consents") ||
			strings.HasPrefix(path, "/api/clinical/doctor-schedules") ||
			strings.HasPrefix(path, "/api/finance/invoices") ||
			strings.HasPrefix(path, "/api/finance/deposits") ||
			strings.HasPrefix(path, "/api/finance/cash-shifts") ||
			strings.HasPrefix(path, "/api/ops/helpdesk") ||
			strings.HasPrefix(path, "/api/sync/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Pharmacist", "StoreManager":
		return strings.HasPrefix(path, "/api/pharmacy/") ||
			strings.HasPrefix(path, "/api/ops/stores") ||
			strings.HasPrefix(path, "/api/hr/") ||
			strings.HasPrefix(path, "/api/users") ||
			strings.HasPrefix(path, "/api/files") ||
			strings.HasPrefix(path, "/api/ops/vouchers") ||
			strings.HasPrefix(path, "/api/sync/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "LabTech", "Radiologist":
		return strings.HasPrefix(path, "/api/clinical/diagnostics") ||
			strings.HasPrefix(path, "/api/clinical/blood") ||
			strings.HasPrefix(path, "/api/clinical/dicom/") ||
			strings.HasPrefix(path, "/api/hr/") ||
			strings.HasPrefix(path, "/api/users") ||
			strings.HasPrefix(path, "/api/specialties/") ||
			strings.HasPrefix(path, "/api/files/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "Billing", "Cashier", "TPADesk", "Accountant":
		return strings.HasPrefix(path, "/api/finance/") ||
			strings.HasPrefix(path, "/api/ops/vouchers") ||
			(role == "Accountant" && strings.HasPrefix(path, "/api/hr/")) ||
			strings.HasPrefix(path, "/api/clinical/admissions") ||
			strings.HasPrefix(path, "/api/sync/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "MRD":
		return strings.HasPrefix(path, "/api/clinical/patients") ||
			strings.HasPrefix(path, "/api/clinical/admissions") ||
			strings.HasPrefix(path, "/api/ops/compliance") ||
			strings.HasPrefix(path, "/api/files/") ||
			strings.HasPrefix(path, "/api/pdf/") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "BiomedicalEngineer":
		return strings.HasPrefix(path, "/api/ops/assets") ||
			strings.HasPrefix(path, "/api/ops/helpdesk") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "HR":
		return strings.HasPrefix(path, "/api/hr/") ||
			strings.HasPrefix(path, "/api/ops/contracts") ||
			strings.HasPrefix(path, "/api/ops/compliance") ||
			strings.HasPrefix(path, "/api/ops/leaves") ||
			strings.HasPrefix(path, "/api/ops/payroll") ||
			strings.HasPrefix(path, "/api/ops/notices") ||
			strings.HasPrefix(path, "/api/users") ||
			(path == "/api/dashboard" && method == http.MethodGet)
	case "ReferringGP":
		return (path == "/api/clinical/patients" && method == http.MethodGet) ||
			(path == "/api/clinical/opd" && (method == http.MethodGet || method == http.MethodPost))
	case "CanteenStaff":
		return strings.HasPrefix(path, "/api/ops/canteen") ||
			strings.HasPrefix(path, "/api/hr/") ||
			strings.HasPrefix(path, "/api/users") ||
			strings.HasPrefix(path, "/api/ops/helpdesk") ||
			strings.HasPrefix(path, "/api/mobile/field/")
	case "Security", "Housekeeping", "Phlebotomist", "AmbulanceDriver":
		return strings.HasPrefix(path, "/api/ops/helpdesk") ||
			strings.HasPrefix(path, "/api/mobile/field/")
	case "Patient", "Family":
		return strings.HasPrefix(path, "/api/mobile/consumer/") ||
			strings.HasPrefix(path, "/api/pdf/")
	default:
		return false
	}
}
