package domain

import "strings"

// RoutingRule determines whether a patient's insurance is accepted at the
// office. Exult uses a simplified binary model: a patient with accepted
// medical insurance can see any provider at their chosen office. Routine
// vision is a separate lane (RoutingOpticalOnly) reserved for offices that
// run a dedicated optical column.
type RoutingRule string

const (
	RoutingNotAccepted RoutingRule = "not_accepted"
	RoutingAccepted    RoutingRule = "accepted"
	RoutingOpticalOnly RoutingRule = "optical_only"
)

// InsuranceEntry maps an insurance name to its AMD carrier ID and routing rule.
type InsuranceEntry struct {
	CarrierID       string
	Routing         RoutingRule
	PreauthRequired bool
}

// InsuranceNameMap maps LLM-provided insurance names to carrier ID + routing.
// Keys are normalized (lowercase, no punctuation) via NormalizeForLookup.
//
// Carrier IDs and names below are sourced live from AMD's lookupcarrier
// master file (api=lookupcarrier, ABS-AVMD tenant). See /tmp/exult-amd-probe/
// carriers.json for the full master list. Every entry uses RoutingAccepted —
// the routing tier model from the Abita fork has been collapsed into a
// binary accepted/not-accepted decision per Exult's operations.
//
// TODO: Confirm with Gautam which of the carriers in the AMD master file are
// in-network vs. just listed as a payer. Today every loaded carrier is
// treated as accepted. Update routing to RoutingNotAccepted for any carriers
// that should be rejected.
var InsuranceNameMap = map[string]InsuranceEntry{
	// Aetna
	"aetna": {CarrierID: "car302190", Routing: RoutingAccepted},

	// AARP / Medicare supplements
	"aarp supplemental":              {CarrierID: "car302189", Routing: RoutingAccepted},
	"aarp supplemental health plans": {CarrierID: "car302189", Routing: RoutingAccepted},

	// Allied Benefit Systems
	"allied benefit systems": {CarrierID: "car302191", Routing: RoutingAccepted},

	// Allstate
	"allstate health solutions": {CarrierID: "car302538", Routing: RoutingAccepted},

	// Ambetter (Texas)
	"ambetter": {CarrierID: "car302192", Routing: RoutingAccepted},

	// Amerigroup
	"amerigroup": {CarrierID: "car302211", Routing: RoutingAccepted},

	// APWU
	"apwu health plan": {CarrierID: "car302599", Routing: RoutingAccepted},

	// Bankers Fidelity
	"bankers fidelity": {CarrierID: "car302222", Routing: RoutingAccepted},

	// Baylor Scott & White
	"baylor scott and white":             {CarrierID: "car302397", Routing: RoutingAccepted},
	"baylor scott and white health plan": {CarrierID: "car302397", Routing: RoutingAccepted},

	// BCBS Texas
	"bcbs of texas":                  {CarrierID: "car302193", Routing: RoutingAccepted},
	"blue cross blue shield of texas": {CarrierID: "car302193", Routing: RoutingAccepted},
	"bcbs medicare":                  {CarrierID: "car302196", Routing: RoutingAccepted},
	"blue cross blue shield medicare": {CarrierID: "car302196", Routing: RoutingAccepted},

	// Behavioral health
	"behavioral health systems": {CarrierID: "car302194", Routing: RoutingAccepted},

	// Bind / Surest
	"bind benefits": {CarrierID: "car302195", Routing: RoutingAccepted},
	"surest":        {CarrierID: "car302169", Routing: RoutingAccepted},

	// Boon-Chapman
	"boon chapman": {CarrierID: "car302197", Routing: RoutingAccepted},

	// Care N Care
	"care n care": {CarrierID: "car302198", Routing: RoutingAccepted},

	// Catasys
	"catasys health": {CarrierID: "car302125", Routing: RoutingAccepted},

	// CHAMPVA
	"champva": {CarrierID: "car302199", Routing: RoutingAccepted},

	// Cigna
	"cigna":              {CarrierID: "car302200", Routing: RoutingAccepted},
	"cigna healthspring": {CarrierID: "car302201", Routing: RoutingAccepted},

	// Curative
	"curative health plan": {CarrierID: "car302605", Routing: RoutingAccepted},

	// Elips
	"elips life insurance": {CarrierID: "car302124", Routing: RoutingAccepted},

	// EMI
	"emi health":      {CarrierID: "car302123", Routing: RoutingAccepted},
	"emi health plan": {CarrierID: "car302123", Routing: RoutingAccepted},

	// Employers Health Network
	"employers health network": {CarrierID: "car302544", Routing: RoutingAccepted},

	// First Health Network
	"first health network": {CarrierID: "car302126", Routing: RoutingAccepted},

	// GEHA
	"geha": {CarrierID: "car302127", Routing: RoutingAccepted},

	// Golden Rule
	"golden rule": {CarrierID: "car302128", Routing: RoutingAccepted},

	// Gravie
	"gravie": {CarrierID: "car302130", Routing: RoutingAccepted},

	// Group & Pension Administrators
	"group and pension administrators": {CarrierID: "car302203", Routing: RoutingAccepted},

	// Group Resources
	"group resources": {CarrierID: "car302131", Routing: RoutingAccepted},

	// Health Choice
	"health choice": {CarrierID: "car302133", Routing: RoutingAccepted},

	// Health Comp
	"health comp": {CarrierID: "car302132", Routing: RoutingAccepted},

	// Health Plan Inc
	"health plan inc": {CarrierID: "car302136", Routing: RoutingAccepted},

	// HealthSmart
	"healthsmart preferred care": {CarrierID: "car302134", Routing: RoutingAccepted},

	// Horizon NJ Health
	"horizon nj health": {CarrierID: "car302135", Routing: RoutingAccepted},

	// Humana
	"humana": {CarrierID: "car302137", Routing: RoutingAccepted},

	// Imagine 360
	"imagine 360": {CarrierID: "car302139", Routing: RoutingAccepted},
	"imagine360":  {CarrierID: "car302139", Routing: RoutingAccepted},

	// Imperial
	"imperial insurance":          {CarrierID: "car302549", Routing: RoutingAccepted},
	"imperial insurance companies": {CarrierID: "car302549", Routing: RoutingAccepted},

	// Insurance Benefit Systems
	"insurance benefit systems": {CarrierID: "car302138", Routing: RoutingAccepted},

	// KS Plan
	"ks plan administrators": {CarrierID: "car302140", Routing: RoutingAccepted},

	// Lucent Health
	"lucent health": {CarrierID: "car302142", Routing: RoutingAccepted},

	// Lumico
	"lumico":                  {CarrierID: "car302141", Routing: RoutingAccepted},
	"lumico insurance medicare": {CarrierID: "car302141", Routing: RoutingAccepted},

	// Magellan Behavioral Health
	"magellan behavioral health": {CarrierID: "car302144", Routing: RoutingAccepted},

	// Manhattan Life
	"manhattan life":                   {CarrierID: "car302148", Routing: RoutingAccepted},
	"manhattan life insurance":         {CarrierID: "car302148", Routing: RoutingAccepted},
	"manhattan life insurance company": {CarrierID: "car302148", Routing: RoutingAccepted},

	// Marpai
	"marpai":        {CarrierID: "car302143", Routing: RoutingAccepted},
	"marpai health": {CarrierID: "car302150", Routing: RoutingAccepted},

	// Medicaid Texas
	"medicaid":       {CarrierID: "car302145", Routing: RoutingAccepted},
	"medicaid texas": {CarrierID: "car302145", Routing: RoutingAccepted},
	"texas medicaid": {CarrierID: "car302145", Routing: RoutingAccepted},

	// Medicare
	"medicare": {CarrierID: "car302146", Routing: RoutingAccepted},

	// Meritain Health
	"meritain":        {CarrierID: "car302147", Routing: RoutingAccepted},
	"meritain health": {CarrierID: "car302147", Routing: RoutingAccepted},

	// Molina (Texas)
	"molina":                    {CarrierID: "car302149", Routing: RoutingAccepted},
	"molina healthcare":         {CarrierID: "car302149", Routing: RoutingAccepted},
	"molina healthcare of texas": {CarrierID: "car302149", Routing: RoutingAccepted},

	// Mutual of Omaha
	"mutual of omaha": {CarrierID: "car302151", Routing: RoutingAccepted},

	// Nassau Life
	"nassau life":                   {CarrierID: "car302153", Routing: RoutingAccepted},
	"nassau life insurance":         {CarrierID: "car302153", Routing: RoutingAccepted},
	"nassau life insurance company": {CarrierID: "car302153", Routing: RoutingAccepted},

	// NALC
	"naolc": {CarrierID: "car302152", Routing: RoutingAccepted},
	"national association of letter carriers": {CarrierID: "car302152", Routing: RoutingAccepted},

	// New Era Life
	"new era life":                   {CarrierID: "car302154", Routing: RoutingAccepted},
	"new era life insurance":         {CarrierID: "car302154", Routing: RoutingAccepted},
	"new era life insurance company": {CarrierID: "car302154", Routing: RoutingAccepted},

	// Old Surety
	"old surety":      {CarrierID: "car302552", Routing: RoutingAccepted},
	"old surety life": {CarrierID: "car302552", Routing: RoutingAccepted},

	// Oscar
	"oscar":                  {CarrierID: "car302156", Routing: RoutingAccepted},
	"oscar health":           {CarrierID: "car302156", Routing: RoutingAccepted},
	"oscar health insurance": {CarrierID: "car302156", Routing: RoutingAccepted},

	// PHCS / Savility
	"phcs savility":        {CarrierID: "car302158", Routing: RoutingAccepted},
	"phcs savility payers": {CarrierID: "car302158", Routing: RoutingAccepted},

	// Philadelphia American Life
	"philadelphia american life": {CarrierID: "car302159", Routing: RoutingAccepted},

	// Physicians Mutual
	"physicians mutual":           {CarrierID: "car302559", Routing: RoutingAccepted},
	"physicians mutual insurance": {CarrierID: "car302559", Routing: RoutingAccepted},

	// PAI
	"planned administrators": {CarrierID: "car302157", Routing: RoutingAccepted},
	"pai":                    {CarrierID: "car302157", Routing: RoutingAccepted},

	// PreferredOne
	"preferred one": {CarrierID: "car302160", Routing: RoutingAccepted},
	"preferredone":  {CarrierID: "car302160", Routing: RoutingAccepted},

	// Premera Blue Cross
	"premera blue cross": {CarrierID: "car302161", Routing: RoutingAccepted},

	// Prominence Health Plan
	"prominence health plan": {CarrierID: "car302162", Routing: RoutingAccepted},

	// Railroad Medicare
	"railroad medicare": {CarrierID: "car302163", Routing: RoutingAccepted},

	// Reserve National
	"reserve national":           {CarrierID: "car302164", Routing: RoutingAccepted},
	"reserve national insurance": {CarrierID: "car302164", Routing: RoutingAccepted},

	// Sana
	"sana":          {CarrierID: "car302165", Routing: RoutingAccepted},
	"sana benefits": {CarrierID: "car302165", Routing: RoutingAccepted},

	// Scott & White
	"scott and white":             {CarrierID: "car302170", Routing: RoutingAccepted},
	"scott and white health plan": {CarrierID: "car302170", Routing: RoutingAccepted},

	// Selman and Company
	"selman and company": {CarrierID: "car302166", Routing: RoutingAccepted},

	// State Farm
	"state farm":           {CarrierID: "car302168", Routing: RoutingAccepted},
	"state farm insurance": {CarrierID: "car302168", Routing: RoutingAccepted},

	// Superior HealthPlan
	"superior":            {CarrierID: "car302167", Routing: RoutingAccepted},
	"superior healthplan": {CarrierID: "car302167", Routing: RoutingAccepted},

	// Texas Schools Health Benefits
	"texas schools health benefits": {CarrierID: "car302177", Routing: RoutingAccepted},

	// The Health Plan
	"the health plan": {CarrierID: "car302171", Routing: RoutingAccepted},

	// Transamerica
	"transamerica":               {CarrierID: "car302172", Routing: RoutingAccepted},
	"transamerica life insurance": {CarrierID: "car302172", Routing: RoutingAccepted},

	// Tricare
	"tricare":                   {CarrierID: "car302173", Routing: RoutingAccepted},
	"tricare east":              {CarrierID: "car302173", Routing: RoutingAccepted},
	"tricare for life":          {CarrierID: "car302174", Routing: RoutingAccepted},
	"tricare west":              {CarrierID: "car302175", Routing: RoutingAccepted},
	"tricare west region":       {CarrierID: "car302175", Routing: RoutingAccepted},
	"triwest":                   {CarrierID: "car302464", Routing: RoutingAccepted},
	"triwest va ccn":            {CarrierID: "car302464", Routing: RoutingAccepted},

	// Trustmark
	"trustmark": {CarrierID: "car302176", Routing: RoutingAccepted},

	// UnitedHealthcare family
	"united healthcare":                  {CarrierID: "car302179", Routing: RoutingAccepted},
	"united healthcare insurance":        {CarrierID: "car302179", Routing: RoutingAccepted},
	"united healthcare optum":            {CarrierID: "car302155", Routing: RoutingAccepted},
	"united healthcare shared services":  {CarrierID: "car302181", Routing: RoutingAccepted},
	"united healthcare student resources": {CarrierID: "car302182", Routing: RoutingAccepted},
	"united healthcare all savers":       {CarrierID: "car302180", Routing: RoutingAccepted},
	"united behavioral health":           {CarrierID: "car302178", Routing: RoutingAccepted},
	"umr":                                {CarrierID: "car302183", Routing: RoutingAccepted},
	"united medical resources":           {CarrierID: "car302183", Routing: RoutingAccepted},

	// Union Security
	"union security":           {CarrierID: "car302186", Routing: RoutingAccepted},
	"union security insurance": {CarrierID: "car302186", Routing: RoutingAccepted},

	// United American
	"united american":           {CarrierID: "car302184", Routing: RoutingAccepted},
	"united american insurance": {CarrierID: "car302184", Routing: RoutingAccepted},

	// USAA
	"usaa": {CarrierID: "car302185", Routing: RoutingAccepted},

	// WebTPA
	"webtpa": {CarrierID: "car302188", Routing: RoutingAccepted},

	// WellCare
	"wellcare":             {CarrierID: "car302187", Routing: RoutingAccepted},
	"wellcare health plan": {CarrierID: "car302187", Routing: RoutingAccepted},

	// WellMed
	"wellmed": {CarrierID: "car302202", Routing: RoutingAccepted},

	// Other smaller carriers
	"ace property and casualty": {CarrierID: "car302596", Routing: RoutingAccepted},
}

