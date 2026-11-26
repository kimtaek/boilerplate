# Boilerplate

A standalone Go and React application template with JWT authentication, user management, role-based permissions, and local file APIs. Start with working application slices and add your own domain modules without coupling them to shared infrastructure.

The backend uses Go 1.25, Echo, gRPC, grpc-gateway, grpc-web, JWT, and bcrypt. Persistence goes through `storage.Driver`, with interchangeable MySQL, PostgreSQL, and pure-Go SQLite implementations. The frontend uses Vite, React, TypeScript, nice-grpc-web, React Router, and i18next.

SQLite needs no external database service or cgo. An initial dependency download still requires network access.

## Requirements and layout

- Go 1.25.
- Node.js 22.21.1 and pnpm 12.15.0, the versions used for verification.
- Buf on PATH and npm for protocol generation. The generator has been verified with Buf 1.62.1.
- OpenSSL for the secret-generation examples and Python 3 for hidden password input.
- An existing Chrome installation for browser E2E; the project does not download a browser.

`web/package.json` pins pnpm 12.15.0. If using Corepack, select that version and confirm it with `pnpm --version`. Do not disable integrity or script-trust checks to install dependencies. `make proto` installs pinned Go/TypeScript generators inside the project.

```text
bin/                    Backend entry point
server/profile/         Configuration loading
server/route/api/v1/     Services, interceptors, and generated OpenAPI
server/route/frontend/  Optional frontend hosting
server/version/         Application version
storage/                Domain models and Driver interface
storage/db/             Registered drivers, SQL dialects, shared queries, migrations
proto/api/v1/           API protocol sources
proto/gen/              Generated Go code
proto/google/           Third-party protocol sources
internal/               Command, logging, and shared utility packages
web/src/                Pages, session, permissions, messages, generated TS code
web/scripts/            Headless E2E runner
scripts/                Tool environment, protocol generation, curl smoke check
```

## Quick start: SQLite and a built frontend

Run from the repository root. There is no default administrator or usable default JWT secret. Build the frontend before starting the backend so the static hosting route can be registered.

```sh
. ./scripts/env.sh
make proto
(cd web && pnpm install --frozen-lockfile && pnpm build)
make build

export BOILERPLATE_DRIVER=sqlite
export BOILERPLATE_DSN=data/boilerplate.sqlite
export BOILERPLATE_ADDR=127.0.0.1
export BOILERPLATE_PORT=8080
export BOILERPLATE_JWT_SECRET="$(openssl rand -hex 32)"
export BOILERPLATE_FRONTEND_DIR=web/dist

./build/boilerplate migrate plan
./build/boilerplate migrate apply
./build/boilerplate migrate verify

# Enter a 12-72 byte password without echoing it or putting it in shell history.
python3 -c 'import getpass; print(getpass.getpass("Administrator password: "))' |
  ./build/boilerplate user create-admin admin@example.test

./build/boilerplate serve
```

Open `http://127.0.0.1:8080/login` and sign in with that email and password. HTTP uses the configured port; native gRPC uses port +1. In another terminal:

```sh
curl http://127.0.0.1:8080/healthz
curl -H 'Accept: text/html' http://127.0.0.1:8080/login
```

The health response includes `status: ok` and the application version. Public registration creates a member with `files.create`, `files.read`, `files.delete`, and `rbac.context`; members cannot open user management. The explicit CLI command creates an administrator with full access. System roles and administrators are protected from deletion or disabling through ordinary CRUD.

The JWT secret must contain at least 32 bytes. The placeholder in the example configuration is rejected. Keep the same securely stored secret across restarts if existing tokens should remain valid; generating a new secret invalidates them. Opening SQLite can create an empty file, but it never creates tables automatically. Explicitly apply migrations before using application data.

## Configuration

Precedence is built-in defaults < the explicitly selected JSON file < environment variables. [config.example.json](config.example.json) is strict JSON; this table provides its field descriptions. Copy it to the ignored `config.json` and replace the secret placeholder with your own random value. Put `-config` before the subcommand:

