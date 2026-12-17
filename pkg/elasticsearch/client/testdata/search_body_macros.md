# Macro conformance

- From: 2024-01-01T00:00:00Z
- To: 2024-01-02T00:00:00Z
- Interval: 5m0s
- IntervalMS: 300000
- Table: `metrics`
- Column: `value`

| Case | Invocation | Output |
|---|---|---|
| `$__interval` | `$__interval` | `5m0s` |
| `$__interval()` | `$__interval()` | `5m0s()` |
| `{"fixed_interval":"$__interval"}` | `{"fixed_interval":"$__interval"}` | `{"fixed_interval":"5m0s"}` |
| `$__interval_ms` | `$__interval_ms` | `300000` |
| `$__interval_ms()` | `$__interval_ms()` | `300000()` |
| `{"interval":$__interval_ms}` | `{"interval":$__interval_ms}` | `{"interval":300000}` |
| `Math.max($__interval_ms, doc['a'].value)` | `Math.max($__interval_ms, doc['a'].value)` | `Math.max(300000, doc['a'].value)` |
| `$__interval_ms(COALESCE(a, b))` | `$__interval_ms(COALESCE(a, b))` | `300000(COALESCE(a, b))` |
| `$__interval_msms` | `$__interval_msms` | `300000ms` |
| `$__interval_msms()` | `$__interval_msms()` | `300000ms()` |
| `{"fixed_interval":"$__interval_msms"}` | `{"fixed_interval":"$__interval_msms"}` | `{"fixed_interval":"300000ms"}` |
| `{"query":"a -- $__interval_ms /* $__interval */"}` | `{"query":"a -- $__interval_ms /* $__interval */"}` | `{"query":"a -- 300000 /* 5m0s */"}` |
| `engine: unknown macro passes through` | `SELECT $__conformanceUnknown(a, b)` | `SELECT $__conformanceUnknown(a, b)` |
| `engine: macro inside a line comment` | `SELECT 1 -- $__conformanceProbe` | `SELECT 1 -- PROBE` |
| `engine: macro inside a block comment` | `SELECT /* $__conformanceProbe */ 1` | `SELECT /* PROBE */ 1` |
| `engine: trailing SQLCommenter tag` | `SELECT $__conformanceProbe /*traceparent='00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01'*/` | `SELECT PROBE /*traceparent='00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01'*/` |
