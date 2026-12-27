package operations

import "math"

// PayrollSettings holds tenant-level global statutory formula settings & unit separation flags.
type PayrollSettings struct {
	CanteenMode           string  `json:"canteen_mode"`
	PathologyMode         string  `json:"pathology_mode"`
	PharmacyMode          string  `json:"pharmacy_mode"`
	PFRatePct             float64 `json:"pf_rate_pct"`
	ESICRatePct           float64 `json:"esic_rate_pct"`
	ESICGrossCeilingPaise int64   `json:"esic_gross_ceiling_paise"`
	PTAmountPaise         int64   `json:"pt_amount_paise"`
	PTMinGrossPaise       int64   `json:"pt_min_gross_paise"`
	OTMultiplier          float64 `json:"ot_multiplier"`
	StandardWorkHours     float64 `json:"standard_work_hours"`
	GraceMinutes          int     `json:"grace_minutes"`
	LateMarksPerHalfDay   int     `json:"late_marks_per_half_day"`
	NightAllowancePaise   int64   `json:"night_allowance_paise"`
	TDSDoctorPct          float64 `json:"tds_doctor_pct"`
}

// DefaultPayrollSettings returns standard Maharashtra hospital defaults.
func DefaultPayrollSettings() PayrollSettings {
	return PayrollSettings{
		CanteenMode:           "separate",
		PathologyMode:         "separate",
		PharmacyMode:          "separate",
		PFRatePct:             12.0,
		ESICRatePct:           0.75,
		ESICGrossCeilingPaise: 2100000,
		PTAmountPaise:         20000,
		PTMinGrossPaise:       1000000,
		OTMultiplier:          1.5,
		StandardWorkHours:     8.0,
		GraceMinutes:          15,
		LateMarksPerHalfDay:   3,
		NightAllowancePaise:   20000,
		TDSDoctorPct:          10.0,
	}
}

// EmployeeFormulaInput holds per-employee salary structure & statutory overrides.
type EmployeeFormulaInput struct {
	BaseSalaryPaise       int64
	HRAPaise              int64
	AllowancePaise        int64
	PFApplicable          bool
	ESICApplicable        bool
	PTApplicable          bool
	TDSApplicable         bool
	PFRateOverride        *float64
	ESICRateOverride      *float64
	PTAmountOverridePaise *int64
	OTMultiplierOverride  *float64
}

// AttendanceSummary holds aggregated monthly attendance metrics.
type AttendanceSummary struct {
	TotalDays     float64
	PaidDays      float64
	AbsentDays    float64
	LateCount     int
	NightShifts   int
	OvertimeHours float64
}

// PayrollSlipResult stores the exact formula-computed earnings & deductions (in paise).
type PayrollSlipResult struct {
	LateDeductDays      float64
	EffectivePaidDays   float64
	EarnedGrossPaise    int64
	NightAllowancePaise int64
	OvertimePaise       int64
	DoctorSharePaise    int64
	BonusPaise          int64
	TotalGrossPaise     int64
	PFPaise             int64
	PFAppliedPct        float64
	ESICPaise           int64
	ESICAppliedPct      float64
	PTPaise             int64
	TDSPaise            int64
	CanteenDeductPaise  int64
	AdvanceDeductPaise  int64
	NetPaise            int64
}

// ComputePayrollSlip calculates a deterministic, fully formula-driven monthly salary slip.
func ComputePayrollSlip(cfg PayrollSettings, emp EmployeeFormulaInput, att AttendanceSummary, doctorSharePaise, canteenDeductPaise, advanceDeductPaise, bonusPaise int64) PayrollSlipResult {
	totalDays := att.TotalDays
	if totalDays <= 0 {
		totalDays = 30
	}
	lateDeduct := 0.0
	if cfg.LateMarksPerHalfDay > 0 && att.LateCount >= cfg.LateMarksPerHalfDay {
		lateDeduct = float64(att.LateCount/cfg.LateMarksPerHalfDay) * 0.5
	}
	effectivePaid := att.PaidDays - lateDeduct
	if effectivePaid < 0 {
		effectivePaid = 0
	}
	ratio := effectivePaid / totalDays

	fixedGross := emp.BaseSalaryPaise + emp.HRAPaise + emp.AllowancePaise
	earnedBase := int64(math.Round(float64(emp.BaseSalaryPaise) * ratio))
	earnedGross := int64(math.Round(float64(fixedGross) * ratio))

	stdHrs := cfg.StandardWorkHours
	if stdHrs <= 0 {
		stdHrs = 8.0
	}
	otMult := cfg.OTMultiplier
	if emp.OTMultiplierOverride != nil && *emp.OTMultiplierOverride > 0 {
		otMult = *emp.OTMultiplierOverride
	}
	hourlyRate := float64(emp.BaseSalaryPaise) / (totalDays * stdHrs)
	otPaise := int64(math.Round(att.OvertimeHours * hourlyRate * otMult))
	nightPaise := int64(att.NightShifts) * cfg.NightAllowancePaise

	totalGross := earnedGross + otPaise + nightPaise + doctorSharePaise + bonusPaise

	var pfPaise int64
	var pfPct float64
	if emp.PFApplicable {
		pfPct = cfg.PFRatePct
		if emp.PFRateOverride != nil && *emp.PFRateOverride >= 0 {
			pfPct = *emp.PFRateOverride
		}
		pfPaise = int64(math.Round(float64(earnedBase) * pfPct / 100.0))
	}

	var esicPaise int64
	var esicPct float64
	if emp.ESICApplicable && fixedGross <= cfg.ESICGrossCeilingPaise {
		esicPct = cfg.ESICRatePct
		if emp.ESICRateOverride != nil && *emp.ESICRateOverride >= 0 {
			esicPct = *emp.ESICRateOverride
		}
		esicPaise = int64(math.Round(float64(totalGross) * esicPct / 100.0))
	}

	var ptPaise int64
	if emp.PTApplicable {
		if emp.PTAmountOverridePaise != nil {
			ptPaise = *emp.PTAmountOverridePaise
		} else if totalGross >= cfg.PTMinGrossPaise {
			ptPaise = cfg.PTAmountPaise
		}
	}

	var tdsPaise int64
	if emp.TDSApplicable && cfg.TDSDoctorPct > 0 {
		taxable := earnedGross + doctorSharePaise
		tdsPaise = int64(math.Round(float64(taxable) * cfg.TDSDoctorPct / 100.0))
	}

	net := totalGross - pfPaise - esicPaise - ptPaise - tdsPaise - canteenDeductPaise - advanceDeductPaise
	if net < 0 {
		net = 0
	}

	return PayrollSlipResult{
		LateDeductDays:      lateDeduct,
		EffectivePaidDays:   effectivePaid,
		EarnedGrossPaise:    earnedGross,
		NightAllowancePaise: nightPaise,
		OvertimePaise:       otPaise,
		DoctorSharePaise:    doctorSharePaise,
		BonusPaise:          bonusPaise,
		TotalGrossPaise:     totalGross,
		PFPaise:             pfPaise,
		PFAppliedPct:        pfPct,
		ESICPaise:           esicPaise,
		ESICAppliedPct:      esicPct,
		PTPaise:             ptPaise,
		TDSPaise:            tdsPaise,
		CanteenDeductPaise:  canteenDeductPaise,
		AdvanceDeductPaise:  advanceDeductPaise,
		NetPaise:            net,
	}
}
