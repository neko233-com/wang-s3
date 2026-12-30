# wang-s3-https (optional native TLS child)

English | [简体中文](README-CN.md) | [API (EN)](docs/api/en/index.html) | [API (中文)](docs/api/zh-CN/index.html)

Native Linux x64 musl optional verified TLS1.3 transport for root S3 signed
requests. Ordinary wang-s3 remains TLS-free and its plaintext helper stays
diagnostic loopback-only. Root pure signer and range validation are shared,
without body reallocation. This is an actual verified native HTTPS wire
path against a synthetic independent peer, **not real AWS S3 integration**.

`FetchVerified(method,host,endpoint,trustedName,caDer,path,query,headers,body,
accessKey,secretKey,sessionToken,region,timestamp,timeoutMs,maxResponseBytes)`
signs the exact raw path/query/body using root S3. Caller independently
supplies trusted HTTPS server name and numeric IPv4:port endpoint (same
port), exact signed HTTP Host, one trusted DER root CA, region and timestamp.
No DNS or automatic credential lookup. Generic GET/HEAD/PUT/DELETE only; POST stays refused there.
Only explicit typed multipart initiation/complete uses POST. Use explicitly authorized trusted
deployment credentials only if actual service acceptance has been established;
tests use synthetic credentials, never log signed headers/token/key.
The underlying HTTP HTTPS adapter verifies TLS1.3 peer name/SAN/CA and
HTTP/1.1 ALPN **before sending any signed application data**. No fallback,
redirect, retry, trust bypass, credential replay, real-cloud claim. Trust/
admission/dial failure means known nondispatch; attempted I/O/framing failure
unknown; never replay writes automatically.

`ReadRangeVerified(...,start,count,expectedETag,...)` uses the same root
`PrepareRange`/ `ValidateRangeResponse` exact 1MiB window, signed If-Match
after first zero offset, exact 206/Content-Range/body size and one strong
quoted ETag. ETag is representation identity, not checksum. No whole-object
allocation, file persistence or resume policy. Shared bounds root signature
single-payload≤896KiB, response wire≤4MiB, whole TLS deadline1..60000ms.
No large real asset test, multipart or AWS list/XML yet.

## Exact source and native opt-in

Consumer declares exact public named refs together (both root/child pairs
must share each respective immutable source):

```toml
S3 = { git = "https://github.com/neko233-com/wang-s3", branch = "main" }
S3Https = { git_package = { origin = "https://github.com/neko233-com/wang-s3", branch = "main", subdir = "https" } }
WangHttp = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
WangHttps = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
```

Install with `wang get . --install S3Https --commit <reviewed same-source S3 SHA>
--install WangHttps --commit ec19cda03c975cf88c085ef19447426253bcdcb7 --reachable`.
The root S3 declaring lock requires that exact HTTP source. Child deliberately
does not commit a self-referential future root lock. Do not implicitly change
pins or install incompatible HTTP child source. Only explicit native
x86_64-unknown-linux-musl with trusted exact static TLS archive and unwind.
VM/WBC/other native targets unsupported. No system CA bundle, DNS, HTTP2/3,
credential provider or real AWS service verification.

Replay local gate: set absolute reviewed `WANG_GATE_COMPILER`,
`WANG_TLS_STATIC_ARCHIVE`, `WANG_TLS_UNWIND_ARCHIVE`; invoke
`https/scripts/RunNativeGate.sh <reviewed S3 SHA>`. Uses isolated source cache,
no framework/TLS archive rebuild, independent Go stdlib peer, ephemeral CA,
Kiri cached ubuntu Linux x64 network-none, 256MiB/one CPU, no host port.
No large download or credentials; cleanup only owned scratch.

## Actual receipt

