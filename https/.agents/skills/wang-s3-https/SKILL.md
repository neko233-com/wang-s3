---
name: wang-s3-https
description: Optional verified native Linux x64 TLS1.3 S3 SigV4 transport; exact same-source root/child and HTTP pin, no insecure fallback.
---

Read child/root wang.toml, root wang.lock, README.md and src/Lib.wang.
S3 root+https child must be one exact reviewed S3 source; HTTP root+https
must both be exact10438542735efc1cada32c6839fe6da36e35032d. Consumer owns
v3 lock; never add self-referential child lock or override declaring pin.

FetchVerified and ReadRangeVerified require independently trusted name,
numeric endpoint/port, exact signed HTTP Host and DER CA. Native
Linux x64 musl only with exact verified archive/unwind; no DNS, VM/WBC,
other native targets, TLS bypass, redirect/replay or plaintext. POST refused
until multipart. Signed headers/token/keys sensitive: do not log, inspect
real credentials or contact a real user bucket. Unknown attempted transport
failure requires explicit reconciliation. Range≤1MiB, exact strong ETag,
206/content-range/body length; caller owns persistence and checksum.

Use scripts/RunNativeGate.sh with reviewed full S3 commit and explicit
WANG_GATE_COMPILER/WANG_TLS_STATIC_ARCHIVE/WANG_TLS_UNWIND_ARCHIVE.
Existing archive only; bounded synthetic TLS1.3 peer Kiri network-none
and owned scratch, no external service or real credentials, no archive
rebuild. Prior exact receipt in README. Child API docs in docs/api.
