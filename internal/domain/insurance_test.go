package domain

import (
	"testing"
)

func TestRoutingForCarrierID(t *testing.T) {
	tests := []struct {
		name          string
		carrierID     string
		wantRouting   RoutingRule
		wantAmbiguous bool
	}{
		// Known carriers from the Exult AMD master file — all accepted today.
		{"aetna", "car302190", RoutingAccepted, false},
		{"bcbs of texas", "car302193", RoutingAccepted, false},
		{"medicare", "car302146", RoutingAccepted, false},
		{"medicaid texas", "car302145", RoutingAccepted, false},
		{"humana", "car302137", RoutingAccepted, false},
		{"united healthcare", "car302179", RoutingAccepted, false},
		{"cigna", "car302200", RoutingAccepted, false},
		{"tricare for life", "car302174", RoutingAccepted, false},

		// Unknown carrier — defaults to RoutingAccepted (permissive fallback).
		{"unknown carrier defaults to accepted", "car99999", RoutingAccepted, false},
		{"empty carrier defaults to accepted", "", RoutingAccepted, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routing, ambiguous := RoutingForCarrierID(tt.carrierID)
			if routing != tt.wantRouting {
				t.Errorf("RoutingForCarrierID(%q) routing = %q, want %q", tt.carrierID, routing, tt.wantRouting)
			}
			if ambiguous != tt.wantAmbiguous {
				t.Errorf("RoutingForCarrierID(%q) ambiguous = %v, want %v", tt.carrierID, ambiguous, tt.wantAmbiguous)
			}
		})
	}
}

func TestLookupInsurance_AcceptedExultCarriers(t *testing.T) {
	office := &OfficeConfig{ID: "mckinney", DisplayName: "McKinney"}
	tests := []struct {
		input  string
		wantID string
	}{
		{"Aetna", "car302190"},
		{"BCBS of Texas", "car302193"},
		{"Medicare", "car302146"},
		{"Medicaid Texas", "car302145"},
		{"Humana", "car302137"},
		{"United Healthcare", "car302179"},
		{"Cigna", "car302200"},
		{"Tricare for Life", "car302174"},
		{"UHC", "car302179"},                // alias
		{"BCBS", "car302193"},               // alias
		{"Blue Cross", "car302193"},         // alias
		{"Texas Medicaid", "car302145"},     // alias variant
		{"Molina", "car302149"},             // canonical
		{"Molina Texas", "car302149"},       // alias
		{"WellCare", "car302187"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			entry, found := LookupInsuranceForCoverageAtOffice(tt.input, InsuranceModeMedical, office)
			if !found {
				t.Fatalf("LookupInsuranceForCoverageAtOffice(%q) found = false, want true", tt.input)
			}
			if entry.CarrierID != tt.wantID {
				t.Fatalf("LookupInsuranceForCoverageAtOffice(%q) carrierID = %q, want %q", tt.input, entry.CarrierID, tt.wantID)
			}
			if entry.Routing != RoutingAccepted {
				t.Fatalf("LookupInsuranceForCoverageAtOffice(%q) routing = %q, want %q", tt.input, entry.Routing, RoutingAccepted)
			}
		})
	}
}

func TestLookupInsurance_UnknownCarrierReturnsNotFound(t *testing.T) {
	office := &OfficeConfig{ID: "mckinney", DisplayName: "McKinney"}
	_, found := LookupInsuranceForCoverageAtOffice("MadeUp Insurance Co", InsuranceModeMedical, office)
	if found {
		t.Fatalf("LookupInsuranceForCoverageAtOffice for unknown carrier returned found=true; expected false so the caller can branch on a partial response")
	}
}

func TestRoutingForDemographicInsurance_NameAndCarrierLookups(t *testing.T) {
	office := &OfficeConfig{ID: "mckinney", DisplayName: "McKinney"}

	tests := []struct {
		name        string
		carrierID   string
		carrierName string
		wantRouting RoutingRule
	}{
		{"exact name match", "car302190", "Aetna", RoutingAccepted},
		{"carrier id fallback", "car302190", "", RoutingAccepted},
		{"unknown carrier defaults to accepted", "car99999", "", RoutingAccepted},
		{"alias name match", "car302179", "UHC", RoutingAccepted},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routing, ambiguous := RoutingForDemographicInsurance(tt.carrierID, tt.carrierName, office)
			if routing != tt.wantRouting {
				t.Fatalf("RoutingForDemographicInsurance(%q, %q) routing = %q, want %q", tt.carrierID, tt.carrierName, routing, tt.wantRouting)
			}
			if ambiguous {
				t.Fatalf("RoutingForDemographicInsurance(%q, %q) ambiguous = true, want false", tt.carrierID, tt.carrierName)
			}
		})
	}
}

func TestColumnsForRouting(t *testing.T) {
	office := DefaultOffice()

	tests := []struct {
		name    string
		rule    RoutingRule
		wantLen int
	}{
		{"not accepted returns nil", RoutingNotAccepted, 0},
		{"accepted returns all McKinney columns", RoutingAccepted, 7},
		{"optical only returns empty (no optical column)", RoutingOpticalOnly, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols := office.ColumnsForRouting(tt.rule)
			if tt.wantLen == 0 && tt.rule == RoutingNotAccepted {
				if cols != nil {
					t.Errorf("ColumnsForRouting(%q) = %v, want nil", tt.rule, cols)
				}
				return
			}
			if len(cols) != tt.wantLen {
				t.Errorf("ColumnsForRouting(%q) len = %d, want %d", tt.rule, len(cols), tt.wantLen)
			}
		})
	}
}

func TestProvidersForRouting(t *testing.T) {
	office := DefaultOffice()

	tests := []struct {
		name     string
		rule     RoutingRule
		wantLen  int
		wantNone bool
	}{
		{"not accepted returns nil", RoutingNotAccepted, 0, true},
		{"accepted returns all McKinney providers", RoutingAccepted, 7, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names := office.ProvidersForRouting(tt.rule)
			if tt.wantNone {
				if names != nil {
					t.Errorf("ProvidersForRouting(%q) = %v, want nil", tt.rule, names)
				}
				return
			}
			if len(names) != tt.wantLen {
				t.Fatalf("ProvidersForRouting(%q) len = %d, want %d", tt.rule, len(names), tt.wantLen)
			}
		})
	}
}

func TestParseRoutingRule(t *testing.T) {
	tests := []struct {
		input string
		want  RoutingRule
	}{
		{"not_accepted", RoutingNotAccepted},
		{"accepted", RoutingAccepted},
		{"optical_only", RoutingOpticalOnly},
		{"", RoutingAccepted},        // default
		{"invalid", RoutingAccepted}, // default
		{"ACCEPTED", RoutingAccepted}, // case sensitive, doesn't match → default
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ParseRoutingRule(tt.input)
			if got != tt.want {
				t.Errorf("ParseRoutingRule(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
