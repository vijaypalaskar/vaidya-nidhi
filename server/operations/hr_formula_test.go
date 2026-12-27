package operations

import "testing"

func TestComputePayrollSlipFullAndExempt(t *testing.T) {
	cfg := DefaultPayrollSettings()

	// 1. Regular nurse with PF + ESIC (under ₹21,000) + 3 late marks (0.5d deduct) + 2 night shifts
	nurse := EmployeeFormulaInput{
		BaseSalaryPaise: 1200000, // ₹12,000
		HRAPaise:        500000,  // ₹5,000
		AllowancePaise:  200000,  // ₹2,000 (fixed gross ₹19,000 <= ₹21,000)
		PFApplicable:    true,
		ESICApplicable:  true,
		PTApplicable:    true,
	}
	slip := ComputePayrollSlip(cfg, nurse, AttendanceSummary{TotalDays: 30, PaidDays: 30, LateCount: 3, NightShifts: 2, OvertimeHours: 4}, 0, 50000, 100000, 0)
	if slip.LateDeductDays != 0.5 || slip.EffectivePaidDays != 29.5 {
		t.Fatalf("expected 0.5 late deduct, got %+v", slip)
	}
	if slip.PFPaise <= 0 || slip.ESICPaise <= 0 || slip.PTPaise != 20000 || slip.NightAllowancePaise != 40000 || slip.OvertimePaise <= 0 {
		t.Fatalf("unexpected statutory deductions/earnings: %+v", slip)
	}

	// 2. PF-exempt visiting Doctor with Procedure Share + 10% TDS (194J)
	doc := EmployeeFormulaInput{
		BaseSalaryPaise: 8000000, // ₹80,000 retainer
		PFApplicable:    false,
		ESICApplicable:  false,
		PTApplicable:    false,
		TDSApplicable:   true,
	}
	docSlip := ComputePayrollSlip(cfg, doc, AttendanceSummary{TotalDays: 30, PaidDays: 30}, 2000000, 0, 0, 0) // +₹20,000 share
	if docSlip.PFPaise != 0 || docSlip.ESICPaise != 0 || docSlip.PTPaise != 0 {
		t.Fatalf("PF-exempt doctor must get zero PF/ESIC/PT: %+v", docSlip)
	}
	if docSlip.TDSPaise != 1000000 || docSlip.NetPaise != 9000000 { // 10% of ₹1,00,000 = ₹10,000; net ₹90,000
		t.Fatalf("expected TDS ₹10,000 and Net ₹90,000, got %+v", docSlip)
	}

	// 3. Per-employee PF override (10%) & custom PT (₹0)
	pfOv := 10.0
	ptOv := int64(0)
	custom := EmployeeFormulaInput{
		BaseSalaryPaise:       2000000, // ₹20,000
		HRAPaise:              500000,
		PFApplicable:          true,
		ESICApplicable:        true, // above ₹21,000 ceiling -> must be 0
		PTApplicable:          true,
		PFRateOverride:        &pfOv,
		PTAmountOverridePaise: &ptOv,
	}
	cSlip := ComputePayrollSlip(cfg, custom, AttendanceSummary{TotalDays: 30, PaidDays: 30}, 0, 0, 0, 0)
	if cSlip.PFPaise != 200000 || cSlip.ESICPaise != 0 || cSlip.PTPaise != 0 {
		t.Fatalf("expected custom PF 10%%=₹2,000, ESIC=0 (above ceiling), PT=0: %+v", cSlip)
	}
}
