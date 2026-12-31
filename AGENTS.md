# wang-s3 Agent guidance

Read [.agents/skills/wang-s3/SKILL.md](.agents/skills/wang-s3/SKILL.md) before
editing or consuming this library. Canonical Wang const/var, PascalCase,
@Test. Use targeted local proof, no Actions and no large disk fixture.
Never read real credentials, log signing headers, contact a real S3 endpoint
or overwrite user files during testing. Preserve exact reviewed dependency
pins; update linked docs/PLAN/skill when public contracts change.

<!-- wang-cwang-policy:v2 -->
## Native dependency policy

- Default validation and final acceptance for every official Wang library/feature, including optional TLS, H2, H3 and QUIC, require explicit `CWANG=0` with compiler-shipped verified target providers. No user-installed external archive, native library or C toolchain for official features. Prefer only affected VM/WBC or supported stock native tests.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected user-supplied foreign C ABI, dynamic library or external provider. Current official adapters that still need a separately supplied archive may have explicitly selected `CWANG=1` transitional compatibility receipts only; this is not final/default acceptance. Keep exact pins and do not broaden runtime/platform claims.
<!-- /wang-cwang-policy:v2 -->

- Use canonical code-visible aliases `S3`, `S3Https`, `WangHttp`, `WangHttps`; preserve exact Git origins/subdirectories/locked commits. No retired aliases.

- ListObjects optional checksum metadata recognizes only the ten documented unique algorithms and singleton checksum type under Contents. Fixed +11 fields and 16-byte raw leaf cap; never use metadata as checksum verification or change prior scope/ETag. Run only `tests/ListChecksumMetadata.test.wang` affected Source/WBC/native; local-path proof is not Git install or network/TLS acceptance.
