package domain

import (
	"log"
	"strings"
	"time"
)

// OfficeConfig defines the configuration for a single office location.
//
// Exult Healthcare operates two physical offices (McKinney and Sherman) under
// a single AMD tenant (office key 161112). Each provider is represented in
// AMD as a "column" — a (provider, location, schedule) tuple. Multiple
// columns can share the same profile (provider) ID across offices.
type OfficeConfig struct {
	ID               string                  // "mckinney"
	DisplayName      string                  // "McKinney"
	FacilityID       string                  // "3197"
	DefaultProfileID string                  // "4579" — used when addpatient must pick a default provider
	Columns          map[string]OfficeColumn // column ID → config
	// Routing model: Exult uses binary accepted / not-accepted rules (no tiered
	// access). RoutingTiers maps a RoutingRule to the column IDs that satisfy
	// it; RoutingAccepted = all medical columns at the office.
	RoutingTiers map[RoutingRule][]string
}

// OfficeColumn defines a provider column within an office.
type OfficeColumn struct {
	ProfileID   string // "4579"
	DisplayName string // "Dr. Deepika Bhargava"
	ShortName   string // "Dr. Bhargava"
	MatchKey    string // "BHARGAVA" — uppercase fragment for matching AMD-supplied names
	// Workweek is the AMD bitmap with char 0=Mon, 1=Tue, …, 6=Sun ('1' = works).
	// Sourced live from getschedulersetup; stored here as the authoritative
	// source of truth for which weekdays this column is open.
	Workweek string
}

// WorksOnWeekday reports whether this column has a working day for the given
// weekday using the AMD workweek bitmap. Falls back to false if the bitmap is
// missing or malformed (callers should defer to the live scheduler-setup data
// in that case).
func (c OfficeColumn) WorksOnWeekday(wd time.Weekday) bool {
	if len(c.Workweek) != 7 {
		return false
	}
	// AMD: index 0=Mon, 1=Tue, …, 6=Sun. time.Weekday: Sun=0, Mon=1, …, Sat=6.
	weekdayToAMD := map[time.Weekday]int{
		time.Monday:    0,
		time.Tuesday:   1,
		time.Wednesday: 2,
		time.Thursday:  3,
		time.Friday:    4,
		time.Saturday:  5,
		time.Sunday:    6,
	}
	idx := weekdayToAMD[wd]
	return c.Workweek[idx] == '1'
}

// InsuranceMode selects which insurance crosswalk should be used.
type InsuranceMode string

const (
	InsuranceModeMedical InsuranceMode = "medical"
	InsuranceModeVision  InsuranceMode = "vision"
)

// IsAllowedColumn checks if a column ID belongs to this office.
func (o *OfficeConfig) IsAllowedColumn(columnID string) bool {
	_, ok := o.Columns[columnID]
	return ok
}

// AllowedColumnIDs returns all column IDs for this office.
func (o *OfficeConfig) AllowedColumnIDs() []string {
	ids := make([]string, 0, len(o.Columns))
	for id := range o.Columns {
		ids = append(ids, id)
	}
	return ids
}

// ColumnsForRouting returns the allowed column IDs for a routing rule at this office.
func (o *OfficeConfig) ColumnsForRouting(rule RoutingRule) map[string]bool {
	if rule == RoutingNotAccepted {
		return nil
	}

	colIDs, ok := o.RoutingTiers[rule]
	if !ok {
		if rule == RoutingOpticalOnly {
			return map[string]bool{}
		}
		// Fall back to the accepted lane
		colIDs = o.RoutingTiers[RoutingAccepted]
	}

	result := make(map[string]bool, len(colIDs))
	for _, id := range colIDs {
		result[id] = true
	}
	return result
}

// ProvidersForRouting returns the display names for a routing rule at this office.
func (o *OfficeConfig) ProvidersForRouting(rule RoutingRule) []string {
	if rule == RoutingNotAccepted {
		return nil
	}

	colIDs, ok := o.RoutingTiers[rule]
	if !ok {
		if rule == RoutingOpticalOnly {
			return []string{}
		}
		colIDs = o.RoutingTiers[RoutingAccepted]
	}

	names := make([]string, 0, len(colIDs))
	for _, id := range colIDs {
		if col, ok := o.Columns[id]; ok {
			names = append(names, col.ShortName)
		}
	}
	return names
}

