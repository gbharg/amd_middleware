package domain

import (
	"testing"
	"time"
)

func TestLookupOffice(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantID string
		wantOK bool
	}{
		{"mckinney by phone", "+19723694220", "mckinney", true},
		{"sherman by phone", "+19723694221", "sherman", true},
		{"mckinney by id", "mckinney", "mckinney", true},
		{"sherman by id", "sherman", "sherman", true},
		{"mckinney by display name", "McKinney", "mckinney", true},
		{"sherman by display name", "Sherman", "sherman", true},
		{"mckinney by facility id", "3197", "mckinney", true},
		{"sherman by facility id", "3198", "sherman", true},
		{"unknown phone", "+15551234567", "", false},
		{"empty string", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			office, ok := LookupOffice(tt.input)
			if ok != tt.wantOK {
				t.Errorf("LookupOffice(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
				return
			}
			if ok && office.ID != tt.wantID {
				t.Errorf("LookupOffice(%q).ID = %q, want %q", tt.input, office.ID, tt.wantID)
			}
		})
	}
}

func TestDefaultOffice(t *testing.T) {
	office := DefaultOffice()
	if office == nil {
		t.Fatal("DefaultOffice() returned nil")
	}
	if office.ID != "mckinney" {
		t.Errorf("DefaultOffice().ID = %q, want %q", office.ID, "mckinney")
	}
	if office.FacilityID != "3197" {
		t.Errorf("DefaultOffice().FacilityID = %q, want %q", office.FacilityID, "3197")
	}
	if office.DefaultProfileID != "4579" {
		t.Errorf("DefaultOffice().DefaultProfileID = %q, want %q", office.DefaultProfileID, "4579")
	}
}

func TestOfficeConfig_IsAllowedColumn(t *testing.T) {
	office := DefaultOffice() // McKinney

	tests := []struct {
		columnID string
		want     bool
	}{
		{"3325", true}, // Dr. Bhargava (M)
		{"3351", true}, // Skye Toles
		{"3352", true}, // Jerritt Todd
		{"3366", true}, // Ngomeni Mbilikira (M)
		{"3396", true}, // Bria Hawkins
		{"3694", true}, // Vanajakshi Dattatreya
		{"8059", true}, // Serah Mayodi (M)
		{"3345", false}, // Sherman column
		{"9999", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.columnID, func(t *testing.T) {
			got := office.IsAllowedColumn(tt.columnID)
			if got != tt.want {
				t.Errorf("IsAllowedColumn(%q) = %v, want %v", tt.columnID, got, tt.want)
			}
		})
	}
}

func TestOfficeConfig_AllowedColumnIDs(t *testing.T) {
	office := DefaultOffice()
	ids := office.AllowedColumnIDs()

	want := []string{"3325", "3351", "3352", "3366", "3396", "3694", "8059"}
	if len(ids) != len(want) {
		t.Fatalf("AllowedColumnIDs() len = %d, want %d", len(ids), len(want))
	}

	idSet := make(map[string]bool)
	for _, id := range ids {
		idSet[id] = true
	}
	for _, w := range want {
		if !idSet[w] {
			t.Errorf("AllowedColumnIDs() missing %q", w)
		}
	}
}

func TestOfficeConfig_ProviderDisplayName(t *testing.T) {
	office := DefaultOffice()

	tests := []struct {
		profileID string
		want      string
	}{
		{"4579", "Dr. Deepika Bhargava"},
		{"4572", "Skye Toles"},
		{"4573", "Jerritt Todd"},
		{"4581", "Ngomeni Mbilikira"},
		{"4635", "Bria Hawkins"},
		{"4915", "Vanajakshi Dattatreya"},
		{"30752", "Serah Mayodi"},
		{"9999", ""},
	}

	for _, tt := range tests {
		t.Run(tt.profileID, func(t *testing.T) {
			got := office.ProviderDisplayName(tt.profileID)
			if got != tt.want {
				t.Errorf("ProviderDisplayName(%q) = %q, want %q", tt.profileID, got, tt.want)
			}
		})
	}
}

