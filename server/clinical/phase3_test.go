package clinical

import "testing"

func TestParseHL7AnalyzerPayload(t *testing.T) {
	hl7 := "MSH|^~\\&|ANALYZER|LAB|VN|EWH|20261228||ORU^R01|1|P|2.5\rOBR|1|ORD1|SMP-26001|CBC\rOBX|1|NM|WBC^White Blood Cell||7.4|10^3/uL|4.0-11.0|N\rOBX|2|NM|HGB^Hemoglobin||13.2|g/dL|12.0-16.0|N"
	barcode, obs := ParseAnalyzerPayload("HL7", hl7)
	if barcode != "SMP-26001" {
		t.Fatalf("expected SMP-26001, got %q", barcode)
	}
	if len(obs) != 2 || obs[0].Code != "WBC" || obs[1].Value != "13.2" {
		t.Fatalf("unexpected HL7 observations: %+v", obs)
	}
}

func TestParseASTMAnalyzerPayload(t *testing.T) {
	astm := "H|\\^&|||ROCHE\nO|1|SMP-9988||^^^TROP\nR|1|^^^TROP|0.08|ng/mL|0.00-0.04|H\nL|1|N"
	barcode, obs := ParseAnalyzerPayload("ASTM", astm)
	if barcode != "SMP-9988" {
		t.Fatalf("expected SMP-9988, got %q", barcode)
	}
	if len(obs) != 1 || obs[0].Code != "TROP" || obs[0].Flag != "H" {
		t.Fatalf("unexpected ASTM observations: %+v", obs)
	}
}