```sh
./build/boilerplate -config config.json migrate plan
./build/boilerplate -config config.json serve
```

| JSON field | Environment variable | Default and behavior |
| --- | --- | --- |
| driver | BOILERPLATE_DRIVER | sqlite; also accepts mysql or postgres |
| dsn | BOILERPLATE_DSN | data/boilerplate.sqlite; use the selected driver's syntax |
| addr | BOILERPLATE_ADDR | 127.0.0.1; local-only by default |
| port | BOILERPLATE_PORT | 8080; 1-65534, with port+1 available for gRPC |
| mode | BOILERPLATE_MODE | dev or prod; neither enables automatic migration |
| jwt_secret | BOILERPLATE_JWT_SECRET | No usable default; required by serve, at least 32 bytes |
| data | BOILERPLATE_DATA | data/files; local file content directory |
| frontend_dir | BOILERPLATE_FRONTEND_DIR | web/dist; index.html must exist at startup; an empty string disables hosting |

Relative paths use the backend process's working directory. Start from the repository root. Configuration is not hot-reloaded; restart your own process when changing its environment.

### Database selection and DSN examples

Change `driver` and `dsn`; no build tags are needed. These examples contain placeholders only. Configure a database and account with suitable privileges before connecting to MySQL or PostgreSQL. Connection and migration are separate actions.

| Driver | Example DSN |
| --- | --- |
| sqlite | `data/boilerplate.sqlite`; a local file path, not `:memory:` or a URI containing `?` or `:` |
| mysql | `USER:PASSWORD@tcp(127.0.0.1:3306)/DATABASE?charset=utf8mb4` |
| postgres | `postgres://USER:PASSWORD@127.0.0.1:5432/DATABASE?sslmode=disable` |

The PostgreSQL TLS setting above is for isolated local development only; configure TLS as required elsewhere. Encode special characters according to the driver's DSN format. Use `BOILERPLATE_DRIVER` and `BOILERPLATE_DSN`, or the equivalent JSON fields, then run the explicit migration workflow for the selected target.

SQLite has real runtime and E2E coverage. MySQL and PostgreSQL have compilable implementations, separate schemas, placeholders, generated-ID handling, upserts, and offline dialect tests; real connection verification is not included.

## Migration workflow

**Migrations, seeds, and backfills must never run automatically during startup, initialization, scheduled execution, or failure recovery.** Keeping migration separate makes the target, SQL review, backup, and execution order explicit, and prevents multiple application instances from racing to apply DDL.

1. `migrate plan` validates the selected driver's manifest, SQL checksums, and rollback pairing without opening a connection.
2. `migrate apply` applies pending migrations to the explicitly configured target and records applying/applied state. Applied migrations with matching checksums are skipped.
3. `migrate verify` checks recorded checksums, states, and required columns. It is not a complete index or foreign-key drift audit.

Each `storage/db/<driver>/migration/` contains forward SQL, a separate `.rollback.sql`, and `manifest.json`. Add a new ordered ID for schema changes. Write suitable SQL and rollback files for all three databases, calculate their hashes with `shasum -a 256 FILE`, and update each manifest. Never rewrite applied files or change historical checksums to conceal drift.

Incomplete migration state blocks automatic retries. Inspect the actual schema before proceeding. MySQL DDL can implicitly commit and leave a partially changed schema; a transaction is not a recovery plan. There is no automatic rollback subcommand. Paired rollback SQL still needs an explicitly reviewed execution and data-recovery plan.

The current statement splitter handles these simple schemas, which contain no quoted semicolons or stored routines. Replace the parser before adding more complex migration scripts.

## Frontend development and builds

Application requests use generated TypeScript clients over same-origin grpc-web. REST remains available, but the application does not mix the two transports.

Prepare and run the SQLite backend as above, then start Vite in another terminal:

```sh
cd web
pnpm install --frozen-lockfile
DEV_PROXY_SERVER=http://127.0.0.1:8080 pnpm dev
# Open http://127.0.0.1:5173/login
```

