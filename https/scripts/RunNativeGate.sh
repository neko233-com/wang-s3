#!/usr/bin/env bash
# Exact public same-snapshot graph, existing reviewed native archive, no build
# of framework or TLS archive. Disposable credentials and local-only peer.
set -euo pipefail
umask 077
script_root="$(cd "$(dirname "$0")/.." && pwd)"
pin="${1:-}"
http_pin=ec19cda03c975cf88c085ef19447426253bcdcb7
[[ "$pin" =~ ^[0-9a-f]{40}$ ]] || { echo "usage: $0 <reviewed S3 full commit>"; exit 2; }
: "${WANG_GATE_COMPILER:?set reviewed compiler absolute path}"
: "${WANG_TLS_STATIC_ARCHIVE:?set exact trusted archive absolute path}"
: "${WANG_TLS_UNWIND_ARCHIVE:?set exact trusted libunwind absolute path}"
scratch=$(mktemp -d /tmp/wang-s3-https-gate.XXXXXX)
trap 'rm -rf -- "$scratch"' EXIT HUP INT TERM
mkdir "$scratch/app" "$scratch/run"
export WANG_HOME="$scratch/cache" GIT_TERMINAL_PROMPT=0
profile="${WANG_S3_NATIVE_PROFILE:-standard}"
case "$profile" in standard) fixture=NativeGate;; multipart) fixture=NativeMultipartGate;; stream) fixture=NativeStreamGate;; download) fixture=NativeDownloadGate;; assembly) fixture=NativeAssemblyGate;; *) echo "unsupported gate profile" >&2; exit 2;; esac
cp "$script_root/tests/$fixture.wang" "$scratch/app/Main.wang"
cat > "$scratch/app/wang.toml" <<'MANIFEST'
[package]
name = "wang-s3-https-gate"
version = "0.1.0"
entry = "Main.wang"
[dependencies]
s3 = { git = "https://github.com/neko233-com/wang-s3", branch = "main" }
s3_https = { git_package = { origin = "https://github.com/neko233-com/wang-s3", branch = "main", subdir = "https" } }
http = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
https = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
MANIFEST
python3 -B - "$WANG_GATE_COMPILER" "$scratch/app" "$pin" "$http_pin" <<'PY'
import os,signal,subprocess,sys,tomllib
compiler,app,pin,http_pin=sys.argv[1:]
p=subprocess.Popen([compiler,"get",app,"--install","s3_https","--commit",pin,"--install","https","--commit",http_pin,"--reachable"],start_new_session=True)
try: code=p.wait(timeout=60)
except subprocess.TimeoutExpired:
 os.killpg(p.pid,signal.SIGKILL);p.wait();raise SystemExit(124)
if code:raise SystemExit(code)
with open(app+"/wang.lock","rb") as f: lock=tomllib.load(f)
rows={r["name"]:r for r in lock["packages"]}
assert lock["version"]==3 and set(rows)=={"s3","s3_https","http","https"}
assert all(rows[k]["commit"]==pin for k in ("s3","s3_https"))
assert all(rows[k]["commit"]==http_pin for k in ("http","https"))
assert rows["s3_https"]["subdir"]=="https" and rows["https"]["subdir"]=="https"
PY
"$WANG_GATE_COMPILER" check "$scratch/app"
"$WANG_GATE_COMPILER" build-bin "$scratch/app" --backend native --no-plugins --target x86_64-unknown-linux-musl -o "$scratch/run/client"
file "$scratch/run/client/wang-s3-https-gate"
shasum -a256 "$WANG_GATE_COMPILER" "$WANG_TLS_STATIC_ARCHIVE" "$WANG_TLS_UNWIND_ARCHIVE" "$scratch/run/client/wang-s3-https-gate"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -o "$scratch/run/peer" "$script_root/tests/$fixture.go"
cd "$scratch/run"
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -sha256 -subj '/CN=Ephemeral S3 Gate CA' -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' -keyout ca.key -out ca.pem >/dev/null 2>&1
openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj '/CN=localhost' -keyout server.key -out server.csr >/dev/null 2>&1
printf 'basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=serverAuth\nsubjectAltName=DNS:localhost,IP:127.0.0.1\n' > server.ext
openssl x509 -req -in server.csr -CA ca.pem -CAkey ca.key -set_serial 1 -days 1 -sha256 -extfile server.ext -out server.pem >/dev/null 2>&1
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -sha256 -subj '/CN=Ephemeral Wrong CA' -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' -keyout wrong.key -out wrong.pem >/dev/null 2>&1
openssl x509 -in ca.pem -outform DER -out ca.der
openssl x509 -in wrong.pem -outform DER -out wrong.der
rm ca.key ca.pem wrong.key wrong.pem server.csr server.ext
[[ -z "$(docker --context kiri ps -q)" ]];sleep 2;[[ -z "$(docker --context kiri ps -q)" ]]
if [[ "$profile" == assembly ]]; then
 # Only disposable synthetic test key made guest-readable in private scratch.
 chmod 755 "$scratch/run" "$scratch/run/client" "$scratch/run/client/wang-s3-https-gate" "$scratch/run/peer"
 chmod 644 server.key server.pem ca.der wrong.der
 docker --context kiri run --rm --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 64 --user 65534:65534 --cap-drop ALL --security-opt no-new-privileges --tmpfs /fixture:rw,size=8m,mode=0700,uid=65534,gid=65534 --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /bench ubuntu:24.04 timeout -k 2s 10s /bench/peer /bench/client/wang-s3-https-gate
else
 docker --context kiri run --rm --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 128 -e WANG_S3_CASES="${WANG_S3_CASES:-}" --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /bench ubuntu:24.04 timeout -k 3s 35s /bench/peer /bench/client/wang-s3-https-gate
fi
