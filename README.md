# wang-s3

English | [简体中文](README-CN.md) | [API (EN)](docs/api/en/index.html) | [API (中文)](docs/api/zh-CN/index.html)

Bounded S3-compatible request signing and explicit loopback object tooling in
Wang. Current root provides SigV4, explicit bounded pages/ranges and pure multipart
planning; the optional verified Linux x64 HTTPS child has actual held-file
streaming multipart proof. **Not a live/production AWS S3 sign-off**.
No AWS account, real credentials, cloud storage or external service is used.

## API

`Sign(method,host,path,query,headers,body,accessKey,secretKey,sessionToken,region,timestamp)`
produces the exact encoded target and signed headers. The caller supplies a
lowercase trusted HTTP host (including its explicit port if used), a raw
slash-leading UTF-8 path (encoded once, never normalized), separate raw
query parameters via `Query(name,value)`, fresh UTC SigV4 timestamp and
explicit credential scope. The signer supports GET, HEAD, PUT, POST, DELETE,
SHA256 full signed payload and optional session token; no presigning, SigV4a,
unsigned payload, automatic credential lookup, automatic clock or key renewal.
The time string validates shape and basic bounds, not UTC freshness or full
calendar correctness. Credentials and Authorization headers are sensitive;
never print signed headers or secret keys. This pure signer does not perform
network I/O or establish endpoint trust.

`FetchLocal(...)` deliberately only dials canonical IPv4 loopback
`127.0.0.1:port`, over **plaintext diagnostic HTTP**. Use only disposable
synthetic/mock credentials; never AWS or production keys. GET/HEAD/PUT/DELETE
only, no redirects or retry, exact host and body signing. POST is deliberately
refused by transport pending multipart completion/error semantics. It returns
status, ETag, raw bytes and explicit unknown outcome on attempted transport
failure; inspect Ok and never automatically replay a write. Non-2xx returns
no body, so this is not a full S3 XML API/error parser. Dot path segments
are refused by transport to prevent URI normalization ambiguity.

`ReadRangeLocal(...,start,count,expectedETag,...)` reads one bounded
representation window, not the whole object. Count 1..1MiB; offsets and total
sizes signed 64-bit, range end checked before arithmetic. Require exact
206, single strong quoted ETag, exact Content-Range start/end/total, actual
body length and requested count; only a short final window may end early.
After an initial window (`start=0`), preserve the returned ETag and supply it
via signed If-Match for every subsequent window. ETag is representation
identity, **not a checksum**. Caller owns persistence, resume/checkpoint and
whole-object validation, no writes or background download by this library.
A 1TiB logical offset was tested with only four real payload bytes.

Limits: path ≤2048 UTF-8 bytes, ≤32 query pairs and ≤32 extra headers, encoded
query ≤2048 characters, target URL ≤4096, signed header text ≤16KiB,
single signed request payload ≤896KiB, bounded response wire ≤4MiB,
1..60000ms timeout. Header names are case-insensitive, whitespace normalized,
reserved signing fields cannot be injected and duplicates reject. Query pairs
are separately encoded and sorted by name then value, including repeated
names. Public signing output is sensitive by design; do not serialize/log it.

Reference: [AWS S3 SigV4 single-chunk header authentication](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sig-v4-header-based-auth.html).

## Install and verify

Named public package dependency (review an exact commit and lock):

```toml
S3 = { git = "https://github.com/neko233-com/wang-s3", branch = "main" }
WangHttp = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
```

Root HTTP pin `ec19cda03c975cf88c085ef19447426253bcdcb7` is required by
the declaring lock. On a fresh checkout, explicit install the exact HTTP
dependency in the lock-owning project if the shared cache lacks it:
`wang get . --install WangHttp --commit ec19cda03c975cf88c085ef19447426253bcdcb7 --reachable`.
Install a reviewed S3 root and declaring HTTP pin together in a fresh consumer.
Do not silently upgrade either or use an arbitrary cache directory.

```sh
wang check .
wang test tests/Signature.test.wang --strict -j 1
wang test tests/Signature.test.wang --strict --native -j 1
WANG_GATE_COMPILER=wang python3 -B integration/RunLocalPeer.py
```

