package operations

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerV20FireAndOnboardingRoutes(mux *http.ServeMux) {
	// Fire Safety Alarm (Code Red), Equipment Register & Mock Drills
	mux.HandleFunc("GET /api/ops/fire-safety/summary", h.getFireSafetySummary)
	mux.HandleFunc("POST /api/ops/fire-safety/alarms", h.triggerFireAlarm)
	mux.HandleFunc("PATCH /api/ops/fire-safety/alarms/{id}", h.updateFireAlarm)
	mux.HandleFunc("POST /api/ops/fire-safety/equipment", h.createFireEquipment)
	mux.HandleFunc("PATCH /api/ops/fire-safety/equipment/{id}", h.updateFireEquipment)
	mux.HandleFunc("DELETE /api/ops/fire-safety/equipment/{id}", h.deleteFireEquipment)
	mux.HandleFunc("POST /api/ops/fire-safety/drills", h.createFireDrill)

	// Interactive Onboarding Guide (auto-detected + manual override per tenant mode)
	mux.HandleFunc("GET /api/onboarding/guide", h.getOnboardingGuide)
	mux.HandleFunc("POST /api/onboarding/guide/{step_key}", h.setOnboardingStep)
}

func canManageFireSafety(role string) bool {
	switch role {
	case "SuperAdmin", "HospitalAdmin", "MedicalSuperintendent", "Security", "BiomedicalEngineer", "NursingHead", "Pharmacist", "StoreManager", "LabTech":
		return true
	}
	return false
}

