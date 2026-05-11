# Insurance Crosswalk — Medical Insurance

Source of truth: `internal/domain/insurance.go`
Carrier master file: `/tmp/exult-amd-probe/carriers.json` (probed live from AMD `lookupcarrier`, ABS-AVMD tenant, 2026-05-11)

## How It Works

The LLM has a fixed list of insurance names in its TOOLS prompt. When a patient says their insurance, the LLM picks the matching name and sends it as a string. The middleware maps name → carrier ID + routing rule.

- **Existing patient**: `verify-patient` pulls carrier ID from AMD demographics → middleware looks up routing → returns allowed providers
- **New patient**: LLM sends insurance name → middleware maps to carrier ID (for `addpatient`) + routing (for scheduling)
- **Scheduling**: routing param on availability endpoint → middleware filters columns

## Routing Rules (Exult model)

Exult uses a simplified binary routing model — no age-based or tier-based provider gating.

| Rule | Wire value | Meaning |
|------|------------|---------|
| Accepted | `accepted` | Patient's insurance is in-network at the office; any provider can see them |
| Not Accepted | `not_accepted` | Patient's insurance is not accepted; self-pay only |
| Optical Only | `optical_only` | Reserved for future routine-vision lane (no Exult office runs an optical column today) |

## Carrier Mapping

The middleware loads ~90 carriers from the AMD master file (see `carriers.json`). Today every carrier in the master file is treated as `RoutingAccepted` — confirm with Gautam which carriers should be flipped to `RoutingNotAccepted` and update `internal/domain/insurance.go` accordingly.

Common carrier IDs (selected):

| Insurance | Carrier ID |
|-----------|------------|
| Aetna | `car302190` |
| BCBS of Texas | `car302193` |
| BCBS Medicare | `car302196` |
| Cigna | `car302200` |
| Cigna Healthspring | `car302201` |
| Humana | `car302137` |
| Medicare | `car302146` |
| Medicaid Texas | `car302145` |
| Molina Healthcare of Texas | `car302149` |
| Superior HealthPlan | `car302167` |
| Tricare East | `car302173` |
| Tricare for Life | `car302174` |
| Tricare West | `car302175` |
| TriWest VA CCN | `car302464` |
| United Healthcare | `car302179` |
| UHC Shared Services | `car302181` |
| UMR | `car302183` |
| Wellcare | `car302187` |
| WellMed | `car302202` |

See `internal/domain/insurance.go` for the complete name → carrier ID map, plus aliases (e.g., `UHC` → `united healthcare`, `BCBS` → `bcbs of texas`).
