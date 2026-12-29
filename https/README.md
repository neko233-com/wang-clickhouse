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

Strict source/actual fixture consumer check passed against exact installed HTTP/HTTPS and current root ClickHouse snapshot (11 modules, 335 functions, 48 structs). Native acceptance passed the exact public four-row cold-cache application gate below.

Actual cold external application gate: ClickHouse root/child `c3320a7e95637d08d339eada24901e4e242509f7`, HTTP/HTTPS `b1b89ca4fe805ac4a7ede1e0072dd90020861dc0` (two exact snapshots, four v3 lock rows). Empty isolated `WANG_HOME`, strict ordinary consumer check then offline static Linux x64 native build; independent Go TLS1.3 Kiri network-none 1 CPU/256 MiB all 15 synthetic modes passed: typed SQL/UTF-8 split chunk query and exact validated TSV insert, unexpected insert body, known exception header/marker, 500 and 302 without replay, wrong CA/name, invalid credentials/insecure origin/invalid table without dial, response cap, stall and unclean TLS truncation. Compiler SHA-256 `8035ccee28685720be34ce8556558af1bc9fa3349e831fb98bd34bcb1de90ba6`; static ELF SHA-256 `71570b690de2e60817cf2f3bcfbf0a469e5b99c5bd1f35336dcd3331c1db9321`; TLS archive SHA-256 `e382a3382710555b93ebabc4e015ab6e85c758250b09745ab71e021cf020a69e`. Owned 97 MiB archive build plus cold cache and disposable TLS credentials removed. No external database/credentials, real ClickHouse server behavior, all possible delayed errors, production or arbitrary platform proof.