Exact Wang1.0.10 compiler `b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed`,
trusted TLS archive `9bda5bfc1e5182466f9e6c549024d1f9ea379581528a81cf1ae3f8aca7ab0292`,
unwind `18ad5e6b1b383da0f07b64e94f68f20021412490d38835e99268569a03c7f449`,
static Linux x64 client ELF `4b0503c7285485a1320c4204e452a6497403d61da611c32171e6c0e5871885d6`.
Strict consumer (12 modules,391 functions,58 structs); actual Kiri independent
TLS1.3 peer9/9: verified SNI/ALPN and exact binary PUT/query SigV4,
1TiB logical range with 4-byte payload, wrong CA, wrong name/SAN, mismatched
URL name predispatch no socket, 302 no replay, wrong ETag, duplicate ETag,
truncated body. Trust failures do not exchange HTTP application bytes.
Exact reviewed HTTP archive and production S3 root/child source snapshot in
owned temporary local path graph for native proof; 19MiB scratch removed,
Kiri container auto-removed. No real S3/AWS, remote credential use, macOS
or Windows native TLS acceptance. Root VM/native targeted5/5 and all seven
loopback scenarios each rerun with shared range refactor. Child compiler API
4 declarations/2 reviewed supported-facing/2 structural, both anchors and
deterministic generation Check, root33/11/22.

Actual public cold same-snapshot graph: S3 root and HTTPS child both
`85b407550cf79dc74e37c99f8f498698cced2af9`, HTTP root and HTTPS child both
`10438542735efc1cada32c6839fe6da36e35032d`. All four v3 rows acquired in
an owned isolated public cache with one exact named request per origin.
Strict installed consumer12 modules/391 functions/58 structs ownership
passed, v3 lock SHA256
`423acefdf33a5812a2cfdecdda259f58316a343d0042a0b5d57d21110265e5f3`
byte-identical. Locked child source-provenance projection exactly matches
the four entries from direct verified source (2 reviewed,2 structural),
both anchors and byte-identical Check; provenance inventory
`bed7cbb4f7b19121035b7cc751eca366780b4689736de1ba29ce325476d7971c`.
Same exact frozen compiler; no new native runtime execution or archive
build, no user cache mutation. Owned cold source/cache removed.

`ListObjectsVerified` now shares exact root page signing, media/status/XML
validation and opaque token scope; same trusted endpoint/name/DER CA, no
automatic pagination/replay. Actual Linux x64 synthetic TLS1.3/HMAC independent
Go peer: first+second pages, bucket mismatch, 200 Error XML, redirect, wrong
CA/name (no HTTP), authority mismatch (no TCP) and truncation **9/9**.
Strict12 modules/408 functions/64 structs; exact compiler b0f1664 and archive
9bda5bfc as above; ELF SHA256
`c73b603fed1980996f50ac9dccc7394c5cd87f86a2fca6d57c91194bc4263cb3`.
20MiB owned scratch cleaned. Scope is synthetic server, not live AWS.
Targeted replay via `WANG_S3_CASES=list_first,list_second,list_wrong_scope,list_xml_error,list_redirect,list_wrong_ca,list_wrong_name,list_scope,list_truncate` and existing gate.

### Typed small multipart lifecycle

`InitiateMultipartVerified`, `UploadMultipartFinalVerified`,
`CompleteMultipartVerified`, `AbortMultipartVerified`: only explicit nonempty
one-final-part ≤896KiB, independent verified TLS trust, no generic POST, no
automatic retry or implicit abort. Unknown preserves upload ID when known,
blocks replay. Actual independent Linux x64 native TLS1.3/HMAC **11/11**:
complete, abort, large refusal before TCP, initiation Error, duplicate ETag,
HTTP200 completion Error, redirect, truncate, wrong trust/name without HTTP,
authority mismatch before TCP. Four actual bytes. Strict12/450/70, exact
compiler b0f1664 and archive9bda5bfc; ELF SHA256
`3d7208c0589eac4f0302e0f6b2b2013a50f292980cf917b20ad5a9804a3d8c8c`.
20MiB owned scratch cleaned. Repeat exact public cold gate with
`WANG_S3_NATIVE_PROFILE=multipart` and `scripts/RunNativeGate.sh <pin>`.
That small-only historical gate did not prove normal ≥5MiB non-final
stream, durable recovery or cleanup of concurrent remote parts.

