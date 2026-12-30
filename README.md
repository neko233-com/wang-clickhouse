# wang-clickhouse

A small Wang client for the ClickHouse HTTP interface. Version 0.1.0 supports bounded synchronous text queries and ClickHouse typed query parameter bindings without SQL string interpolation. It deliberately does not offer an ORM, binary Native format, query streaming, async pooling or automatic retry for writes.

```wang
import "../src/Lib.wang" as ClickHouse;

fn main() {
    var parameters: Map<string, string> = Map.New();
    parameters.Set("name", "example");
    var result = ClickHouse.Execute("http://127.0.0.1:8123", "default", r#"SELECT {name:String} FORMAT TSV"#, parameters, 1048576, 5000);
    if (result.Ok) {
        Io.Println(result.Body);
    } else {
        Io.Println(result.Error);
    }
}
```

- `BuildRequest`: validates an HTTP(S) origin, SQL size, parameter count/name/value sizes, response byte and timeout limits. Uses ClickHouse `param_<name>` URL parameters and the SQL unchanged in a POST body. Use raw Wang strings for SQL placeholders (`r#"..."#`). Pass trusted SQL templates, not user-supplied SQL; binding protects values, not arbitrary identifiers or fragments. Parameter values appear in URLs, and should not contain secrets.
- `Authorize`: constructs a new request using standard Basic authorization, HTTPS only. Supply credentials at runtime, never in source, URLs or logs. Only allow trusted origins; Wang's HTTP transport currently follows redirects. TLS/private CA interoperability and real authenticated ClickHouse have not yet been validated.
- `Send` / `Execute`: use Wang `Net.HttpFetch` with a caller-selected response budget (1–16 MiB maximum), timeout (1–120000 ms), and bounded inputs. Returns transport/HTTP status, raw text body and explicit error. The caller chooses ClickHouse `FORMAT` (e.g. TSV, JSONEachRow); no binary decoding or automatic JSON parsing. An HTTP success is not evidence that delayed server exceptions embedded in the response did not occur; callers needing atomic completion should set ClickHouse `wait_end_of_query=1` in a trusted query's settings and inspect the chosen format.
- `DecodeResponse`: maps the Wang transport result to a `QueryResult`. A non-2xx status retains the server response body for diagnostics; don't log sensitive response text by default.

## Verification

Wang 1.0.9 on macOS arm64:

```
wang test . --strict -j 1
wang test . --native --strict -j 1
```

Four VM and four native tests passed for parameter escaping/unchanged SQL, validation, authorization request construction and result mapping. Actual VM HTTP round-trip passed against a single ephemeral localhost fixture checking the exact POST target and SQL body (`examples/Loopback.wang`). No external network or ClickHouse server was contacted. Native tests exercise the pure request/result logic, not actual network execution. Live ClickHouse integration, server authentication, TLS and large streaming workloads are unverified. Explicit `var` spelling is used for source compatibility during Wang's immutable-binding migration; update non-reassigned bindings to `const` when that compiler reaches its stable release.

## Game telemetry and bounded column batches

`NewTsvReader(width, maximumRowBytes, maximumChunkBytes, maximumRowsPerBatch)`
consumes **caller-provided UTF-8 byte windows** using `Feed(data, offset, length)`.
It uses Wang's incremental UTF-8 decoder, so a scalar split between successive
chunks is preserved. The reader keeps only the pending partial row plus a
bounded chunk; callers own delivered batches and must release them when done.
`TsvBatch.Columns` contains one `TsvColumn` per projected column, each with
parallel `Values` and `Nulls` vectors; `RowCount` is the common length. The
reader preserves text such as `0007`, decimal strings and Unicode without
schema guessing. `\N` means NULL; `\\N` represents literal backslash-N.

- Limits: 1–128 columns, 1–1,048,576 bytes/row or chunk, 1–4,096 rows/feed.
  A chunk/window admission failure consumes nothing. Once parsing begins,
  invalid UTF-8, malformed fields, width mismatch or budget failure rejects the
  entire current batch and permanently invalidates the reader. Earlier delivered
  batches are not rolled back. `Finish()` requires LF termination and a complete
  UTF-8 scalar, and must succeed before treating the whole stream as complete.
