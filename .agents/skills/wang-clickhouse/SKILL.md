---
name: wang-clickhouse
description: "Build bounded ClickHouse query/TSV telemetry requests and exact endpoint POST."
---

<!-- wang-library-agent-skill:v1 -->
# wang-clickhouse

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-clickhouse`, manifest version `0.1.0`, entry `src/Lib.wang`.
- Source revision: `f0347a1a1a95654cb14bef26b576c65e832660ea` (reviewed source, not a release tag).
- Catalog source evidence: `c3320a7e95637d08d339eada24901e4e242509f7` (historical proof may differ from the source revision).
- Declared dependency aliases: http. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/Lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `ClickHouse = { git = "https://github.com/neko233-com/wang-clickhouse", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import ClickHouse;`. Do not silently update an existing lock.

## Choose the API

`BuildRequest`, `NewTsvReader`, `EncodeTsvBatch`, `BuildTsvInsert`, `SendBounded`

- Build TSV batches under row/byte limits; call SendBounded only on independently trusted literal IPv4 endpoint, verify TransportOk/UnknownOutcome and inspect format.
- Use the separate https child (https/README.md and https/.agents/skills/wang-clickhouse-https/SKILL.md) for explicit Basic credentials over verified TLS1.3, exact endpoint/name/DER CA and bounded typed query or TSV insert; retain both same-source root/child pins and fixed external HTTP/HTTPS snapshot.

## Boundaries

- No auth in bounded plaintext transport, no redirects/retry/replay; 2xx does not prove absence of late DB exceptions, atomicity or real ClickHouse acceptance.
- Root plaintext SendBounded remains unauthenticated. Child Linux x64 native synthetic HTTPS only; known exception marker/header checks and buffering do not prove all delayed errors, no real server/large data streaming or SQL authorization.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/BoundedTransport.test.wang`, `tests/ClickHouse.test.wang`.
- Example from repo root: `wang test tests/BoundedTransport.test.wang --strict -j 1` and `wang test tests/BoundedTransport.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.

- Exact canonical current source f0347a1a1a95654cb14bef26b576c65e832660ea, HTTP efa2511; CWANG=0 strict retirement19f primary root 11/11 local VM actual and HTTPS local graph 10/327/54 ownership clean. Historical native/cloud/service proofs stay version-scoped.