func (h *handler) getFireSafetySummary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	alarms := make([]map[string]any, 0)
	activeAlarms := make([]map[string]any, 0)
	equipment := make([]map[string]any, 0)
	drills := make([]map[string]any, 0)
	dueOrExpired := 0

	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if rows, err := tx.Query(r.Context(), `
			SELECT id, alarm_code, zone_name, floor_label, severity, trigger_source, description, status,
			       triggered_by, acknowledged_by, cleared_by, triggered_at, acknowledged_at, cleared_at
			FROM fire_alarms WHERE tenant_id = $1::uuid
			ORDER BY CASE WHEN status='Active' THEN 0 WHEN status='Acknowledged' THEN 1 ELSE 2 END, id DESC
			LIMIT 50
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var aid int64
				var code, zone, floor, sev, src, desc, st, trigBy, ackBy, clrBy string
				var trigAt time.Time
				var ackAt, clrAt *time.Time
				if rows.Scan(&aid, &code, &zone, &floor, &sev, &src, &desc, &st, &trigBy, &ackBy, &clrBy, &trigAt, &ackAt, &clrAt) == nil {
					item := map[string]any{
						"id": aid, "alarm_code": code, "zone_name": zone, "floor_label": floor,
						"severity": sev, "trigger_source": src, "description": desc, "status": st,
						"triggered_by": trigBy, "acknowledged_by": ackBy, "cleared_by": clrBy,
						"triggered_at": trigAt, "acknowledged_at": ackAt, "cleared_at": clrAt,
					}
					alarms = append(alarms, item)
					if st == "Active" || st == "Acknowledged" {
						activeAlarms = append(activeAlarms, item)
					}
				}
			}
		}
		if rows, err := tx.Query(r.Context(), `
			SELECT id, asset_tag, equipment_type, floor_zone, COALESCE(last_inspected::text,''), COALESCE(next_due_date::text,''), status, notes, updated_by
			FROM fire_equipment WHERE tenant_id = $1::uuid
			ORDER BY CASE WHEN status IN ('Expired','NeedsRefill') THEN 0 WHEN status='DueSoon' THEN 1 ELSE 2 END, next_due_date ASC NULLS LAST
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var eid int64
				var tag, etype, zone, lastI, nextD, st, notes, ub string
				if rows.Scan(&eid, &tag, &etype, &zone, &lastI, &nextD, &st, &notes, &ub) == nil {
					if st == "DueSoon" || st == "Expired" || st == "NeedsRefill" {
						dueOrExpired++
					}
					equipment = append(equipment, map[string]any{
						"id": eid, "asset_tag": tag, "equipment_type": etype, "floor_zone": zone,
						"last_inspected": lastI, "next_due_date": nextD, "status": st, "notes": notes, "updated_by": ub,
					})
				}
			}
		}
		if rows, err := tx.Query(r.Context(), `
			SELECT id, drill_date::text, zone_name, participants_count, evacuation_seconds, coordinator, observations, passed, created_by
			FROM fire_drills WHERE tenant_id = $1::uuid
			ORDER BY drill_date DESC, id DESC LIMIT 30
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var did int64
				var ddate, zone, coord, obs, cb string
				var count, secs int
				var passed bool
				if rows.Scan(&did, &ddate, &zone, &count, &secs, &coord, &obs, &passed, &cb) == nil {
					drills = append(drills, map[string]any{
						"id": did, "drill_date": ddate, "zone_name": zone, "participants_count": count,
						"evacuation_seconds": secs, "coordinator": coord, "observations": obs, "passed": passed, "created_by": cb,
					})
				}
			}
		}
		return nil
	})

	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"active_count":    len(activeAlarms),
		"equipment_total": len(equipment),
		"due_or_expired":  dueOrExpired,
		"drills_count":    len(drills),
		"active_alarms":   activeAlarms,
		"alarms":          alarms,
		"equipment":       equipment,
		"drills":          drills,
	})
}

func (h *handler) triggerFireAlarm(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role == "Patient" || id.Role == "Family" {
		platform.WriteError(w, http.StatusForbidden, "staff only")
		return
	}
	var in struct {
		ZoneName      string `json:"zone_name"`
		FloorLabel    string `json:"floor_label"`
		Severity      string `json:"severity"`
		TriggerSource string `json:"trigger_source"`
		Description   string `json:"description"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.ZoneName) == "" {
		platform.WriteError(w, http.StatusBadRequest, "zone_name is required")
		return
	}
	if in.FloorLabel == "" {
		in.FloorLabel = "Ground Floor"
	}
	if in.Severity != "Drill" && in.Severity != "Warning" && in.Severity != "Emergency" {
		in.Severity = "Emergency"
	}
	if in.TriggerSource != "ManualSOS" && in.TriggerSource != "SmokePanel" && in.TriggerSource != "HeatDetector" && in.TriggerSource != "MockDrill" {
		in.TriggerSource = "ManualSOS"
	}
	code := fmt.Sprintf("CR-%d", time.Now().Unix()%100000)
	var aid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO fire_alarms (tenant_id, alarm_code, zone_name, floor_label, severity, trigger_source, description, status, triggered_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, 'Active', $8)
			RETURNING id
		`, id.TenantID, code, strings.TrimSpace(in.ZoneName), strings.TrimSpace(in.FloorLabel), in.Severity, in.TriggerSource, strings.TrimSpace(in.Description), id.Username).Scan(&aid); err != nil {
			return err
		}
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO hospital_notices (tenant_id, title, body, audience, priority, published_by)
			VALUES ($1::uuid, $2, $3, 'AllStaff', 'Critical', $4)
		`, id.TenantID,
			fmt.Sprintf("CODE RED FIRE ALARM (%s) — %s", in.Severity, in.ZoneName),
			fmt.Sprintf("Zone: %s (%s). Source: %s. %s", in.ZoneName, in.FloorLabel, in.TriggerSource, in.Description),
			id.Username)
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "trigger fire alarm", err)
		return
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"fire_alarm","severity":"%s","zone":"%s"}`, in.Severity, in.ZoneName))
	}
	h.logAudit(r, "FIRE_ALARM_TRIGGERED", "fire_alarms", code, fmt.Sprintf("%s @ %s (%s)", in.Severity, in.ZoneName, in.FloorLabel))
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": aid, "alarm_code": code, "status": "Active", "severity": in.Severity})
}

func (h *handler) updateFireAlarm(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !canManageFireSafety(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "not authorized to acknowledge or clear fire alarm")
		return
	}
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid alarm id")
		return
	}
	var in struct {
		Status string `json:"status"` // Acknowledged | Cleared
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.Status != "Acknowledged" && in.Status != "Cleared" {
		platform.WriteError(w, http.StatusBadRequest, "status must be Acknowledged or Cleared")
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if in.Status == "Acknowledged" {
			_, err := tx.Exec(r.Context(), `UPDATE fire_alarms SET status='Acknowledged', acknowledged_by=$3, acknowledged_at=NOW() WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, aid, id.Username)
			return err
		}
		_, err := tx.Exec(r.Context(), `UPDATE fire_alarms SET status='Cleared', cleared_by=$3, cleared_at=NOW() WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, aid, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update fire alarm", err)
		return
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"fire_alarm_updated","status":"%s"}`, in.Status))
	}
	h.logAudit(r, "FIRE_ALARM_"+strings.ToUpper(in.Status), "fire_alarms", fmt.Sprint(aid), in.Status)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": aid, "status": in.Status})
}