Vite's default backend target is 18890; set `DEV_PROXY_SERVER` for another port. The proxy also sets Origin to satisfy the backend's same-origin grpc-web check. Do not disable backend Origin validation for development.

`pnpm build` runs TypeScript checking and writes `web/dist`. To host it through the backend, set `frontend_dir=web/dist` and ensure the build exists before starting the process. SPA navigation requests must accept HTML; use `Accept: text/html` when checking a hosted route with curl. Unknown API routes continue returning JSON API errors rather than SPA HTML.

pnpm >=11 uses the repository's `allowBuilds` map instead of the removed `onlyBuiltDependencies` setting. Only `esbuild@0.25.12` and `protobufjs@7.5.4` are permitted to run install scripts. Review new scripts explicitly; do not broaden the allowlist into a wildcard or disable integrity checks.

## Adding a language

The template ships with English only. `web/src/i18n.ts` retains i18next/react-i18next wiring, and UI messages live in `web/src/locales/en.json`. There is no language selector while only one language is available.

To add another language:

1. Copy en.json to a new resource, for example fr.json, and translate its values. Preserve keys and interpolation variables such as `{{email}}` and `{{page}}`.
2. Import the resource in i18n.ts, add it to `resources`, and include its code in `supportedLngs`. Keep English as the fallback.
3. Add a selector to the login header and application top bar. For example, after registering English and French:

```tsx
import { useTranslation } from 'react-i18next';

export function LanguageSelect() {
  const { i18n } = useTranslation();
  return <select aria-label="Language" value={i18n.language}
    onChange={event => void i18n.changeLanguage(event.target.value)}>
    <option value="en">English</option>
    <option value="fr">French</option>
  </select>;
}
```

4. If selection should persist, store the code locally, validate it against the registered languages on startup, and use it for `lng`. The existing languageChanged handler keeps the document language synchronized.
5. Add resource-key/interpolation checks and exercise both languages in E2E. Keep product identifiers and user-entered data distinct from translated interface messages.

## Tests and headless E2E

From the repository root:

```sh
. ./scripts/env.sh
go build ./...
go vet ./...
go test ./...
make proto
(cd web && pnpm build && pnpm test)
```

Go tests use SQLite files under the project's `data/`. Regeneration should leave existing generated files unchanged unless protocol sources changed; commit generated outputs with protocol changes.

E2E requires an existing Chrome installation. Set `E2E_CHROME` if the default executable path does not match your platform. No browser download is performed.

Use a dedicated local SQLite database: the runner creates member and pagination fixtures, performs real CRUD, and revokes its login tokens. These are persisted operations, not mocked API responses. Repeated runs accumulate fixture accounts, so use an isolated database rather than everyday development data.

Prepare a fresh backend from the root in its own terminal:

```sh
. ./scripts/env.sh
make build
(cd web && pnpm build)
export BOILERPLATE_DRIVER=sqlite
export BOILERPLATE_DSN=data/e2e.sqlite
export BOILERPLATE_PORT=18890
export BOILERPLATE_ADDR=127.0.0.1
export BOILERPLATE_FRONTEND_DIR=web/dist
export BOILERPLATE_JWT_SECRET="$(openssl rand -hex 32)"
export E2E_ADMIN_EMAIL=admin@example.test
export E2E_ADMIN_PASSWORD="$(openssl rand -hex 24)"
export E2E_MEMBER_PASSWORD="$(openssl rand -hex 24)"
# Save these generated test credentials for the test terminal, outside Git.
mkdir -p .cache
(umask 077; printf 'export E2E_ADMIN_EMAIL=%s\nexport E2E_ADMIN_PASSWORD=%s\nexport E2E_MEMBER_PASSWORD=%s\n' \
  "$E2E_ADMIN_EMAIL" "$E2E_ADMIN_PASSWORD" "$E2E_MEMBER_PASSWORD" > .cache/e2e.env)
./build/boilerplate migrate plan
./build/boilerplate migrate apply
./build/boilerplate migrate verify
printf '%s\n' "$E2E_ADMIN_PASSWORD" | ./build/boilerplate user create-admin "$E2E_ADMIN_EMAIL"
./build/boilerplate serve
```

