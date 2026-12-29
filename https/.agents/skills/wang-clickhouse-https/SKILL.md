---
name: wang-clickhouse-https
description: Use opt-in bounded native HTTPS ClickHouse typed queries and TSV inserts with explicit trust, no automatic dispatch retry.
---

- `wang-clickhouse-https`, entry `src/Lib.wang`. External exact HTTP/HTTPS `b1b89ca4fe805ac4a7ede1e0072dd90020861dc0`, own root/child same exact snapshot. Install external HTTPS first then adapter with explicit `--reachable` on authorized branch (depth 512 max); retain four-row v3 lock.
- `NewEndpoint`, `ExecuteQuery`, `InsertTsv`: independently configured HTTPS name, numeric dial endpoint and DER root; typed parameters keep values out of SQL body, validate identifiers/TSV via root. Supply Basic credentials explicitly; never log credentials, query URLs/SQL, results or raw failure details.
- Check `TransportOk`, `Ok`, `UnknownOutcome`; complete HTTP is not query execution proof. Fixed server result buffering/caps and known exception markers mitigate but do not detect every delayed ClickHouse error. No redirects, automatic retry/replay, plaintext fallback, arbitrary SQL authorization or durability guarantee.
- Native Linux x64 TLS1.3 verified, exact cold external source c3320a7e95637d08d339eada24901e4e242509f7, 15 synthetic modes; actual external DB, Windows/Mac/VM/WBC TLS and large streaming not claimed. Use strict ordinary application check and `./scripts/RunNativeGate.sh <reviewed exact public commit>` for isolated synthetic native proof. No GitHub Actions, real credentials or external database. Clean only owned scratch.