// CarrierRoutingMap maps AMD carrier IDs back to routing rules for existing
// patients (used when we read the carrier ID off the demographics response).
// Built from InsuranceNameMap in init() so the two stay in sync.
var CarrierRoutingMap = map[string]RoutingRule{}

// AmbiguousCarriers are carrier IDs that span multiple acceptance buckets.
// Under Exult's binary routing model none are ambiguous yet; the map is
// retained for forward compatibility (e.g., if a carrier later represents
// both in-network and out-of-network plans we can flag it here).
var AmbiguousCarriers = map[string]bool{}

// InsuranceAliases maps common shorthand names to canonical InsuranceNameMap keys.
// Only alias when ALL plans under that shorthand share the same routing.
var InsuranceAliases = map[string]string{
	"uhc":                       "united healthcare",
	"united":                    "united healthcare",
	"united health care":        "united healthcare",
	"unitedhealthcare":          "united healthcare",
	"unitedhealth":              "united healthcare",
	"bcbs":                      "bcbs of texas",
	"blue cross":                "bcbs of texas",
	"blue cross blue shield":    "bcbs of texas",
	"blueshield":                "bcbs of texas",
	"medicare bcbs":             "bcbs medicare",
	"bsw":                       "baylor scott and white",
	"baylor":                    "baylor scott and white",
	"scottandwhite":             "scott and white",
	"healthspring":              "cigna healthspring",
	"cigna health spring":       "cigna healthspring",
	"superior health":           "superior healthplan",
	"superior health plan":      "superior healthplan",
	"medicaid tx":               "medicaid texas",
	"tx medicaid":               "medicaid texas",
	"molina texas":              "molina healthcare of texas",
	"surestbenefits":            "surest",
	"surest benefits":           "surest",
	"first health":              "first health network",
	"healthsmart":               "healthsmart preferred care",
	"aarp":                      "aarp supplemental",
	"manhattan":                 "manhattan life",
	"old surety life ins":       "old surety",
	"phcs":                      "phcs savility",
	"pai inc":                   "pai",
	"meritain hlth":             "meritain health",
	"tricare prime":             "tricare east",
	"tricare select":            "tricare east",
	"tricare forever":           "tricare for life",
}