func (h *handler) createFireEquipment(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !canManageFireSafety(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "not authorized to add fire safety equipment")
		return
	}
	var in struct {
		AssetTag      string `json:"asset_tag"`
		EquipmentType string `json:"equipment_type"`
		FloorZone     string `json:"floor_zone"`
		LastInspected string `json:"last_inspected"`
		NextDueDate   string `json:"next_due_date"`
		Status        string `json:"status"`
		Notes         string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.AssetTag) == "" || strings.TrimSpace(in.FloorZone) == "" {
		platform.WriteError(w, http.StatusBadRequest, "asset_tag and floor_zone are required")
		return
	}
	if in.EquipmentType == "" {
		in.EquipmentType = "Extinguisher-ABC"
	}
	if in.Status != "OK" && in.Status != "DueSoon" && in.Status != "Expired" && in.Status != "NeedsRefill" {
		in.Status = "OK"
	}
	var lastD, nextD any
	if strings.TrimSpace(in.LastInspected) != "" {
		lastD = strings.TrimSpace(in.LastInspected)
	}
	if strings.TrimSpace(in.NextDueDate) != "" {
		nextD = strings.TrimSpace(in.NextDueDate)
	}
	var eid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO fire_equipment (tenant_id, asset_tag, equipment_type, floor_zone, last_inspected, next_due_date, status, notes, updated_by)
			VALUES ($1::uuid, $2, $3, $4, $5::date, $6::date, $7, $8, $9)
			RETURNING id
		`, id.TenantID, strings.TrimSpace(in.AssetTag), in.EquipmentType, strings.TrimSpace(in.FloorZone), lastD, nextD, in.Status, strings.TrimSpace(in.Notes), id.Username).Scan(&eid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create fire equipment", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": eid, "asset_tag": in.AssetTag})
}

func (h *handler) updateFireEquipment(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !canManageFireSafety(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "not authorized")
		return
	}
	eid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid equipment id")
		return
	}
	var in struct {
		Status        string `json:"status"`
		LastInspected string `json:"last_inspected"`
		NextDueDate   string `json:"next_due_date"`
		Notes         string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.Status != "OK" && in.Status != "DueSoon" && in.Status != "Expired" && in.Status != "NeedsRefill" {
		in.Status = "OK"
	}
	var lastD, nextD any
	if strings.TrimSpace(in.LastInspected) != "" {
		lastD = strings.TrimSpace(in.LastInspected)
	}
	if strings.TrimSpace(in.NextDueDate) != "" {
		nextD = strings.TrimSpace(in.NextDueDate)
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE fire_equipment
			SET status=$3,
			    last_inspected=COALESCE($4::date, last_inspected),
			    next_due_date=COALESCE($5::date, next_due_date),
			    notes=COALESCE(NULLIF($6,''), notes),
			    updated_by=$7, updated_at=NOW()
			WHERE tenant_id=$1::uuid AND id=$2
		`, id.TenantID, eid, in.Status, lastD, nextD, strings.TrimSpace(in.Notes), id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update fire equipment", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": eid, "updated": true})
}

