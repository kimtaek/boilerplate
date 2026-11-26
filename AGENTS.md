# Project conventions

Read README.md, the current task, and `git status` before changing files. Work only within the authorized scope and preserve unrelated changes. Delegate only when explicitly authorized.

## Architecture

- The Go module is `boilerplate`. API behavior belongs in `server/route/api/v1/`; persistence goes through `storage.Driver`. Keep MySQL, PostgreSQL, and SQLite interchangeable.
- Keep domain-specific concepts and product-specific models in their own modules, outside shared utilities, authentication, and authorization infrastructure.
- Propagate context, bind SQL parameters, and preserve typed errors. Never expose passwords, token hashes, filesystem paths, or raw connection errors in API responses.
- Register an explicit permission mapping for every new RPC. Server authorization is mandatory; hidden menus are not a security boundary. Use generated enums for controlled values.
- Application frontend calls use generated clients through `web/src/grpcweb.ts`. Do not mix in handwritten REST calls. Independent E2E fixture setup may use REST outside application code.

## Migrations

**Never run migrations, seeds, or backfills automatically during startup, initialization, scheduled execution, or failure recovery.** Use the separate `migrate plan/apply/verify` workflow. Plan is offline; apply and verify connect to the explicitly configured target.

- Provide forward SQL, a paired rollback, and manifest SHA-256 checksums for all three databases.
- Add ordered migrations instead of editing applied files or changing historical checksums to conceal drift.
- Stop on incomplete migration state. Do not retry or execute rollback automatically. MySQL DDL may partially commit; a transaction is not a recovery plan.
- Default tests use SQLite files inside this project's `data/`. Other database connections and production writes require explicit task authorization.

## Protocols and generated files

- Edit Proto sources first, run `make proto`, and commit the generated Go, OpenAPI, and TypeScript outputs with their sources. Never hand-edit generated files.
- A new service needs its v1.proto import, gRPC registration, gateway registration, authentication/permission mapping, storage contract, and database implementations. Do not leave partial references.

## Dependencies and secrets

- Add a dependency only for a current need. Do not upgrade unrelated versions.
- pnpm >=11 uses `allowBuilds` in `web/pnpm-workspace.yaml`. The current exact-version allowlist contains only `esbuild@0.25.12` and `protobufjs@7.5.4`. Review and obtain authorization for new scripts or versions before changing it. Do not bypass trust prompts, globally enable scripts, or disable integrity checks.
- Use obvious placeholders in committed configuration and examples. Never commit real credentials, private DSNs, or secrets, including in logs or screenshots. Keep local configuration in ignored files.

## Verification and releases

- Run checks appropriate to the change and every acceptance command explicitly requested. Report actual results, failures, blockers, and unverified boundaries. Historical results are not current verification.
- Go: `go build ./...`, `go vet ./...`, `go test ./...`. Protocols: `make proto` and inspect generated changes. Frontend: `pnpm build`, `pnpm test`; run real E2E for interaction or authentication changes.
- E2E artifacts default to `.cache/e2e/`. `E2E_OUTPUT_DIR` accepts an absolute path or a path relative to the repository root. Do not commit test artifacts or process reports.
- Browser automation must be headless, use a project-local isolated profile, and access only authorized local origins. Never use the user's browser profile, sessions, visible windows, or system input devices. Report unavailable verification instead of switching to foreground automation.
- Compare the worktree before and after tests. Review staged files, use English Conventional Commit messages, and update CHANGES.md when appropriate. Publishing and deployment follow the maintainer's explicitly authorized release process.

## Language

Keep code, comments, tests, configuration, and documentation in English. The template ships with English UI messages and i18next wiring; downstream applications may add their own locales as described in README.md.
