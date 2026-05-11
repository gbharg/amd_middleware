# Multi-Office Support

## How Office Routing Works

Each ElevenLabs/LiveKit agent serves one office. When a call comes in, the middleware determines which office it's for using the **phone number the caller dialed** (the SIP trunk number), the `office` field in the request body, or a lookup by office ID / facility ID / display name.

### Call Flow

1. Call arrives → LiveKit extracts `sip.trunkPhoneNumber` (e.g., `+19723694220`)
2. `main.ts` calls `setOffice(trunkPhone)` once at call start
3. Every tool call automatically includes `"office": "+19723694220"` (or `"mckinney"` / `"sherman"`) in the request body
4. Middleware's `LookupOffice()` resolves the key → returns the `OfficeConfig`
5. The resolved `OfficeConfig` determines: facility ID, allowed providers, routing rules, appointment colors, and profile ID for new patients

### Where Office Config Lives

All office configuration is in one file: `internal/domain/office.go`

- `prodOffices` / `devOffices` — full config for each office (facility, columns, providers, routing)
- `OfficeRegistry` — currently active registry (toggled by `InitRegistry`)
- `LookupOffice(key)` — accepts SIP trunk phone (E.164 with or without `+`), office ID, display name, or facility ID

### Current Offices (Exult Healthcare)

| Office | ID | Facility ID | Phone key | Providers |
|--------|----|-------------|-----------|-----------|
| McKinney | `mckinney` | 3197 | +1 (972) 369-4220 | Dr. Deepika Bhargava, Skye Toles, Jerritt Todd, Ngomeni Mbilikira, Bria Hawkins, Vanajakshi Dattatreya, Serah Mayodi |
| Sherman | `sherman` | 3198 | +1 (972) 369-4221 (placeholder) | Ngomeni Mbilikira, Rhonda Emmons, Dr. Deepika Bhargava (Tue), Serah Mayodi (Tue) |

Both offices live under a single AMD tenant (office key `161112`, app name `ABS-AVMD`).

Column metadata (workweek bitmaps, hours, IDs) is sourced from AMD `getschedulersetup` — see `/tmp/exult-amd-probe/SUMMARY.md` for the live probe used to seed `office.go`.

## Adding a New Office

1. Probe AMD for the office's columns: `getschedulersetup` (XMLRPC).
2. Add a `newXxxOffice()` factory in `internal/domain/office.go` following the McKinney/Sherman pattern.
3. Register it in `prodOffices` (and `devOffices` if applicable) under its SIP trunk phone key.
4. Update this README's table and add a smoke test case in `internal/domain/office_test.go`.

## Routing Model

Exult uses binary routing (`accepted` / `not_accepted`) rather than the tiered model the original Abita fork used. There is no pediatric override — minors flow through the same routing lane as adults. See `INSURANCE_CROSSWALK.md` for the carrier list.
