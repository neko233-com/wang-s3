# wang-s3 Agent guidance

Read [.agents/skills/wang-s3/SKILL.md](.agents/skills/wang-s3/SKILL.md) before
editing or consuming this library. Canonical Wang const/var, PascalCase,
@Test. Use targeted local proof, no Actions and no large disk fixture.
Never read real credentials, log signing headers, contact a real S3 endpoint
or overwrite user files during testing. Preserve exact reviewed dependency
pins; update linked docs/PLAN/skill when public contracts change.

<!-- wang-cwang-policy:v1 -->
## Native dependency policy

- Default validation is explicit `CWANG=0`. Prefer `CWANG=0 wang check .` and only the affected VM/WBC or supported stock native tests. Keep normal Wang packages free of unnecessary system toolchain/library dependencies.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected, separately documented external C/native-adapter build (such as a reviewed TLS archive or FFI); it is not the normal/default validation gate. Preserve exact dependency pins and do not broaden runtime/platform claims.
<!-- /wang-cwang-policy:v1 -->