// ValidProviderNames returns all provider short names for this office.
func (o *OfficeConfig) ValidProviderNames() []string {
	names := make([]string, 0, len(o.Columns))
	for _, col := range o.Columns {
		names = append(names, col.ShortName)
	}
	return names
}

// ProviderDisplayName returns the display name for a profile ID.
func (o *OfficeConfig) ProviderDisplayName(profileID string) string {
	for _, col := range o.Columns {
		if col.ProfileID == profileID {
			return col.DisplayName
		}
	}
	return ""
}

// FriendlyProviderName maps an AMD provider name to a friendly display name.
func (o *OfficeConfig) FriendlyProviderName(amdName string) string {
	upper := strings.ToUpper(amdName)
	match := ""
	for _, col := range o.Columns {
		if col.MatchKey != "" && strings.Contains(upper, col.MatchKey) {
			if match == "" || len(col.DisplayName) < len(match) {
				match = col.DisplayName
			}
		}
	}
	if match != "" {
		return match
	}
	return amdName
}

// AppointmentColor returns the booking color for an appointment type ID.
func (o *OfficeConfig) AppointmentColor(typeID int) (string, bool) {
	color, ok := DefaultAppointmentTypeColors[typeID]
	return color, ok
}

// AppointmentTypeName returns the friendly name for an appointment type ID.
func (o *OfficeConfig) AppointmentTypeName(typeID int) (string, bool) {
	name, ok := DefaultAppointmentTypeNames[typeID]
	return name, ok
}

// DefaultAppointmentTypeColors maps AMD appointment type IDs to booking colors.
// NOTE: These IDs are placeholders inherited from the Abita fork. The Exult
// AMD tenant has not been probed for its real appointment-type IDs yet; the
// runtime still passes the configured ID through to AMD so the categories
// (color buckets) remain useful as a generic taxonomy until Exult-specific
// IDs are wired in.
var DefaultAppointmentTypeColors = map[int]string{
	1006: "RED",    // New Adult Medical
	1004: "GREEN",  // New Pediatric Medical
	1007: "ORANGE", // Established Adult Medical (Follow Up)
	1005: "PINK",   // Established Pediatric Medical (Follow Up)
	1008: "BLUE",   // Post Op
	1010: "TEAL",   // New Adult Vision
	3364: "ROSE",   // Established Adult Vision
	4244: "BROWN",  // New Pediatric Vision
	4245: "GRAY",   // Established Pediatric Vision
}

// DefaultAppointmentTypeNames maps AMD appointment type IDs to friendly names.
var DefaultAppointmentTypeNames = map[int]string{
	1006: "New Adult Medical",
	1004: "New Pediatric Medical",
	1007: "Established Adult Medical (Follow Up)",
	1005: "Established Pediatric Medical (Follow Up)",
	1008: "Post Op",
	1010: "New Adult Vision",
	3364: "Established Adult Vision",
	4244: "New Pediatric Vision",
	4245: "Established Pediatric Vision",
}

var opticalAppointmentTypes = map[int]bool{
	1010: true,
	3364: true,
	4244: true,
	4245: true,
}

// devAppointmentTypes maps prod type IDs to dev type IDs.
// Only used when AMD_ENV=dev; in prod the IDs pass through unchanged.
var devAppointmentTypes = map[int]int{
	1006: 1006,
	1004: 1004,
	1007: 1007,
	1005: 1005,
	1008: 1008,
	1010: 1010,
	3364: 3364,
	4244: 4244,
	4245: 4245,
}

// isDevEnv tracks whether we're running in dev mode. Set by InitRegistry.
var isDevEnv bool

// ResolveAppointmentTypeID translates a prod type ID to the env-specific ID.
// In prod, returns the ID unchanged. In dev, maps to the dev ID.
func ResolveAppointmentTypeID(typeID int) (int, bool) {
	if _, ok := DefaultAppointmentTypeColors[typeID]; !ok {
		return 0, false
	}
	if isDevEnv {
		devID, ok := devAppointmentTypes[typeID]
		return devID, ok
	}
	return typeID, true
}