// VisionInsuranceNameMap maps accepted routine-vision insurance buckets to
// AMD carrier IDs. Exult does not currently run a dedicated optical column
// (no office has RoutingOpticalOnly), so this map is intentionally empty —
// the optical lane is preserved in the type system but turned off in data.
//
// TODO: When Exult adds routine-vision scheduling, populate this map with
// the vision-only carriers (VSP, EyeMed, etc.) and stand up an optical
// column at the relevant office(s).
var VisionInsuranceNameMap = map[string]InsuranceEntry{}

// VisionInsuranceAliases maps patient-facing routine-vision plan names to
// the billing buckets above. Empty until Exult enables routine-vision.
var VisionInsuranceAliases = map[string]string{}

func init() {
	for _, entry := range InsuranceNameMap {
		if entry.CarrierID == "" {
			continue
		}
		// Last write wins; all current entries map to RoutingAccepted so
		// collisions are benign.
		CarrierRoutingMap[entry.CarrierID] = entry.Routing
	}
}

func lookupInsuranceEntry(name string, entries map[string]InsuranceEntry, aliases map[string]string) (InsuranceEntry, string, bool) {
	normalized := NormalizeForLookup(name)

	if entry, ok := entries[normalized]; ok {
		return entry, normalized, ok
	}

	if canonical, ok := aliases[normalized]; ok {
		entry, ok := entries[canonical]
		return entry, canonical, ok
	}

	return InsuranceEntry{}, "", false
}

