#!/usr/bin/env bash
# Offline native Linux x64 acceptance; ephemeral CA, no service/network dependency.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
package_root="$PWD"
pin="${1:-}"
if [[ ! "$pin" =~ ^[0-9a-f]{40}$ ]]; then echo "usage: $0 <reviewed exact public https package commit>" >&2; exit 2; fi
wangroot="$(cd "${WANG_ROOT:-../../wang}" && pwd)"
tlsdir="$wangroot/crates/wang-tls-runtime"
scratch=$(mktemp -d /tmp/wang-clickhouse-https.XXXXXX)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
cp -c "$wangroot/target/debug/wang" "$scratch/wang"
# Explicit cold package acquisition proof; do not mutate the shared cache.
export WANG_HOME="$scratch/home" GIT_ALLOW_PROTOCOL=https
shasum -a 256 "$scratch/wang"
mkdir "$scratch/app"
cp "$package_root/tests/NativeGate.wang" "$scratch/app/Main.wang"
cat > "$scratch/app/wang.toml" <<'MANIFEST'
[package]
name = "wang-clickhouse-https-gate"
version = "0.1.0"
entry = "Main.wang"
[dependencies]
https = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
MANIFEST
cd "$scratch/app"
# Explicitly provision the independent immutable HTTPS graph first.
http_pin="b1b89ca4fe805ac4a7ede1e0072dd90020861dc0"
"$scratch/wang" get . --install https --commit "$http_pin" --reachable
printf 'adapter = { git_package = { origin = "https://github.com/neko233-com/wang-clickhouse", branch = "main", subdir = "https" } }\nclickhouse = { git = "https://github.com/neko233-com/wang-clickhouse", branch = "main" }\n' >> wang.toml
"$scratch/wang" get . --install adapter --commit "$pin" --reachable
python3 -B -c 'import sys,tomllib; o=tomllib.load(open("wang.lock","rb")); rows={r["name"]:r for r in o["packages"]}; assert o["version"]==3 and set(rows)=={"clickhouse","adapter","http","https"} and rows["https"]["subdir"]==rows["adapter"]["subdir"]=="https" and all(rows[k]["commit"]==sys.argv[1] and rows[k]["git"]=="https://github.com/neko233-com/wang-clickhouse" for k in ["clickhouse","adapter"]) and all(rows[k]["commit"]==sys.argv[2] and rows[k]["git"]=="https://github.com/neko233-com/wang-http" for k in ["http","https"]); print("exact two-snapshot four-package application lock",sys.argv[1],sys.argv[2])' "$pin" "$http_pin"
export GIT_ALLOW_PROTOCOL=none
"$scratch/wang" check --ownership
CC_x86_64_unknown_linux_musl="$tlsdir/cc-musl" AR_x86_64_unknown_linux_musl="$tlsdir/ar-musl" \
 CARGO_TARGET_DIR="$scratch/target" cargo build --manifest-path "$tlsdir/Cargo.toml" --locked --offline --release --target x86_64-unknown-linux-musl -j2
export WANG_TLS_STATIC_ARCHIVE="$scratch/target/x86_64-unknown-linux-musl/release/libwang_tls_static_proof.a"
export WANG_TLS_UNWIND_ARCHIVE="$(rustc --print target-libdir --target x86_64-unknown-linux-musl)/self-contained/libunwind.a"
mkdir "$scratch/run"
"$scratch/wang" build-bin . --backend native --no-plugins --target x86_64-unknown-linux-musl -o "$scratch/run/client"
file "$scratch/run/client/wang-clickhouse-https-gate"
shasum -a 256 "$scratch/run/client/wang-clickhouse-https-gate" "$WANG_TLS_STATIC_ARCHIVE"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -o "$scratch/run/https-gate" "$package_root/tests/NativeGate.go"
cd "$scratch/run"
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -sha256 -subj '/CN=Ephemeral HTTPS Gate CA' \
 -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' -keyout ca.key -out ca.pem >/dev/null 2>&1
openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj '/CN=localhost' -keyout server.key -out server.csr >/dev/null 2>&1
printf 'basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=serverAuth\nsubjectAltName=DNS:localhost,IP:127.0.0.1\n' > server.ext
openssl x509 -req -in server.csr -CA ca.pem -CAkey ca.key -set_serial 1 -days 1 -sha256 -extfile server.ext -out server.pem >/dev/null 2>&1
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -sha256 -subj '/CN=Ephemeral Wrong CA' \
 -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' -keyout wrong.key -out wrong.pem >/dev/null 2>&1
openssl x509 -in ca.pem -outform DER -out ca.der
openssl x509 -in wrong.pem -outform DER -out wrong.der
rm ca.key ca.pem wrong.key wrong.pem server.csr server.ext
# The fixture controls only its private loopback listener/processes. No host port.
docker --context kiri run --rm --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 128 \
 --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /bench ubuntu:24.04 \
 timeout -k 3s 40s /bench/https-gate /bench/client/wang-clickhouse-https-gate
shasum -a 256 "$scratch/wang"
du -sh "$scratch/target"