// AllowsAppointmentType reports whether an appointment type can be booked for
// this office under the given routing rule. Vision appointment types only
// flow through the optical_only lane; medical types only flow through the
// accepted (medical) lane.
func (o *OfficeConfig) AllowsAppointmentType(typeID int, routing RoutingRule) bool {
	if _, ok := DefaultAppointmentTypeColors[typeID]; !ok {
		return false
	}

	if routing == RoutingOpticalOnly {
		// Optical lane only accepts vision types — and only if the office
		// has at least one routine-vision column configured.
		if len(o.ColumnsForRouting(RoutingOpticalOnly)) == 0 {
			return false
		}
		return opticalAppointmentTypes[typeID]
	}

	// Medical lane rejects vision types.
	if opticalAppointmentTypes[typeID] {
		return false
	}
	return true
}

// Exult Healthcare AMD configuration
// ---------------------------------
//
// One AMD tenant (office key 161112) backs two physical offices:
//   • McKinney — facility 3197, the headquarters at 4801 Medical Center Dr.
//   • Sherman  — facility 3198, satellite office.
//
// The columns below are sourced live from getschedulersetup against the
// ABS-AVMD AMD tenant (see SUMMARY.md). Workweek bitmaps follow the AMD
// convention: char[0]=Mon, char[1]=Tue, …, char[6]=Sun.
//
// Routing model: Exult does not have age-based or insurance-tier-based
// provider gating. Patients with accepted insurance can see any provider at
// their chosen office (RoutingAccepted). Patients whose insurance is not
// accepted at the office get RoutingNotAccepted.
//
// Office registry is keyed by SIP trunk phone number (E.164). Until the SIP
// trunks are wired up for both offices, the registry also accepts the office
// ID strings ("mckinney", "sherman") and the facility IDs as alternate
// lookup keys via LookupOffice.

// Phone keys used by the office registry. The McKinney key matches the
// clinic's published main line; the Sherman key is a placeholder until the
// satellite office's SIP trunk is configured.
const (
	mckinneyPhoneKey = "+19723694220"
	shermanPhoneKey  = "+19723694221"
)

func newMcKinneyOffice() *OfficeConfig {
	cols := map[string]OfficeColumn{
		"3325": {ProfileID: "4579", DisplayName: "Dr. Deepika Bhargava", ShortName: "Dr. Bhargava", MatchKey: "BHARGAVA", Workweek: "1011100"},
		"3351": {ProfileID: "4572", DisplayName: "Skye Toles", ShortName: "Skye Toles", MatchKey: "TOLES", Workweek: "1111100"},
		"3352": {ProfileID: "4573", DisplayName: "Jerritt Todd", ShortName: "Jerritt Todd", MatchKey: "TODD", Workweek: "1111110"},
		"3366": {ProfileID: "4581", DisplayName: "Ngomeni Mbilikira", ShortName: "Ngomeni Mbilikira", MatchKey: "MBILIKIRA", Workweek: "0011000"},
		"3396": {ProfileID: "4635", DisplayName: "Bria Hawkins", ShortName: "Bria Hawkins", MatchKey: "HAWKINS", Workweek: "1101100"},
		"3694": {ProfileID: "4915", DisplayName: "Vanajakshi Dattatreya", ShortName: "Vanajakshi Dattatreya", MatchKey: "DATTATREYA", Workweek: "0000100"},
		"8059": {ProfileID: "30752", DisplayName: "Serah Mayodi", ShortName: "Serah Mayodi", MatchKey: "MAYODI", Workweek: "1010000"},
	}
	colIDs := make([]string, 0, len(cols))
	for id := range cols {
		colIDs = append(colIDs, id)
	}
	return &OfficeConfig{
		ID:               "mckinney",
		DisplayName:      "McKinney",
		FacilityID:       "3197",
		DefaultProfileID: "4579", // Dr. Deepika Bhargava — default per CLAUDE.md
		Columns:          cols,
		RoutingTiers: map[RoutingRule][]string{
			RoutingAccepted: colIDs,
		},
	}
}

