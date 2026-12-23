# Project Audit

Started: 2026-12-23
Spec version: AI.md (57,020 lines at audit start)

## Issues Found

- [x] `--maintenance config show`: implemented read-only merged config output with provenance and masked secrets.
- [x] Configuration display provenance: added file, drop-in, environment, flag, and default layers; unkeyed every-start values appear in the environment group; `DEBUG`/`PID_FILE` are omitted.
- [x] Output environment names: aligned output and updater variables to AI.md `VOLARISCA_*` names across implementation, client, tests, docs, and locales.
- [x] Client format contract: removed unsupported formats and aliases; only `table`, `json`, and `plain` remain via canonical `--format`.
- [x] Preferences page conformance: test now omits the shared theme form expectation on `/server/preferences`.
- [x] Interactive API docs fallback: text-browser Swagger and GraphQL pages render the required server-side operation list and GET query form.
- [x] Backup password environment variables: restore and encrypted backup-test read `VOLARISCA_BACKUP_PASSWORD`; encrypted restore reads or prompts/confirms `VOLARISCA_BACKUP_PASSWORD_NEW` before mutation.
- [x] Documentation synchronization: corrected admin command, CLI format/env lists, configuration environment names, integration defaults, and API-doc fallback description.

## Sync Required

- [ ] README.md and IDEA.md status lines for the final commit
- [ ] Server/API documentation matches current routes and client behavior
- [ ] Locale strings match the closed client output-format contract

## Completed
- [x] Backup config secret: aligned the model to root `backup.*`, added enc:v1 save/load and plaintext migration, and fail-closed unreadable-password state.
- [x] Restore preflight: rewrite encrypted scheduled-backup password into archived `secrets.yml` before destination changes.
