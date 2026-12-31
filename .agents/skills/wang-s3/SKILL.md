---
name: wang-s3
description: Bounded S3 SigV4 signing and diagnostic loopback-only object and range requests in Wang. Use when implementing or reviewing exact signed S3 wire requests; not a production remote client.
---

## Start

Read wang.toml, wang.lock, README.md and src/Lib.wang. Exact root dependency
wang-http ec19cda03c975cf88c085ef19447426253bcdcb7; no silent repin.
Canonical const/var, PascalCase, @Test and explicit import.

## Choose an operation

- Sign and Query: supply raw slash-leading UTF8 path, separate raw query
  pairs, trusted host, explicit UTC timestamp/region and credentials. Signed
  headers contain secrets or credential-derived data; never log them. Caller
  owns trust and freshness. No network or implicit credential lookup.
- FetchLocal: only explicit 127.0.0.1:port, plaintext synthetic fixtures,
  GET/HEAD/PUT/DELETE. No real keys, remote host, redirects or replay.
- ReadRangeLocal: exact 206, one strong quoted ETag, exact Content-Range and
  payload size, 1..1MiB window, signed If-Match after first zero-offset read.
  Caller owns durable output, identity and checksum; ETag not a checksum.
  No whole-file allocation or operation on user storage.
- Inspect result Ok/Error/UnknownOutcome. Unknown attempted dispatch requires
  reconciliation, never infer failure means safe replay.

## Verification

wang check .; wang test tests/Signature.test.wang --strict -j 1 and
--strict --native -j 1; WANG_GATE_COMPILER=wang python3 -B
integration/RunLocalPeer.py. Own bounded temporary paths and synthetic local
credentials only. 1TiB logical fixture reads four real bytes. Compiler and
exact previous receipts in README. No live cloud/remote/TLS/platform claim.
Use Wang external API tool, metadata docs/Metadata.json, profile wang-s3-api
and --check; unknown declarations stay structural only.
- Optional native verified TLS1.3 child at https/README.md, same source
  root/child and exact HTTP root/child; root remains diagnostic local only.
  Shared PrepareRange/ValidateRangeResponse validate exact range metadata
  and give no transport authentication or body ownership by themselves.

- ListObjectsLocal / PrepareListObjects / DecodeListObjects: one page,
  explicit ListSpec, max256 and 256KiB XML, exact echoes and opaque token
  (never URL-decode token). Do not auto-page, log tokens or claim snapshot.
  `wang test tests/ListObjects.test.wang --strict -j 1` plus `--native`;
  `WANG_GATE_COMPILER=wang python3 -B integration/RunListPeer.py`.
  Only synthetic loopback; HTTPS typed page gate is separate.
- `S3Https.ListObjectsVerified`: same bounded page and independent TLS
  trust; Linux x64 actual synthetic 9/9. No arbitrary external plaintext.
- Multipart pure plan/receipt helpers: `PlanMultipart`, `MultipartWindow`,
  `DecodeMultipartInitiation`, `RecordMultipartPart`, `PrepareMultipart...`,
  decode completion/abort and `MarkMultipartUnknown`. Pure helpers perform no network.
  Never fabricate part receipts or auto-replay ambiguous mutation. Long
  logical offsets only; `PrepareMultipartFinalPart` cap896KiB.
  `wang test tests/Multipart.test.wang --strict -j 1` plus `--native`.
- Local typed multipart actual four-byte lifecycle: only one final part
  ≤896KiB, no generic POST or remote credentials. Unknown preserves ID and
  blocks reuse; reconcile explicitly outside current API.
  `WANG_GATE_COMPILER=wang python3 -B integration/RunMultipartPeer.py`.
- Verified HTTPS typed small multipart four explicit calls, native synthetic
  11/11; `WANG_S3_NATIVE_PROFILE=multipart` exact public native gate. No
  generic POST, no automatic repeat, the small-only historical gate is now superseded by scoped native held streaming.
- `PrepareChunkedPut` / `PrepareChunkedMultipartPart`: pure official
  aws-chunked 64KiB signer, exact encoded int64 length, terminal zero.
  Requires compiler SHA2dcb5f22 or later verified explicit private fields.
  Treat owner/signed heads sensitive, never print. Pure signer itself performs no I/O. `wang test tests/ChunkedSigner.test.wang --strict -j1` plus `--native`;
  `WANG_GATE_COMPILER=wang python3 -B integration/CheckChunkPrivacy.py`.