func newShermanOffice() *OfficeConfig {
	cols := map[string]OfficeColumn{
		"3345": {ProfileID: "4581", DisplayName: "Ngomeni Mbilikira", ShortName: "Ngomeni Mbilikira", MatchKey: "MBILIKIRA", Workweek: "1100000"},
		"3415": {ProfileID: "4702", DisplayName: "Rhonda Emmons", ShortName: "Rhonda Emmons", MatchKey: "EMMONS", Workweek: "1111000"},
		"8057": {ProfileID: "4579", DisplayName: "Dr. Deepika Bhargava", ShortName: "Dr. Bhargava", MatchKey: "BHARGAVA", Workweek: "0100000"},
		"8058": {ProfileID: "30752", DisplayName: "Serah Mayodi", ShortName: "Serah Mayodi", MatchKey: "MAYODI", Workweek: "0100000"},
	}
	colIDs := make([]string, 0, len(cols))
	for id := range cols {
		colIDs = append(colIDs, id)
	}
	return &OfficeConfig{
		ID:               "sherman",
		DisplayName:      "Sherman",
		FacilityID:       "3198",
		DefaultProfileID: "4702", // Rhonda Emmons — Sherman-resident provider
		Columns:          cols,
		RoutingTiers: map[RoutingRule][]string{
			RoutingAccepted: colIDs,
		},
	}
}

// prodOffices contains office configs keyed by SIP trunk phone number (E.164).
var prodOffices = map[string]*OfficeConfig{
	mckinneyPhoneKey: newMcKinneyOffice(),
	shermanPhoneKey:  newShermanOffice(),
}

// devOffices mirrors prodOffices for now — Exult has a single AMD tenant and
// no separate dev environment configured. Kept as a separate map so callers
// can rely on InitRegistry semantics without changing call sites.
var devOffices = map[string]*OfficeConfig{
	mckinneyPhoneKey: newMcKinneyOffice(),
	shermanPhoneKey:  newShermanOffice(),
}

// OfficeRegistry maps SIP trunk phone numbers (E.164) to office configurations.
// Defaults to prod; call InitRegistry to switch environments.
var OfficeRegistry = prodOffices

// DefaultPhone is the fallback phone key when no office is specified in a request.
// Updated by InitRegistry to match the active environment.
var DefaultPhone = mckinneyPhoneKey

// InitRegistry sets the active office registry based on the AMD_ENV value.
// "dev" loads the dev registry; anything else (including empty) loads prod.
// Exult has no separate dev tenant today, so both registries are equivalent.
func InitRegistry(env string) {
	switch env {
	case "dev":
		OfficeRegistry = devOffices
		DefaultPhone = mckinneyPhoneKey
		isDevEnv = true
		log.Printf("Office registry: dev")
	default:
		OfficeRegistry = prodOffices
		DefaultPhone = mckinneyPhoneKey
		isDevEnv = false
		log.Printf("Office registry: prod")
	}
}

// StripToDigits removes all non-digit characters from a string.
func StripToDigits(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// NormalizePhoneDigits strips a phone number to digits and removes the
// leading US country code ("1") if the result is 11 digits. AMD stores
// 10-digit numbers and won't match on 11.
func NormalizePhoneDigits(s string) string {
	digits := StripToDigits(s)
	if len(digits) == 11 && digits[0] == '1' {
		return digits[1:]
	}
	return digits
}

// LookupOffice resolves a request-supplied office identifier to its config.
// Accepts: SIP trunk phone in E.164 (with or without "+"), the office ID
// ("mckinney" / "sherman"), the display name ("McKinney" / "Sherman"), or
// the AMD facility ID ("3197" / "3198").
func LookupOffice(key string) (*OfficeConfig, bool) {
	if office, ok := OfficeRegistry[key]; ok {
		return office, true
	}
	if len(key) > 0 && key[0] != '+' {
		if office, ok := OfficeRegistry["+"+key]; ok {
			return office, true
		}
	}
	normalized := strings.ToLower(strings.TrimSpace(key))
	for _, office := range OfficeRegistry {
		if strings.EqualFold(office.ID, normalized) ||
			strings.EqualFold(office.DisplayName, normalized) ||
			office.FacilityID == key {
			return office, true
		}
	}
	return nil, false
}

// DefaultOffice returns the fallback office config (McKinney).
func DefaultOffice() *OfficeConfig {
	return OfficeRegistry[DefaultPhone]
}

// ValidOfficeNames returns the list of recognized office display names.
func ValidOfficeNames() []string {
	seen := make(map[string]bool, len(OfficeRegistry))
	names := make([]string, 0, len(OfficeRegistry))
	for _, office := range OfficeRegistry {
		if seen[office.DisplayName] {
			continue
		}
		seen[office.DisplayName] = true
		names = append(names, office.DisplayName)
	}
	return names
}
