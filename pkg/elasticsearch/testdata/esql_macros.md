# Macro conformance

- From: 2024-01-01T00:00:00Z
- To: 2024-01-02T00:00:00Z
- Interval: 5m0s
- IntervalMS: 300000
- Table: `metrics`
- Column: `value`

| Case | Invocation | Output |
|---|---|---|
| `FROM $__index` | `FROM $__index` | `FROM logs-*` |
| `FROM $__index()` | `FROM $__index()` | `FROM logs-*` |
| `FROM $__index(a)` | `FROM $__index(a)` | `FROM logs-*` |
| `FROM $__index(COALESCE(a, b))` | `FROM $__index(COALESCE(a, b))` | `FROM logs-*` |
| `FROM $__index \| LOOKUP JOIN $__index ON id` | `FROM $__index \| LOOKUP JOIN $__index ON id` | `FROM logs-* \| LOOKUP JOIN logs-* ON id` |
| `FROM $__index \| WHERE message == "a) -- $__index"` | `FROM $__index \| WHERE message == "a) -- $__index"` | `FROM logs-* \| WHERE message == "a) -- logs-*"` |
| `FROM $__index // $__index` | `FROM $__index // $__index` | `FROM logs-* // logs-*` |
| `FROM $__index /* $__index */` | `FROM $__index /* $__index */` | `FROM logs-* /* logs-* */` |
| `engine: unknown macro passes through` | `SELECT $__conformanceUnknown(a, b)` | `SELECT $__conformanceUnknown(a, b)` |
| `engine: macro inside a line comment` | `SELECT 1 -- $__conformanceProbe` | `SELECT 1 -- PROBE` |
| `engine: macro inside a block comment` | `SELECT /* $__conformanceProbe */ 1` | `SELECT /* PROBE */ 1` |
| `engine: trailing SQLCommenter tag` | `SELECT $__conformanceProbe /*traceparent='00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01'*/` | `SELECT PROBE /*traceparent='00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01'*/` |