func (h *handler) deleteFireEquipment(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !canManageFireSafety(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "not authorized")
		return
	}
	eid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid equipment id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM fire_equipment WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, eid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (h *handler) createFireDrill(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !canManageFireSafety(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "not authorized")
		return
	}
	var in struct {
		DrillDate          string `json:"drill_date"`
		ZoneName           string `json:"zone_name"`
		ParticipantsCount  int    `json:"participants_count"`
		EvacuationSeconds  int    `json:"evacuation_seconds"`
		Coordinator        string `json:"coordinator"`
		Observations       string `json:"observations"`
		Passed             bool   `json:"passed"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.ZoneName) == "" {
		platform.WriteError(w, http.StatusBadRequest, "zone_name is required")
		return
	}
	var dDate any
	if strings.TrimSpace(in.DrillDate) != "" {
		dDate = strings.TrimSpace(in.DrillDate)
	}
	var did int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO fire_drills (tenant_id, drill_date, zone_name, participants_count, evacuation_seconds, coordinator, observations, passed, created_by)
			VALUES ($1::uuid, COALESCE($2::date, CURRENT_DATE), $3, $4, $5, $6, $7, $8, $9)
			RETURNING id
		`, id.TenantID, dDate, strings.TrimSpace(in.ZoneName), in.ParticipantsCount, in.EvacuationSeconds, strings.TrimSpace(in.Coordinator), strings.TrimSpace(in.Observations), in.Passed, id.Username).Scan(&did)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create fire drill", err)
		return
	}
	h.logAudit(r, "FIRE_DRILL_LOGGED", "fire_drills", fmt.Sprint(did), in.ZoneName)
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": did})
}

