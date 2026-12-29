# wang-clickhouse-https (opt-in)

Optional bounded native HTTPS ClickHouse client; the root retains its existing plaintext helpers and exact shared HTTP source lock. Separate `wang-clickhouse/https` package, Linux x64 musl native TLS1.3 only. This uses actual independently verified TLS transport but does not claim a live production ClickHouse server, system CA, VM/WBC/Windows/Mac TLS or large streaming workloads.

## Contract

- `NewEndpoint(origin, dialEndpoint, trustedName, caDer, timeoutMs, maxResponseBytes)` requires independently trusted HTTPS origin, canonical numeric IPv4:port matching URI port, certificate SAN name, and one DER root. No credential in config. Supply each nonempty Basic username/password explicitly per call; invalid control characters and colon in username are rejected. Authorization only after TLS trust admission; never log credentials, URLs containing parameter values, SQL, response bodies or provider errors. No redirects/replay or insecure plaintext fallback.
- `ExecuteQuery(endpoint, user, password, database, sql, parameters)` creates a validated root request, uses trusted SQL templates with ClickHouse typed `param_` bindings, independently authenticates HTTPS, returns bounded UTF-8 text. Parameters are URL values; do not include secrets. Do not interpolate untrusted SQL fragments or identifiers.
- `InsertTsv(endpoint, user, password, database, table, columns, batch, maxBatchBytes)` uses the root's validated identifier and bounded TSV encoder, then requires an empty/whitespace-only response body. Split telemetry into explicit batches; no giant memory allocation or automatic client retry.
- 1–60000 ms transport deadline, 1 MiB serialized request, 4 KiB URL, 128 B–4 MiB wire response, 16 KiB TLS windows. Uses fixed bounded result settings (`wait_end_of_query=1`, `max_result_bytes`, overflow throw, no progress headers, explicit exception framing). These mitigate delayed query errors but are not a server resource quota or proof of complete execution. Caller validates the expected format and business effects. Non-2xx response body redacted; known ClickHouse exception header/marker, unsupported content coding, invalid UTF-8 or unexpected insert body fails without partial data. Conservative marker rejection may reject matching data. `TransportOk` means completed framed HTTP, not DB success. `UnknownOutcome=true` on attempted dispatch with transport/malformed response or detected delayed exception; even known error status is not an exactly-once/durability guarantee. Reconcile before another request, never automatically replay writes.
- See official [ClickHouse HTTP response buffering and status caveats](https://clickhouse.com/docs/concepts/features/connect-to-clickhouse/protocols/http#http-response-codes-caveats). No streaming/Native binary format, asynchronous insert durability, cluster or general SQL authorization claims.

## Exact installation

Root ClickHouse `http` and child external `http`/`https` all bind exact `b1b89ca4fe805ac4a7ede1e0072dd90020861dc0`. Child's root `clickhouse` shares the same exact own repository snapshot (no circular self-pin). Install external HTTPS first with an ordinary consumer manifest:

```toml
[dependencies]
https = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
```

`wang get . --install https --commit b1b89ca4fe805ac4a7ede1e0072dd90020861dc0 --reachable` (Wang a1e0a916 or later). Then add:

```toml
adapter = { git_package = { origin = "https://github.com/neko233-com/wang-clickhouse", branch = "main", subdir = "https" } }
clickhouse = { git = "https://github.com/neko233-com/wang-clickhouse", branch = "main" }
```

`wang get . --install adapter --commit <reviewed exact ClickHouse commit> --reachable` installs exact independently named source. Four-row application v3 lock, two immutable snapshots; root and child same source. Explicit historical acquisition proves ancestor within depth 512, not byte quota; ordinary check/build remain offline. Never silently advance pins or bypass source/branch checks.

`./scripts/RunNativeGate.sh <reviewed exact public ClickHouse commit>` verifies the actual lock, compiles trusted native TLS archive offline and ordinary project client, generates throwaway certificates, runs independent synthetic Go TLS1.3 loopback fixture in cached Kiri Linux x64 network-none, 1 CPU/256 MiB, and only removes owned scratch. No external database, real credentials or data.

Strict source/actual fixture consumer check passed against exact installed HTTP/HTTPS and current root ClickHouse snapshot (11 modules, 335 functions, 48 structs). Native acceptance remains pending the exact public four-row cold-cache application gate.