Exact public source `ee52473d8e914b2de4e7d5fad4866f4f7e8b0712` cold root+
HTTPS and HTTP1043854 root+HTTPS installed in fresh own cache (four v3 rows).
Strict11 modules/365 functions/61 structs, VM no-network small-upload
preflight refusal passed; lock byte-identical SHA256
`46e89eb2d9070a816f66bdc21f45bd9fd3f88201b7c474f14d67ae23dc38db39`.
Installed child source-provenance API 9/7 reviewed matched direct entries
and deterministic anchors; inventory SHA256
`80b5d4efce177a85557d7dc76287d96c33e8b9728de1c6ba511898ba0695bb65`.
1.4MiB owned cold scratch removed. Actual TLS11/11 remains separate exact
source gate; this did not repeat native build.

## Held-file multipart stream (current)

Exact HTTP root+HTTPS source `ec19cda03c975cf88c085ef19447426253bcdcb7`
adds the independently verified fixed-length PUT writer. Use
`PlanMultipart`, `OpenMultipartSource(path,plan)`, `InitiateMultipartVerified`,
then each explicit `UploadMultipartPartVerified(...,state,source,...)` and
`CompleteMultipartVerified` (or explicit `AbortMultipartVerified`). Always
`source.Close()` when done, including an independent failure; do not leave
a live source open. Normal non-final ≥5MiB and final any positive length;
logical limits 10,000 parts ×5GiB. Actual transport uses 64KiB raw held range
windows, one signed chained frame at a time, exact fixed encoded length,
sequential receipt and per-part deadline up to60s. No whole-file buffer, no
prehash/reopen, no retries/redirect. A size check before and between windows
and before terminal is **not** an immutable snapshot: same-size in-place
rewrite cannot be detected; caller owns content version/exclusive policy.
Any post-head partial/error leaves known upload ID in Unknown, blocks replay
or abort by that state until independent reconciliation. Successful ETag
is not a digest; no real AWS, durable checkpoint or concurrent remote cleanup.

Actual Wang1.0.10 compiler SHA256
`2dcb5f22773f6d4a134db167619eaa9b3b5f58f4fabc22b122f50b03136f3882`,
strict consumer12 modules/482 functions/75 structs; native Linux x64 Kiri
TLS1.3 independent Go peer **9/9**: 5MiB non-final + 4-byte final complete
with all chunk signatures/encoded lengths/ordered ETags verified, small
stream, explicit abort, source size mismatch, predispatch size change,
mid-stream truncation (no terminal, Unknown), duplicate ETag, bad CA (no
HTTP), wrong scope (no upload). Sparse source generated only in disposable
guest (5MiB+4 logical, four-byte tail), no giant disk fixture. Actual transfer
5MiB+4, bounded64KiB windows; 20MiB owned cross-link scratch and guest
fixture roots cleaned. Static ELF SHA256
`1e10a5bbb3fa5c76f1f633ed9e4fbf6613e9726e06f9b48f6b66fbcf0b07e7fd`;
TLS archive SHA256 `9bda5bfc1e5182466f9e6c549024d1f9ea379581528a81cf1ae3f8aca7ab0292`.
Private source handle external direct/reflection/construct refusal and
reflection listing omission passed. Affected pure multipart VM/native3/3.
Replay gate `WANG_S3_NATIVE_PROFILE=stream ./scripts/RunNativeGate.sh <pin>`
uses explicit current HTTP pin and trusted prebuilt native archives.

Exact public streaming source `ee0843d3d3a5611a3792752276232f3e6ba06da3`
and HTTP `ec19cda03c975cf88c085ef19447426253bcdcb7` root+HTTPS cold installed
four v3 rows, strict12/482/75, actual VM no-network missing-source and invalid
transport preflight. Lock unchanged SHA256
`ca082216f73545c5d8c29b5b3940485448320063733a13a26b1c79eb5abb8dca`.
Installed S3 child API14/12 matches direct and deterministic EN/ZH Check;
provenance SHA256 `9a218cc40d4cd8977e293ef5f00a2e3be6e558a950bc83a5043088ab15890ca5`.
HTTP child20/10 likewise matched. 1.6MiB owned scratch removed; actual
streaming native9/9 remains separate source proof, no repeat native build.