func (h *handler) getOnboardingGuide(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var tenantName, tenantSlug, tenantType, licenseType string
	_ = h.Pool.QueryRow(r.Context(), `
		SELECT t.name, t.slug, COALESCE(t.tenant_type,'hospital'), COALESCE(s.license_type,'Subscription')
		FROM tenants t LEFT JOIN saas_subscriptions s ON s.tenant_id = t.id
		WHERE t.id = $1::uuid
	`, id.TenantID).Scan(&tenantName, &tenantSlug, &tenantType, &licenseType)

	var settingsCnt, brandingCnt, userCnt, bedCnt, patientCnt, batchCnt, rxOrderCnt, specCnt, fireEqCnt, fireDrillCnt, provCnt int64
	overrides := map[string]bool{}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM tenant_settings WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&settingsCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM hospital_branding WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&brandingCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM user_accounts WHERE tenant_id=$1::uuid AND active=TRUE`, id.TenantID).Scan(&userCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM beds WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&bedCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM patients WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&patientCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM pharmacy_batches WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&batchCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM pharmacy_orders WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&rxOrderCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM tenant_specialties WHERE tenant_id=$1::uuid AND enabled=TRUE`, id.TenantID).Scan(&specCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fire_equipment WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&fireEqCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM fire_drills WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&fireDrillCnt)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM provider_settings WHERE tenant_id=$1::uuid AND enabled=TRUE`, id.TenantID).Scan(&provCnt)
		if rows, err := tx.Query(r.Context(), `SELECT step_key, completed FROM onboarding_step_overrides WHERE tenant_id=$1::uuid`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var k string
				var done bool
				if rows.Scan(&k, &done) == nil {
					overrides[k] = done
				}
			}
		}
		return nil
	})

	type stepDef struct {
		Key   string
		Title string
		Desc  string
		Route string
		CTA   string
		Auto  bool
	}
	var defs []stepDef
	if tenantType == "pharmacy_partner" {
		defs = []stepDef{
			{"store_settings", "Add Drug License (20B/21B) & GSTIN", "Configure Form 20B/21B, GST %, near-expiry alerts, and thermal receipt size.", "settings", "Open Store Settings", settingsCnt > 0},
			{"plan_license", "Review Licensing Model", "Confirm whether this store is on SaaS, One-Time + AMC, or Monthly Lease/Rent.", "plans", "View Plans & License", true},
			{"staff_users", "Invite Store Staff & Roles", "Create Pharmacist / Cashier / Store Manager logins with scoped access.", "users", "Manage Roles", userCnt >= 2},
			{"medicine_stock", "Upload Opening Medicine Stock", "Add initial batches with expiry dates, MRP, and FIFO reorder levels.", "pharmacy/stock", "Open Medicine Stock", batchCnt > 0},
			{"first_rx_order", "Create First Prescription Order", "Test fast POS billing, Rx upload, and GST invoice printing.", "pharmacy/orders", "Open Orders & Rx", rxOrderCnt > 0},
			{"fire_safety", "Register Fire Extinguishers & Alarm Test", "Log ABC extinguisher expiry and verify Code Red emergency contact flow.", "fire_safety", "Open Fire Safety", fireEqCnt > 0},
			{"integrations", "Configure WhatsApp / AI / Razorpay", "Enable refill alerts or custom payment keys in Integrations.", "integrations", "Open Integrations", provCnt > 0},
		}
	} else {
		defs = []stepDef{
			{"hospital_settings", "Configure Hospital Settings", "Set invoice & OPD token prefixes, GST %, payroll mode, and print size.", "settings", "Open Hospital Settings", settingsCnt > 0},
			{"branding", "Upload Logo & Letterhead", "Brand prescriptions, lab reports, discharge summaries, and GST bills.", "branding", "Open Branding", brandingCnt > 0},
			{"plan_license", "Confirm License & Billing Model", "Review SaaS Subscription, One-Time + AMC, or Lease/Rent agreement terms.", "plans", "View Plans & License", true},
			{"staff_users", "Add Doctors, Nurses & Staff Roles", "Onboard department heads and sub-roles across OPD, OT, Lab, Pharmacy & Canteen.", "users", "Manage Roles", userCnt >= 2},
			{"wards_beds", "Verify Wards & Bed Map", "Set up floor/ward categories, ICU beds, and room tariff rates.", "ipd", "Open Wards & Beds", bedCnt > 0},
			{"specialty_packs", "Enable Clinical Specialty Packs", "Activate included specialties or request additional packs from SuperAdmin.", "specialties", "Open Specialty Packs", specCnt > 0},
			{"first_patient", "Run First OPD / Patient Walkthrough", "Register a sample patient, generate a token, and preview billing flow.", "opd", "Open Front Desk", patientCnt > 0},
			{"fire_safety", "Register Fire Equipment & Run Mock Drill", "Complete NABH fire extinguisher checks, alarm panel, and evacuation drill log.", "fire_safety", "Open Fire Safety", fireEqCnt > 0 && fireDrillCnt > 0},
			{"integrations", "Configure AI Voice Notes, WhatsApp & ABDM", "Connect Gemini/OpenAI, WhatsApp Business API, and ABDM HIP credentials.", "integrations", "Open Integrations", provCnt > 0},
		}
	}

	steps := make([]map[string]any, 0, len(defs))
	completed := 0
	for _, d := range defs {
		manual, hasOverride := overrides[d.Key]
		done := d.Auto
		source := "auto"
		if hasOverride {
			done = manual
			source = "manual"
		}
		if done {
			completed++
		}
		steps = append(steps, map[string]any{
			"key": d.Key, "title": d.Title, "description": d.Desc,
			"route": d.Route, "cta": d.CTA, "completed": done,
			"auto_detected": d.Auto, "source": source,
		})
	}
	pct := 0
	if len(steps) > 0 {
		pct = (completed * 100) / len(steps)
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"tenant_name":     tenantName,
		"tenant_slug":     tenantSlug,
		"tenant_type":     tenantType,
		"license_type":    licenseType,
		"completed_count": completed,
		"total_count":     len(steps),
		"percent":         pct,
		"steps":           steps,
	})
}

func canManageOnboarding(role string) bool {
	switch role {
	case "SuperAdmin", "HospitalAdmin", "MedicalSuperintendent", "Pharmacist", "StoreManager", "LabTech", "HR":
		return true
	}
	return false
}

func (h *handler) setOnboardingStep(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !canManageOnboarding(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "not authorized to update onboarding checklist")
		return
	}
	key := strings.TrimSpace(r.PathValue("step_key"))
	if key == "" {
		platform.WriteError(w, http.StatusBadRequest, "step_key required")
		return
	}
	var in struct {
		Completed bool `json:"completed"`
	}
	if !platform.DecodeJSON(w, r, 2<<10, &in) {
		return
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO onboarding_step_overrides (tenant_id, step_key, completed, completed_by, completed_at)
			VALUES ($1::uuid, $2, $3, $4, NOW())
			ON CONFLICT (tenant_id, step_key) DO UPDATE SET completed=EXCLUDED.completed, completed_by=EXCLUDED.completed_by, completed_at=NOW()
		`, id.TenantID, key, in.Completed, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save onboarding step", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"step_key": key, "completed": in.Completed})
}
