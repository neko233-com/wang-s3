---
name: wang-s3-https
description: Optional verified native Linux x64 TLS1.3 S3 SigV4 transport; exact same-source root/child and HTTP pin, no insecure fallback.
---

Read child/root wang.toml, root wang.lock, README.md and src/Lib.wang.
S3 root+https child must be one exact reviewed S3 source; HTTP root+https
must both be exact ec19cda03c975cf88c085ef19447426253bcdcb7. Consumer owns
v3 lock; never add self-referential child lock or override declaring pin.

FetchVerified and ReadRangeVerified require independently trusted name,
numeric endpoint/port, exact signed HTTP Host and DER CA. Native
Linux x64 musl only with exact verified archive/unwind; no DNS, VM/WBC,
other native targets, TLS bypass, redirect/replay or plaintext. Generic POST refused; only explicit typed multipart initiation/complete. Signed headers/token/keys sensitive: do not log, inspect
real credentials or contact a real user bucket. Unknown attempted transport
failure requires explicit reconciliation. Range≤1MiB, exact strong ETag,
206/content-range/body length; caller owns persistence and checksum.

Use scripts/RunNativeGate.sh with reviewed full S3 commit and explicit
WANG_GATE_COMPILER/WANG_TLS_STATIC_ARCHIVE/WANG_TLS_UNWIND_ARCHIVE.
Existing archive only; bounded synthetic TLS1.3 peer Kiri network-none
and owned scratch, no external service or real credentials, no archive
rebuild. Prior exact receipt in README. Child API docs in docs/api.

- `ListObjectsVerified`: one explicit page, opaque continuation, strict XML,
  no auto pagination/replay. Native synthetic9/9.
- `PlanMultipart`, `OpenMultipartSource`, `InitiateMultipartVerified`,
  explicit `UploadMultipartPartVerified` per part, Complete/Abort. Hold
  source across parts, always Close, 64KiB official signed windows, exact
  fixed encoded length; no full buffer/reopen/replay. Source size checks
  not immutable snapshot; Unknown preserves upload ID, blocks replay until
  independent reconciliation. Native actual9/9 5MiB+4 transfer in tiny
  sparse guest, no real AWS. `WANG_S3_NATIVE_PROFILE=stream` gate.
- Current exact root+child source ee0843d, HTTP ec19cda; cold v3 four rows,
  lock ca082216 unchanged, strict12/482/75, installed child API14/12 matches
  direct source. Read full SHA receipt in README.
- `ReadDownloadWindowVerified`: one exact cursor-bound signed range,
  independent TLS trust; propose and publish/reconcile immutable segment
  and checkpoint separately via root APIs. No automatic advancement,
  overwrite/replay/whole-file assembly. Native Linux x64 synthetic7/7,
  two tiny windows and 1TiB logical offset three bytes. `WANG_S3_NATIVE_PROFILE=download`.