func TestOfficeConfig_FriendlyProviderName(t *testing.T) {
	office := DefaultOffice()

	tests := []struct {
		input string
		want  string
	}{
		{"BHARGAVA, DEEPIKA", "Dr. Deepika Bhargava"},
		{"TOLES, SKYE", "Skye Toles"},
		{"TODD, JERRITT", "Jerritt Todd"},
		{"MBILIKIRA, NGOMENI", "Ngomeni Mbilikira"},
		{"HAWKINS, BRIA", "Bria Hawkins"},
		{"DATTATREYA, VANAJAKSHI", "Vanajakshi Dattatreya"},
		{"MAYODI, SERAH", "Serah Mayodi"},
		{"UNKNOWN", "UNKNOWN"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := office.FriendlyProviderName(tt.input)
			if got != tt.want {
				t.Errorf("FriendlyProviderName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestOfficeConfig_AppointmentColor(t *testing.T) {
	office := DefaultOffice()

	color, ok := office.AppointmentColor(1006)
	if !ok || color != "RED" {
		t.Errorf("AppointmentColor(1006) = (%q, %v), want (RED, true)", color, ok)
	}

	_, ok = office.AppointmentColor(9999)
	if ok {
		t.Error("AppointmentColor(9999) should return false")
	}
}

func TestOfficeConfig_AllowsAppointmentType(t *testing.T) {
	mckinney := prodOffices[mckinneyPhoneKey]
	sherman := prodOffices[shermanPhoneKey]

	tests := []struct {
		name    string
		office  *OfficeConfig
		typeID  int
		routing RoutingRule
		want    bool
	}{
		{"mckinney accepts medical type under accepted lane", mckinney, 1006, RoutingAccepted, true},
		{"mckinney rejects vision type under accepted lane", mckinney, 1010, RoutingAccepted, false},
		{"mckinney rejects vision type under optical lane (no optical column)", mckinney, 1010, RoutingOpticalOnly, false},
		{"mckinney rejects medical type under optical lane", mckinney, 1006, RoutingOpticalOnly, false},
		{"sherman accepts medical type under accepted lane", sherman, 1006, RoutingAccepted, true},
		{"sherman rejects vision type under accepted lane", sherman, 1010, RoutingAccepted, false},
		{"unknown type rejected", mckinney, 9999, RoutingAccepted, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.office.AllowsAppointmentType(tt.typeID, tt.routing)
			if got != tt.want {
				t.Errorf("AllowsAppointmentType(%d, %q) = %v, want %v", tt.typeID, tt.routing, got, tt.want)
			}
		})
	}
}

func TestInitRegistry(t *testing.T) {
	// Ensure we restore prod after this test
	defer InitRegistry("prod")

	// Dev environment
	InitRegistry("dev")
	office, ok := LookupOffice(mckinneyPhoneKey)
	if !ok {
		t.Fatal("dev registry should have mckinney phone key")
	}
	if office.FacilityID != "3197" {
		t.Errorf("dev FacilityID = %q, want %q", office.FacilityID, "3197")
	}
	if !office.IsAllowedColumn("3325") {
		t.Error("dev registry should have column 3325 (Dr. Bhargava)")
	}

	// Prod environment
	InitRegistry("prod")
	office = DefaultOffice()
	if office.FacilityID != "3197" {
		t.Errorf("prod FacilityID = %q, want %q", office.FacilityID, "3197")
	}
	if !office.IsAllowedColumn("3325") {
		t.Error("prod registry should have McKinney column 3325 (Dr. Bhargava)")
	}
	if office.IsAllowedColumn("3345") {
		t.Error("prod McKinney registry should NOT have Sherman column 3345")
	}

	// Sherman office accessible by ID
	sherman, ok := LookupOffice("sherman")
	if !ok {
		t.Fatal("prod registry should have sherman office")
	}
	if sherman.FacilityID != "3198" {
		t.Errorf("sherman FacilityID = %q, want %q", sherman.FacilityID, "3198")
	}
	if !sherman.IsAllowedColumn("3345") {
		t.Error("sherman office should have column 3345 (Mbilikira S)")
	}

	// Default (empty string) = prod
	InitRegistry("")
	office = DefaultOffice()
	if office.FacilityID != "3197" {
		t.Errorf("default FacilityID = %q, want %q", office.FacilityID, "3197")
	}
}

func TestOfficeColumn_WorksOnWeekday(t *testing.T) {
	// Workweek bitmap: char 0=Mon, 1=Tue, 2=Wed, 3=Thu, 4=Fri, 5=Sat, 6=Sun
	tests := []struct {
		name     string
		workweek string
		weekday  time.Weekday
		want     bool
	}{
		{"Mon-Fri: Monday", "1111100", time.Monday, true},
		{"Mon-Fri: Friday", "1111100", time.Friday, true},
		{"Mon-Fri: Saturday", "1111100", time.Saturday, false},
		{"Mon-Fri: Sunday", "1111100", time.Sunday, false},
		{"Wed-Thu: Wednesday", "0011000", time.Wednesday, true},
		{"Wed-Thu: Thursday", "0011000", time.Thursday, true},
		{"Wed-Thu: Monday", "0011000", time.Monday, false},
		{"Wed-Thu: Friday", "0011000", time.Friday, false},
		{"Fri only: Friday", "0000100", time.Friday, true},
		{"Fri only: Monday", "0000100", time.Monday, false},
		{"empty bitmap", "", time.Monday, false},
		{"malformed bitmap", "111", time.Monday, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := OfficeColumn{Workweek: tt.workweek}
			got := col.WorksOnWeekday(tt.weekday)
			if got != tt.want {
				t.Errorf("WorksOnWeekday(%v) on %q = %v, want %v", tt.weekday, tt.workweek, got, tt.want)
			}
		})
	}
}

func TestMcKinneyWorkweeks(t *testing.T) {
	office := DefaultOffice()
	tests := []struct {
		columnID string
		workweek string
	}{
		{"3325", "1011100"}, // Dr. Bhargava
		{"3351", "1111100"}, // Skye Toles
		{"3352", "1111110"}, // Jerritt Todd
		{"3366", "0011000"}, // Ngomeni Mbilikira (M)
		{"3396", "1101100"}, // Bria Hawkins
		{"3694", "0000100"}, // Vanajakshi Dattatreya
		{"8059", "1010000"}, // Serah Mayodi (M)
	}

	for _, tt := range tests {
		t.Run(tt.columnID, func(t *testing.T) {
			col, ok := office.Columns[tt.columnID]
			if !ok {
				t.Fatalf("column %s missing from McKinney config", tt.columnID)
			}
			if col.Workweek != tt.workweek {
				t.Errorf("column %s workweek = %q, want %q", tt.columnID, col.Workweek, tt.workweek)
			}
		})
	}
}
