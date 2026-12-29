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
- `s3_https.ListObjectsVerified`: same bounded page and independent TLS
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
- `s3_https.ReadDownloadWindowVerified`: explicit next trusted range, no
  disk/advance; use separate segment/checkpoint publications and explicit
  reconciliation. Actual Linux x64 synthetic7/7. `WANG_S3_NATIVE_PROFILE=download`.