- Current verified HTTPS `OpenMultipartSource`, `UploadMultipartPartVerified`
  and typed initiation/complete/abort support normal sequential parts; use
  same held source across all parts, explicitly Close. 64KiB signed windows,
  exact wire length, per-part deadline≤60s, no replay. Size check not content
  snapshot. Actual native Linux x64 synthetic9/9, 5MiB+4 transfer; no giant
  data or live credentials. `WANG_S3_NATIVE_PROFILE=stream` gate.
- Resumable download cursor: Plan/Begin/Next/Propose exact trusted
  ETag,total,offset and SHA. Publish one new segment (canonical relative
  caller-owned directory), explicit reconcile exact occupied content, then
  independent checkpoint publication/reconcile. Never overwrite or auto
  delete; prior checkpoint retained, expected digest independently trusted.
  No dual-file atomicity or giant assembly. `tests/DownloadCursor.test.wang`
  VM/native and `integration/RunDownloadStorage.py` owned tiny fixture.
- `S3Https.ReadDownloadWindowVerified`: explicit next trusted range, no
  disk/advance; use separate segment/checkpoint publications and explicit
  reconciliation. Actual Linux x64 synthetic7/7. `WANG_S3_NATIVE_PROFILE=download`.

- Optional Linux x64 anonymous held direct assembly: `OpenDownloadAssembly(plan,destination)`, explicit `AppendRange(checkedRange)` or `AppendSegment(directory,checkedProposal)`, `Cursor()`, `Finish(expectedChain)` or `Abort()`. Existing private parent, exact ETag/size/window chain, <=1MiB windows, no whole-file allocation, no file visible until atomic exclusive publication. Caller must supply authentic checked range and trusted expected chain (not server checksum); saved segment reread via held size+SHA, mismatched window consumes writer. No overwrite/replay, no crash-resume for anonymous file (persisted segment/checkpoint path remains separate). Inspect Committed/VisibilityKnown/PathStable/Durable independently; tmpfs durable=false, never replay unknown/committed. Requires Wang511243f6 or later verified held-writer support; Mac/Win Unsupported. Actual unprivileged Linux amd64 ELF bace3841cb554155df589f161735f83e7587f9f58afa0b302b0ecdba6dd94dda on Kiri AArch64 Docker28.0.0 via amd64 target execution (not physical x64 throughput), UID65534 CapEff0, synthetic7B direct/saved chain exact, occupied/partial/stale/tamper unchanged, 1TiB logical open+abort no allocation. Fixture `integration/DownloadAssembly.wang`. No real AWS or giant data.
- 可选 Linux x64 匿名持有文件组装：显式范围或已校验分段，精确 ETag/长度/链；每窗口<=1MiB、不可见临时文件、不覆盖或重放，提交标记独立。匿名文件不支持崩溃恢复，既有持久化分段方案独立。普通UID实际7字节及1TiB逻辑打开/终止；AArch64宿主 amd64目标执行，非实体 x64 吞吐。

<!-- wang-cwang-policy:v2 -->
## Native dependency policy

- Default validation and final acceptance for every official Wang library/feature, including optional TLS, H2, H3 and QUIC, require explicit `CWANG=0` with compiler-shipped verified target providers. No user-installed external archive, native library or C toolchain for official features. Prefer only affected VM/WBC or supported stock native tests.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected user-supplied foreign C ABI, dynamic library or external provider. Current official adapters that still need a separately supplied archive may have explicitly selected `CWANG=1` transitional compatibility receipts only; this is not final/default acceptance. Keep exact pins and do not broaden runtime/platform claims.
<!-- /wang-cwang-policy:v2 -->

- Exact canonical current source 4572f33d5fe6f4fad593910fdc8759646bed71f9, HTTP efa2511; CWANG=0 strict retirement19f primary root 17/17 local VM actual and HTTPS local graph 11/553/83 ownership clean. Historical native/cloud/service proofs stay version-scoped.

- ListObjectsV2 known optional checksum metadata: direct Contents leaves only, ten distinct documented ChecksumAlgorithm enums and one ChecksumType, +11 fields/16B raw leaf cap; validated then discarded, no checksum integrity proof. `tests/ListChecksumMetadata.test.wang` exact new two cases each Source/WBC/native Linux1.1.0 passed; private exact HTTP local path only, no network/TLS or installed proof.