func lookupInsuranceFromMaps(name string, entries map[string]InsuranceEntry, aliases map[string]string) (InsuranceEntry, bool) {
	entry, _, ok := lookupInsuranceEntry(name, entries, aliases)
	return entry, ok
}

// LookupInsurance looks up an insurance name and returns its entry.
// First tries exact match in InsuranceNameMap, then checks InsuranceAliases.
// Uses NormalizeForLookup for tolerance of punctuation, casing, and spacing.
func LookupInsurance(name string) (InsuranceEntry, bool) {
	return lookupInsuranceFromMaps(name, InsuranceNameMap, InsuranceAliases)
}

// LookupInsuranceForCoverage chooses the medical or routine-vision crosswalk.
func LookupInsuranceForCoverage(name string, mode InsuranceMode) (InsuranceEntry, bool) {
	if mode == InsuranceModeVision {
		return lookupInsuranceFromMaps(name, VisionInsuranceNameMap, VisionInsuranceAliases)
	}
	return LookupInsurance(name)
}

// applyOfficeMedicalInsurancePolicy is a hook for office-specific medical
// acceptance overrides. Today both Exult offices accept the same carriers so
// this is a no-op; the hook is kept so that office-specific rejections can
// be added later without re-plumbing every call site.
func applyOfficeMedicalInsurancePolicy(entry InsuranceEntry, _ string, _ *OfficeConfig) InsuranceEntry {
	return entry
}

