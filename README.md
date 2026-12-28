# wang-clickhouse

A small Wang client for the ClickHouse HTTP interface. Version 0.1.0 supports bounded synchronous text queries and ClickHouse typed query parameter bindings without SQL string interpolation. It deliberately does not offer an ORM, binary Native format, query streaming, async pooling or automatic retry for writes.

```wang
import "../src/Lib.wang" as clickhouse;

fn main() {
    var parameters: Map<string, string> = Map.New();
    parameters.Set("name", "example");
    var result = clickhouse.Execute("http://127.0.0.1:8123", "default", r#"SELECT {name:String} FORMAT TSV"#, parameters, 1048576, 5000);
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