Start Vite from web/ in another terminal with `DEV_PROXY_SERVER=http://127.0.0.1:18890 pnpm dev`. In the test terminal, load the matching credentials instead of generating a new administrator password:

```sh
. ./scripts/env.sh
. ./.cache/e2e.env
export E2E_BASE_URL=http://127.0.0.1:5173
export E2E_BACKEND_URL=http://127.0.0.1:18890
(cd web && pnpm test:e2e)
```

| Variable | Meaning |
| --- | --- |
| E2E_ADMIN_EMAIL / E2E_ADMIN_PASSWORD | Required; an administrator already created by the CLI |
| E2E_MEMBER_PASSWORD | Required; 12-72 bytes, used for newly registered fixtures |
| E2E_BASE_URL | Frontend; defaults to http://127.0.0.1:5173 |
| E2E_BACKEND_URL | SQLite backend; defaults to http://127.0.0.1:18890 |
| E2E_CHROME | Defaults to /Applications/Google Chrome.app/Contents/MacOS/Google Chrome; set the installed executable path on other platforms |
| E2E_OUTPUT_DIR | Defaults to .cache/e2e/; absolute or relative to the repository root; holds screenshots and rpc-paths.json |

Endpoints must match `http://127.0.0.1:PORT`. The runner always uses headless Chrome, a fresh project-local `.cache/e2e-profiles/chrome-*` profile, and a route allowlist for the two local origins. Never use your regular Chrome profile, existing sessions, visible windows, or system input automation.

Override output with `E2E_OUTPUT_DIR=.cache/my-run` if needed. Reports and screenshots are runtime artifacts and must remain outside version control. If headless Chrome is unavailable, report browser verification as unavailable and perform the equivalent steps manually; do not switch automated tests to a foreground browser.

E2E covers invalid login, the current account and permissions, user list/pagination/CRUD, menu and direct-route authorization, automatic token clearing, logout revocation, 404, mobile layout, and login through backend-hosted production assets.

## Adding a module

Implement a complete vertical slice without adding product-specific models to shared infrastructure:

1. **Protocol:** add messages, enums, RPCs, and HTTP annotations under proto/api/v1/, update the v1.proto import, and run `make proto`. Add a storage protocol only if persistence actually requires one. Review and commit Go/OpenAPI/TS outputs; never hand-edit generated files.
2. **Storage contract:** add the domain model and context-aware methods to storage.Driver. Services must not bypass the driver with direct database calls.
3. **Database implementations:** implement shared queries through sqlstore with bound parameters; handle placeholders, generated IDs, upserts, and typed errors through each dialect. Provide schema migrations, rollback files, and checksums for all three drivers.
4. **Service:** implement the generated interface in server/route/api/v1/, convert storage models to protocol messages, and return typed gRPC errors. Embed/register the server interface and gateway handler in v1.go.
5. **Authorization:** add permission keys to storage.PermissionKeys and explicitly map each RPC in interceptor.go. Unmapped methods are denied. Apply authorization-data changes explicitly, never by startup seeding.
6. **Frontend:** create the client from the generated ServiceDefinition in grpcweb.ts, then add the page, menu entry, and PermissionRoute. Use generated enums and translation resources. Frontend guards do not replace server enforcement.
7. **Verification:** exercise persistence, authorization, and failure paths against project-local SQLite, check the remaining dialects, and run Go/Proto/web checks. Use isolated headless E2E for real interactions and state any unverified database connections.

## Operational limits

Real MySQL/PostgreSQL connections, remote deployment, and all browsers have not been verified. Public registration does not verify email ownership. JWTs have no refresh flow, password reset, or login rate limiting. Local file operations and database transactions are not cross-resource atomic. Before production use, design the recovery, TLS, security, and operational controls your application requires.

See [AGENTS.md](AGENTS.md) for contributor automation conventions and [CHANGES.md](CHANGES.md) for release notes.

## License

Released under the [MIT License](LICENSE).