// LookupInsuranceForCoverageAtOffice chooses the medical or routine-vision
// crosswalk and applies office-specific medical acceptance rules.
func LookupInsuranceForCoverageAtOffice(name string, mode InsuranceMode, office *OfficeConfig) (InsuranceEntry, bool) {
	if mode == InsuranceModeVision {
		return lookupInsuranceFromMaps(name, VisionInsuranceNameMap, VisionInsuranceAliases)
	}

	entry, canonicalName, ok := lookupInsuranceEntry(name, InsuranceNameMap, InsuranceAliases)
	if !ok {
		return InsuranceEntry{}, false
	}

	return applyOfficeMedicalInsurancePolicy(entry, canonicalName, office), true
}

// InsuranceModeForCoverage converts an agent-supplied coverage type to a middleware insurance mode.
func InsuranceModeForCoverage(coverageType string) InsuranceMode {
	switch strings.ToLower(strings.TrimSpace(coverageType)) {
	case "routine_vision", "optical_only":
		return InsuranceModeVision
	}

	switch NormalizeForLookup(coverageType) {
	case "routine vision", "vision", "optical", "optical only":
		return InsuranceModeVision
	default:
		return InsuranceModeMedical
	}
}

// RoutingForCarrierID returns the routing rule for a carrier ID read from
// demographics. Returns the rule and whether the carrier spans multiple
// acceptance buckets (today: always false under Exult's binary model).
// Unknown carrier IDs default to RoutingAccepted (most permissive) so that
// new patients don't get rejected just because their carrier hasn't been
// catalogued yet.
func RoutingForCarrierID(carrierID string) (RoutingRule, bool) {
	ambiguous := AmbiguousCarriers[carrierID]

	if rule, ok := CarrierRoutingMap[carrierID]; ok {
		return rule, ambiguous
	}

	// Unknown carrier — default to accepted; let the front desk catch any
	// edge cases at check-in rather than refusing the appointment.
	return RoutingAccepted, ambiguous
}