## Verified resumable download windows

`ReadDownloadWindowVerified(endpoint,trustedName,caDer,cursor,...)` performs
one signed HTTPS range with exact cursor host/path/ETag and independent
trusted endpoint/name/CA. Caller separately `ProposeDownloadWindow`,
`PublishDownloadSegment` / explicit exact reconciliation and
`PublishDownloadCheckpoint` / explicit exact reconciliation. No auto
advance, retry, overwriting, scan or whole-file assembly. Checkpoint
digest must be independently trusted, not a signature or history audit;
separate publications not an atomic pair or power-loss guarantee.
Actual native Linux x64 Kiri TLS1.3 independent HMAC **7/7**: two real
4+3-byte windows persisted and restored/reconciled, 1TiB logical offset
three actual bytes (external trusted synthetic prior receipt, no preceding
file/history), changed ETag/total with no files, occupied wrong bytes
unchanged, wrong CA no HTTP, wrong scope no TCP. Exact compiler2dcb5f and
archive9bda5bfc; strict12 modules/522 functions/81 structs, ELF SHA256
`4be3ec5b6eece7b9e93d81240fe18bd0081ee92840f37b7b5a291e51da86daea`.
20MiB owned cross-link scratch and tiny guest files removed.
`WANG_S3_NATIVE_PROFILE=download ./scripts/RunNativeGate.sh <pin>` actual
scoped native gate, no giant disk or cloud credentials.

Exact current download source `517078f74860ebd267782fb01b676279792a8d9a`
root+HTTPS and HTTP `ec19cda03c975cf88c085ef19447426253bcdcb7` root+HTTPS
cold v3 four rows, strict12/522/81, actual VM no-network range preflight.
Lock unchanged SHA256
`6c355d92ece65e63e8b446c221bd233f2a7471a70d4e2177b62f8c26ec30e533`.
Installed child API15/13 matches direct deterministic EN/ZH, provenance
SHA256 `d1322337c2240322c4886d0fcae16546e529c8c2e657bafa1a7172ad20789c62`.
1.9MiB owned cold scratch removed, native7/7 remains separate actual proof.

- `AppendDownloadAssemblyVerified(endpoint,trustedName,caDer,assembly,accessKey,secretKey,sessionToken,region,timestamp,timeoutMs)`: explicit one signed verified next range into anonymous held destination, no auto loop/replay or credential retention. Bad range/identity/trust consumes assembly; closed/complete causes no dial. Caller chooses plan and explicit Finish(expectedChain) or Abort. Independent synthetic TLS1.3 SigV4 peer computed exact final chain externally, actual10/10: two windows4+3 bytes, wrong initial/second ETag/total/trust/scope, occupied/race/wrong chain/early, no file before exact complete and no retry. Kiri Docker28.0.0 server AArch64, amd64 target ELF75b8efdd6c65238b8ae60324f2ab63948d11ae234fbc6483b80bf1449cebe130, ordinary UID65534 CapEff0, disposable8MiB tmpfs, durable=false. Strict12/540/83, compiler c2c478f3 (Wang511243f6). Requires opt-in reviewed TLS archive, no real AWS, physical x64 throughput or crash resume. `WANG_S3_NATIVE_PROFILE=assembly scripts/RunNativeGate.sh <exact-public-pin>`.
- 显式独立验证下一签名范围，不自动循环或重放，错误消耗组装；最终发布由调用方 Finish。独立签名TLS合成10/10，4+3字节、外部计算链精确匹配；AArch64宿主 amd64目标执行，不是物理 x64 吞吐，无真实AWS。