- Scope is canonical default ClickHouse `FORMAT TabSeparated` UTF-8 output:
  default NULL marker, LF rows and canonical output escapes (see
  [ClickHouse format documentation](https://clickhouse.com/docs/reference/formats/TabSeparated/TabSeparated)).
  No header rows, totals/extremes, custom NULL markers, embedded raw line feeds,
  alternate input escape forms, binary data or nested type interpretation.
- `EncodeTsvBatch(batch, maximumBytes)` validates column lengths/null masks and
  serializes a bounded batch. No partial output on budget/shape failure.
- `BuildTsvInsert(endpoint, database, table, columns, batch, maximumBatchBytes,
  maximumResponseBytes, timeoutMilliseconds)` validates simple identifiers and
  emits an HTTP `INSERT ... FORMAT TabSeparated` request. `Send` is explicit;
  there is no automatic retry of inserts. Schema compatibility, deduplication,
  transactional delivery and server ACKs remain the caller's responsibility.
  Bound batches can be queued by caller to limit memory and backpressure.

See [`examples/TelemetryBatch.wang`](examples/TelemetryBatch.wang) for two
synthetic events using byte-chunk ingestion and nullable details. It requires an
explicit caller-owned endpoint (no default credentials or fallback address).
`Net.HttpFetch` is still a bounded, buffered HTTP transport: this is an
incremental **data codec**, not a streaming HTTP response or a big-data engine.

Verification: Wang 1.0.9 macOS arm64, VM and native 7/7 each. A tiny VM
loopback HTTP fixture checked the exact two-event POST request including UTF-8,
NULL and escaped tab. The reader test covers split UTF-8 and escape boundaries,
invalid bytes and missing final LF; budget rejection produces no partial batch.
No real ClickHouse server, multi-gigabyte dataset, authenticated TLS or native
network execution was tested.

Ownership follow-up: TSV batch mutation is managed by its owner and invalid authorization returns a fresh failure. Strict package check and seven VM/native tests each pass on the current Mac compiler.

## Opt-in bounded private-network transport

`SendBounded(request, allowedEndpoint)` sends one POST over plaintext HTTP
to a literal IPv4 address and exact independently trusted `host:port`. Use
only for a trusted isolated network, never public networks or credentials.
`BuildRequest` and `BuildTsvInsert` produce suitable request descriptors; the
new API revalidates the shape, canonical URL keys (one database plus up to 64
unique typed parameters), UTF-8 escaped values, and permits only the exact
Content-Type header. Extra options/headers, authentication, arbitrary query
keys, TLS, DNS endpoint names and mismatched endpoints are rejected before I/O.
Keep credentials and sensitive values out of SQL and parameters; plaintext
does not provide confidentiality. Caps: URL 4 KiB, serialized HTTP request
1 MiB including headers, response wire bytes 4 MiB including headers, transport
deadline 1–60,000 ms. Existing compatibility Send/Execute/Authorize remain
unchanged; their transport and redirect behavior are not this bounded contract.

`TransportOk` means a complete framed HTTP response, even for 302/400.
`UnknownOutcome` is conservative when bytes may have been dispatched but no
complete response arrived; no retry/replay/redirect is attempted. A false
unknown flag does **not** prove write atomicity, rollback or exactly-once
delivery. A 2xx HTTP status does not exclude delayed ClickHouse exceptions;
inspect the chosen format and server-side query settings. No server retry or
transaction layer is supplied. The caller owns recovery and idempotency.

The manifest's root Git dependency `wang-http` is locked to exact public
main commit `30a8fa61a2467e739e7b6a9af4cc455b0afe7732` (v2 lock).
Strict package + consumer checks passed. Four new VM and four native tests
use only ephemeral local HTTP mocks: exact UTF-8 telemetry POST, escaped typed
parameters, 302/400 no replay, predispatch credential/URL/budget refusal,
timeout and truncation after dispatch. No real ClickHouse server, TLS,
authenticated endpoint, cross-platform or production acceptance. The seven
previous tests were separately verified at the preceding ownership stage.

Exact HTTP root dependency updated to verified `b1b89ca4fe805ac4a7ede1e0072dd90020861dc0` so the forthcoming optional HTTPS child and the plaintext root share one immutable HTTP repository snapshot. Strict root and both consumers pass, existing Mac VM/native local request/TSV groups 11/11 each. No runtime source change and no real ClickHouse/TLS acceptance at this dependency stage.

Optional [wang-clickhouse-https](https/README.md) provides a separate bounded native TLS1.3 secure query/TSV transport with exact independent endpoint/name/DER trust, no redirects or replay; prefer it over legacy credential-bearing `Authorize`/`Send`. Root plaintext compatibility unchanged. Only native Linux x64 lane, no live external ClickHouse or arbitrary delayed server error guarantee.

Actual compiler-owned official **CWANG=0** HTTPS installed gate: 15/15 typed query/insert, unexpected body, delayed exception header/marker, status/redirect no replay, wrong CA/name, invalid auth/insecure/bad table, size/stall/truncation; no real database. Exact frozen four-row v3 lock unchanged, Git-only compiler PATH, no external archive/toolchain. See [child reproducibility receipt](https/README.md). AArch64 Kiri host with amd64 target guest; no real service/physical x64 or other platform claim.

## Canonical migration receipt

Current source requires PascalCase aliases `ClickHouse`, `ClickHouseHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 11/11 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/327/54 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