// RoutingForCarrierIDAtOffice applies office-specific medical acceptance rules
// to the demographics carrier-ID fallback used for existing patients.
func RoutingForCarrierIDAtOffice(carrierID string, _ *OfficeConfig) (RoutingRule, bool) {
	return RoutingForCarrierID(carrierID)
}

// RoutingForDemographicInsurance prefers AMD's carrier name when available,
// then falls back to carrier ID. Office-specific overrides flow through
// applyOfficeMedicalInsurancePolicy (currently a no-op for Exult).
func RoutingForDemographicInsurance(carrierID, carrierName string, office *OfficeConfig) (RoutingRule, bool) {
	if entry, canonicalName, ok := lookupInsuranceEntry(carrierName, InsuranceNameMap, InsuranceAliases); ok {
		entry = applyOfficeMedicalInsurancePolicy(entry, canonicalName, office)
		return entry.Routing, false
	}

	return RoutingForCarrierIDAtOffice(carrierID, office)
}

// ParseRoutingRule converts a string back to a typed RoutingRule.
// Unknown values default to RoutingAccepted so callers fall through to the
// medical lane rather than RoutingNotAccepted.
func ParseRoutingRule(s string) RoutingRule {
	switch RoutingRule(s) {
	case RoutingNotAccepted:
		return RoutingNotAccepted
	case RoutingAccepted:
		return RoutingAccepted
	case RoutingOpticalOnly:
		return RoutingOpticalOnly
	default:
		return RoutingAccepted
	}
}