First stage verified with exact Wang1.0.10 macOS arm64 compiler SHA256
`b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed`.
Strict package ownership, four pure cases each VM/native (two official
AWS signatures, encoded raw path/query/session token, malformed input),
independent Python stdlib peer seven real scenarios each VM/native (binary
PUT, 1TiB logical range, wrong range, wrong ETag, 302/no redirect,
truncation, duplicate ETag rejection). Peer verifies exact signed wire with
independent HMAC-SHA256, fresh local port, no retry. Reviewed HTTP source
archive used for fixture. Fresh isolated explicit cold install of exact
public HTTP dependency also passed strict package and four VM tests with
byte-identical v3 lock SHA256
`5a1f8cf19588232620af39f7c1fbd9fd2db5fe508ff7a5c5579046fb73564bd2`.
Ordinary cold get without installed cache was refused, as intended.
All owned test/cache/build scratch removed. No live S3, native TLS, Windows/
Linux native execution, multipart, ListObjectsV2 XML or throughput claims.

Generate the deterministic bilingual API inventory using the
[Wang external API tool](https://github.com/neko233-com/wang-mig/blob/main/docs/api/external.md):
point its `--project` to the checked S3 root with reviewed exact HTTP cache,
`--metadata` to `docs/Metadata.json`, `--profile wang-s3-api`; run again
with `--check`. Generated local JSON/HTML is included under docs/api.

Generated bilingual API: actual checked entry inventory 28 declarations,
8 individually reviewed bilingual public contracts, 20 structural-only
implementation declarations and three global initializers omitted. Both
28-anchor pages, JSON and deterministic byte-identical Check passed with
the compiler above; no secret/global initializers or absolute paths exported.
Reproduce using `python3 -B tools/GenerateApi.py --wang-root ../wang --wang <compiler>`,
then add `--check` using the reviewed exact source/cache.

## Optional verified HTTPS child

See [wang-s3-https](https/README.md) for explicit native Linux x64 TLS1.3
transport. Parent/child same-source lock and exact HTTP root+child;
no DNS, insecure fallback, automatic redirect/replay or real AWS
acceptance. Shared root PrepareRange/ValidateRangeResponse provide the
same range metadata policy without copying body; validated status/header
map must originate from a complete already-checked HTTP response.
Actual synthetic native Kiri9/9, root VM/native5/5 and local7/7 each.

### Explicit ListObjectsV2 page

`ListSpec` binds bucket/prefix/delimiter, 1–256 entries and caller-owned opaque
continuation. `PrepareListObjects` signs one raw token exactly once.
`ListObjectsLocal` only admits synthetic loopback; `DecodeListObjects` /
`ValidateListResponse` pure page decoding accepts a constrained general-purpose
S3 XML schema (256KiB body, five predefined XML entities, no DTD, external
entities, CDATA, arbitrary attributes, Owner/RestoreStatus extensions or partial
results). Optional known checksum metadata in Contents is admitted and discarded
as described in the scoped receipt below. URL decode keys/prefix/delimiter once, never the continuation token.
Exact bucket, echo, count, media, token progression, duplicate and 64-bit size
checks. No automatic pagination/snapshot, no live AWS, directory buckets or
remote plaintext. Signed target limit may further restrict token/prefix length.
Official protocol: https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectsV2.html
Actual Wang 1.0.10 frozen b0f1664 strict8/306/54; VM/native pure 3/3 each and
independent HMAC HTTP page/continuation/error/scope/media/redirect/truncate
8/8 each; 1TiB logical metadata only, bounded synthetic XML.

Optional `S3Https.ListObjectsVerified` has separate actual Linux x64 native
TLS1.3 page gate9/9; see [HTTPS receipt](https/README.md). Root list proof
remains unchanged.

### Pure explicit multipart planning

`PlanMultipart`/`MultipartWindow` check exact logical lengths (maximum
53,687,091,200,000 bytes = 10,000×5GiB, ~48.8TiB), non-final ≥5MiB,
not more than 10,000 parts. `DecodeMultipartInitiation`, `RecordMultipartPart`,
`PrepareMultipart{Initiation,FinalPart,Complete,Abort}` and decode/unknown
helpers are pure state/descriptor operations, not actual remote receipts.
Consecutive ordered parts, exact length/quoted ETag, caller-owned upload ID;
copy validates caller-provided state, no automatic retries. HTTP200 Error
or malformed completion is not success; Location ignored. Abort receipt
204 does not prove concurrent remote parts were removed. Unknown blocks
more operations until caller reconciliation. Current HTTP payload cap permits
only ≤896KiB final part; ordinary multi-part streaming and actual mutation transport were outside
that pure-planning stage (see current HTTPS gate below). Pure VM/native3/3,
48.8TiB logical-only geometry and four-byte payload; strict8/330/59.
Official limits: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html

Actual typed synthetic local lifecycle: `InitiateMultipartLocal`,
`UploadMultipartFinalLocal`, `CompleteMultipartLocal`, `AbortMultipartLocal`.
Only nonempty one-part ≤896KiB plan admitted (larger refused before TCP),
POST is not enabled on generic FetchLocal. Caller explicitly decides each
mutation; response media, ID, ETag and body exact. Unknown outcome on
postdispatch malformed/status/truncation retains known upload ID and blocks
replay/abort; no automatic reconciliation, no live service. Strict8/343/60;
actual independent HMAC TCP 8/8 VM/native each, four-byte payload, explicit
abort, denied large initiation, invalid initiation, duplicate ETag and
completion HTTP200 Error/redirect/truncate.

Verified native HTTPS small multipart lifecycle actual Linux x64 TLS1.3
11/11; [scoped receipt](https/README.md). At that small-only proof, normal large streaming was pending.

### Pure AWS SigV4 streaming signer

`PrepareChunkedPut` / `PrepareChunkedMultipartPart`, `ChunkedWireLength`,
owner `ChunkSigner.Next` and copied `Head()` produce official aws-chunked
seed and chained per-window signatures, fixed 64KiB decoded windows, exact
int64 wire Content-Length, signed terminal zero frame, no full-part buffer
or two-pass hash. 1 byte–5GiB per logical part; order/size strict, no
post-terminal reuse. Secret-derived key and chain fields explicit module
private, readonly geometry and independent head map. Treat signer and
headers as sensitive; clearing key reference does not securely erase memory.
Actual Wang1.0.10 compiler SHA256
`2dcb5f22773f6d4a134db167619eaa9b3b5f58f4fabc22b122f50b03136f3882`
(strict8/355/62); official seed/three-chunk vectors incl exact 66,824 wire
bytes VM/native3/3 each, affected prior signature fixtures5/5 each. External
direct read, reflective set and reflective construction rejected, reflection
field list omits key. The pure signer stage preceded actual native HTTP
fixed-length held streaming (current implementation below). Requires compiler with explicit private
field support (older 1.0.10 snapshot not sufficient).
Reference: https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-streaming.html

Current verified HTTPS multipart supports normal held-file streaming with
exact official SigV4 64KiB chunks, sequential part lifecycle, one explicit
source handle, no full-buffer or retry. Actual Linux x64 synthetic 9/9,
5MiB non-final + 4-byte final and exact complete; source size changed before
and during transfer proves refusal/unknown. See [exact receipt](https/README.md).
Root HTTP lock upgraded by exact compiler to ec19cda, SHA256
`916a2d0da77ef27797aecdb06e2fdc415826ef43fd9501d758cb379fc18e8cb0`.
Root local plaintext stays one small final-part-only diagnostic.

### Explicit resumable download segments

`PlanDownload` binds caller-trusted exact host/raw path/strong ETag/total/
window (nonempty object, ≤1MiB), `BeginDownload` creates offset0. Explicit
`ReadDownloadWindowLocal` (synthetic loopback only) or trusted `RangeResult`,
`ProposeDownloadWindow` validates exact total/ETag/end/length and SHA256
chain. Proposal exposes no advanced cursor; its text/digest are pure
candidates for an independent trusted sink. `PublishDownloadSegment` writes
one exact new file in caller-owned canonical relative directory; existing
entries are never overwritten or automatically accepted. `ReconcileDownloadSegment`
re-reads only exact held regular file length/SHA. Then independent
`PublishDownloadCheckpoint` rereads the segment and writes immutable
identity+offset+chain checkpoint; `ReconcileDownloadCheckpoint` only accepts
exact current segment/text. No directory scan or hidden deletion, no two-file
transaction, power-loss guarantee or whole-file assembly. Keep prior trusted
checkpoint until next success; restore needs independently trusted digest
(no authentication if both text and expected digest are tampered). Snapshot
content and directory trust caller-owned; same-size concurrent writes not
atomically prevented. For TB-scale final file use future held writer, not
millions of tiny segments by default. Actual strict9/482/78, pure VM/native2/2
(two windows, tamper, 1TiB logical high offset) and native+VM owned storage
fixture no-overwrite, occupied mismatch, crash reconciliation, invalid UTF8
checkpoint and segment tamper refusal, 20KiB scratch per lane cleaned.

Verified native HTTPS resumable windows now actual Linux x64 TLS1.3
7/7, including two tiny persisted/reconciled windows, logical high offset
and wrong ETag/total/occupied refusal; [receipt](https/README.md).

- Optional Linux x64 anonymous held direct assembly: `OpenDownloadAssembly(plan,destination)`, explicit `AppendRange(checkedRange)` or `AppendSegment(directory,checkedProposal)`, `Cursor()`, `Finish(expectedChain)` or `Abort()`. Existing private parent, exact ETag/size/window chain, <=1MiB windows, no whole-file allocation, no file visible until atomic exclusive publication. Caller must supply authentic checked range and trusted expected chain (not server checksum); saved segment reread via held size+SHA, mismatched window consumes writer. No overwrite/replay, no crash-resume for anonymous file (persisted segment/checkpoint path remains separate). Inspect Committed/VisibilityKnown/PathStable/Durable independently; tmpfs durable=false, never replay unknown/committed. Requires Wang511243f6 or later verified held-writer support; Mac/Win Unsupported. Actual unprivileged Linux amd64 ELF bace3841cb554155df589f161735f83e7587f9f58afa0b302b0ecdba6dd94dda on Kiri AArch64 Docker28.0.0 via amd64 target execution (not physical x64 throughput), UID65534 CapEff0, synthetic7B direct/saved chain exact, occupied/partial/stale/tamper unchanged, 1TiB logical open+abort no allocation. Fixture `integration/DownloadAssembly.wang`. No real AWS or giant data.
- 可选 Linux x64 匿名持有文件组装：显式范围或已校验分段，精确 ETag/长度/链；每窗口<=1MiB、不可见临时文件、不覆盖或重放，提交标记独立。匿名文件不支持崩溃恢复，既有持久化分段方案独立。普通UID实际7字节及1TiB逻辑打开/终止；AArch64宿主 amd64目标执行，非实体 x64 吞吐。

## Canonical migration receipt

Current source requires PascalCase aliases `S3`, `S3Https`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 17/17 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/553/83 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.

## Optional ListObjectsV2 checksum metadata

The existing strict XML dialect now admits the ten unique, documented
`ChecksumAlgorithm` array values and one optional `ChecksumType` leaf
(`COMPOSITE` or `FULL_OBJECT`) inside each `Contents`. Raw scalar text is
bounded to 16 bytes and at most 11 extra fields; duplicate/unknown/empty,
nested or attributed checksum fields fail closed. Optional fields are
recognized and discarded, not returned as digest values and never evidence
of object integrity. Existing ListedObject shape, ETag/identity, scope and
pagination are unchanged. Owner, RestoreStatus, directory buckets, arbitrary
extensions, and checksum-value verification remain separate. Reference:
https://docs.aws.amazon.com/AmazonS3/latest/API/API_Object.html

Actual official Wang 1.1.0 Linux x86_64 compiler SHA256
`63412b8b59ceaf38681620231b38f37ca93f5346ed38fa10aa49f06042dce6fc`,
CWANG=0, empty PATH, one worker, exact pinned WangHttp efa2511f6 (private
local-path staging, temporary manifest SHA256
`e08f79992bc678885a9a761d6e4b1c44ccfcfaca0d5ba962a6aeea269a1d1035`;
tracked v3 lock checked but not changed or installed). Strict ownership
516 functions/10 modules/zero diagnostics, Source/WBC/native each 2/2
new affected cases (six executions), four commands exit 0 with empty
stderr and owned scratch removed. Tiny synthetic XML only; no real S3
service, network/TLS, credentials, storage, throughput, earlier suite
rerun, installed consumer or other target qualification.