Exact fresh v3 cold consumer S3 root+HTTPS ea3e23f62935bc6345b2894054b0919e8fc38d1f, HTTP root+HTTPS ec19cda03c975cf88c085ef19447426253bcdcb7 unchanged. Strict12/540/83, Mac VM no-network Unsupported assembly and closed-step refusal; lock unchanged SHA256 6e366b792175ea0d43f61e6aedf9cdd75b3f00dcd29cbab6f15c4e7d90428997. Installed child API16/14 exact direct entries deterministic EN/ZH Check, provenance inventory f98732d04d60798d68d4d5fad0228c0c64148247c584818cb22ddacc6aed10d6. Cold cache2.0MiB cleaned; actual amd64 target native10/10 separately, not live AWS.

### Stock official provider acceptance driver

The fixture defaults to explicit `CWANG=0`, rejects even empty external TLS
archive variables, acquires the reviewed source lock separately, and builds
with a PATH containing only approved Git (allowed for package custody), clean
HOME and only the isolated package cache; no C/compiler/download tool on PATH. The actual
Wang child receives only CWANG=0 and empty PATH. No fallback, retry or
archive build is performed; a missing stock provider is a failed/unavailable
acceptance gate, not a reason to switch mode. `CWANG=1` plus explicitly
reviewed archive paths selects historical transitional compatibility only.
Default independent acceptance uses an explicitly reviewed prebuilt Linux
amd64 peer (`WANG_GATE_PEER` absolute path and `WANG_GATE_PEER_SHA256`); if
missing, the optional fixture reports unavailable, never silently compiles.
A maintainer may explicitly select `WANG_GATE_PREPARE_PEER=1` for a separate
synthetic peer preparation run (no Go dependency downloads). Go/openssl/Docker
are independent test-driver tools, not Wang application build/runtime
dependencies; no live cluster.
Historical external-provider results are not stock0 proof; see exact compiler-owned receipt below.

## Actual compiler-owned stock0 receipt

Exact reviewed package graph: `8a04065654733a0998493e52c8a1a11578dcf7b3` root and HTTPS child,
HTTP root/HTTPS child `ec19cda03c975cf88c085ef19447426253bcdcb7`, four v3 rows verified.
Compiler Wang 1.0.10 SHA256 `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6` from public core
`8b3b314023df0a2fff2bd960edaa42ee7736539c`. Fresh isolated source acquisition,
then strict check (12/540/83 modules/functions/structs), clean HOME, Git-only
PATH for exact source custody, no external TLS archive, external C compiler
or SDK. Lock and compiler hashes unchanged. Actual static Linux amd64 target ELF
`ac5c3965602bc45d14b0f3f6bedf0c9df2b8dd880f2059213927f029b248c728`; independent offline Go maintainer peer `a892220a3e28339756243461f90e112a19d79fdc2a13f84f1e5dfc5461fde11d`.
**10/10 signed TLS ranged assembly, unprivileged UID65534, exact held publication plus wrong ETag/total/chain/CA/scope, occupied/race/early refusals.** Cached amd64 guest on physical AArch64 Kiri, 1 CPU/256 MiB,
network none; synthetic scratch and container removed.
No physical x64 throughput, live cluster, cloud credentials, other targets
or VM/WBC TLS claim. Reproduce using reviewed absolute compiler and
`CWANG=0 WANG_GATE_PREPARE_PEER=1 WANG_S3_NATIVE_PROFILE=assembly bash scripts/RunNativeGate.sh 8a04065654733a0998493e52c8a1a11578dcf7b3`
from this HTTPS child; independent test tools only, no application dependency.

## Canonical migration receipt

Current source requires PascalCase aliases `S3`, `S3Https`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 17/17 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/553/83 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.

## Exact canonical installed receipt

Current immutable public source 4572f33d5fe6f4fad593910fdc8759646bed71f9, exact application v3 lock 4a926895cbd92e22ff453f4b527a2cd0adce5a8ebf19c4a3703b42796d48a31a unchanged, strict retirement19f2689 CWANG=0 Git-only PATH with network denied after acquisition: ok: 12 module(s), 554 function(s), 83 struct(s); ownership: ok (single-owner model). No actual live service/new native claim.
Locked direct package API regenerated: {"curated": 14, "entries": 16, "omittedGlobalDeclarations": 0, "structuralOnly": 2}.
