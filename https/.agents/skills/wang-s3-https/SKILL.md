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

- `AppendDownloadAssemblyVerified(endpoint,trustedName,caDer,assembly,accessKey,secretKey,sessionToken,region,timestamp,timeoutMs)`: explicit one signed verified next range into anonymous held destination, no auto loop/replay or credential retention. Bad range/identity/trust consumes assembly; closed/complete causes no dial. Caller chooses plan and explicit Finish(expectedChain) or Abort. Independent synthetic TLS1.3 SigV4 peer computed exact final chain externally, actual10/10: two windows4+3 bytes, wrong initial/second ETag/total/trust/scope, occupied/race/wrong chain/early, no file before exact complete and no retry. Kiri Docker28.0.0 server AArch64, amd64 target ELF75b8efdd6c65238b8ae60324f2ab63948d11ae234fbc6483b80bf1449cebe130, ordinary UID65534 CapEff0, disposable8MiB tmpfs, durable=false. Strict12/540/83, compiler c2c478f3 (Wang511243f6). Requires opt-in reviewed TLS archive, no real AWS, physical x64 throughput or crash resume. `WANG_S3_NATIVE_PROFILE=assembly scripts/RunNativeGate.sh <exact-public-pin>`.
- 显式独立验证下一签名范围，不自动循环或重放，错误消耗组装；最终发布由调用方 Finish。独立签名TLS合成10/10，4+3字节、外部计算链精确匹配；AArch64宿主 amd64目标执行，不是物理 x64 吞吐，无真实AWS。

Exact fresh v3 cold consumer S3 root+HTTPS ea3e23f62935bc6345b2894054b0919e8fc38d1f, HTTP root+HTTPS ec19cda03c975cf88c085ef19447426253bcdcb7 unchanged. Strict12/540/83, Mac VM no-network Unsupported assembly and closed-step refusal; lock unchanged SHA256 6e366b792175ea0d43f61e6aedf9cdd75b3f00dcd29cbab6f15c4e7d90428997. Installed child API16/14 exact direct entries deterministic EN/ZH Check, provenance inventory f98732d04d60798d68d4d5fad0228c0c64148247c584818cb22ddacc6aed10d6. Cold cache2.0MiB cleaned; actual amd64 target native10/10 separately, not live AWS.

<!-- wang-cwang-policy:v2 -->
## Native dependency policy

- Default validation and final acceptance for every official Wang library/feature, including optional TLS, H2, H3 and QUIC, require explicit `CWANG=0` with compiler-shipped verified target providers. No user-installed external archive, native library or C toolchain for official features. Prefer only affected VM/WBC or supported stock native tests.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected user-supplied foreign C ABI, dynamic library or external provider. Current official adapters that still need a separately supplied archive may have explicitly selected `CWANG=1` transitional compatibility receipts only; this is not final/default acceptance. Keep exact pins and do not broaden runtime/platform claims.
- This official optional native adapter must ultimately work in stock `CWANG=0` with compiler-owned target providers. Its current external-archive `CWANG=1` gate, if any, is transitional only; do not claim stock native, VM/WBC TLS or unstaged platforms until actually verified.
<!-- /wang-cwang-policy:v2 -->

- Owner permits external Git solely for package source acquisition/custody. Typed stock0 gate PATH contains only approved Git, clean HOME/isolated exact source cache; no C/compiler/provider/downloader tool, actual child PATH empty. No fallback or custody weakening.

- Exact actual official stock0 Linux amd64 guest receipt: 10/10 signed TLS ranged assembly, unprivileged UID65534, exact held publication plus wrong ETag/total/chain/CA/scope, occupied/race/early refusals; root/child `8a04065654733a0998493e52c8a1a11578dcf7b3`, HTTP `ec19cda03c975cf88c085ef19447426253bcdcb7`, compiler `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`, four locked v3 rows unchanged, clean HOME Git-only PATH/no external archives. Physical AArch64 Kiri; synthetic independent peer only, no real cluster or other platforms. See README.

- Exact canonical current source 4572f33d5fe6f4fad593910fdc8759646bed71f9, HTTP efa2511; CWANG=0 strict retirement19f primary root 17/17 local VM actual and HTTPS local graph 11/553/83 ownership clean. Historical native/cloud/service proofs stay version-scoped.
