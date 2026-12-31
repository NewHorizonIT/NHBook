# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

NHBook is an online bookstore: a Go modular-monolith API (`nhbook-api/`) and a Next.js frontend (`nhbook-fe/`). The two are independent projects; run commands from inside the relevant directory.

## Commands

### API (`nhbook-api/`)

First-time setup:

```bash
cp .env.example .env      # GOOSE_* vars, read by the Makefile for migrations only
cp configs/config.example.yaml configs/config.yaml   # gitignored
docker compose up -d      # Postgres on 5433, Redis on 6378 (non-default ports)
make migrate-up
make run                  # http://localhost:5555/api/v1, Swagger UI at /swagger/index.html
```

```bash
make air                                      # live reload
make build                                    # ./bin/nhbook-api
go build ./... && go vet ./...
golangci-lint run
go test ./...                                 # book tests skip unless TEST_DATABASE_URL is set
go test ./internal/modules/order/... -run TestName -v   # single test

make migrate-create module=order name=add_x   # new migration in that module
make migrate-status
make migrate-down                             # rolls back exactly one migration
make sqlc-gen module=order                    # after editing query.sql or migrations
make create-admin email=a@b.co username=admin # asks for the password; signup only creates CUSTOMER
make seed                                     # sample books, safe to run again
make swagger-gen                              # after changing routes, DTOs or handler annotations
```

The `book` tests run against a real, migrated Postgres. Use a separate database:

```bash
docker exec nhbook_db createdb -U root nhbook_test
make migrate-up GOOSE_DBSTRING="postgres://root:root@localhost:5433/nhbook_test?sslmode=disable"
TEST_DATABASE_URL="postgres://root:root@localhost:5433/nhbook_test?sslmode=disable" go test ./...
```

Pass `GOOSE_DBSTRING` as a make argument, as above. Set before `make`, it is overridden by `.env` and the migration runs on the dev database.

`goose`, `sqlc`, `swag` (v1.16.6), `air` and `golangci-lint` are separate installs. The `lint` and `tidy` Makefile targets do nothing: they have no recipe.

### Frontend (`nhbook-fe/`)

```bash
npm install
npm run dev      # http://localhost:3000
npm run build
```

`npm run lint` currently fails: `eslint`, `eslint-config-next` and `@eslint/eslintrc` are missing from `devDependencies`. There is no test setup.

## API architecture

Each module in `internal/modules/{auth,book,cart,order,payment}` has the same layers:

- `domain/`: entities, value objects, sentinel errors and repository interfaces (`IOrderRepository`).
- `application/`: DTOs, plus `usecase/` with one struct per operation exposing `Execute(ctx, ...)`.
- `infrastructure/`: repository implementations over sqlc. `sqlc/` is generated; edit `query.sql` (`auth.sql` in auth) instead.
- `presentation/`: Gin handler and `router.go` (`presentation/http/` in auth).
- `module.go`: wires repository → use cases → handler by hand. `cmd/api/main.go` constructs every module and registers it under `/api/v1`.

Adding an operation therefore touches the query file, sqlc output, the domain interface, repository, use case, handler, router and `module.go`.

**Module boundaries.** Modules do not import each other. A module that needs another declares a port interface next to its use case (`CartPort` in `order/application/usecase/create_order_from_cart.go`, `PaymentGateway` in `payment/application/usecase/process_payment.go`). None of these ports is implemented: `order/module.go` and `payment/module.go` pass `nil`, so creating an order, creating a payment and processing a payment return 501 until the port is passed in.

**Migrations** live per module, but `make migrate-*` copies them all into `bin/migrations` and runs them as one timestamp-ordered sequence with one version table. Foreign keys cross modules (carts → users/books, orders → users, payments → orders), so timestamps must respect that order. Each module's sqlc sees only its own migrations as schema, so queries cannot join another module's tables.

**Config.** `main.go` loads `configs/config.yaml`, or the file named by `APP_CONFIG`. Environment variables override it with `.` replaced by `_` and no prefix (`DB_HOST`, `JWT_SECRET`, `APP_PORT`). With `development_mode: false`, the example JWT secret is rejected and Gin runs in release mode.

**Startup and shutdown.** A config, logger, database or Redis failure exits with code 1. On SIGINT/SIGTERM, `serve` waits up to 10 seconds for in-flight requests before the database and Redis close; a second signal force quits. Keep server code in `main.go`: the Makefile and `.air.toml` build that single file.

**Auth.** `main.go` builds `middlewares.RequireAuth` and passes it to each module's `RegisterRoutes`; the module's router decides which routes use it. Cart, order and payment routes need a logged-in user, book writes also need `RequireRole(middlewares.RoleAdmin)`, and everything else is public. Handlers read the user with `middlewares.UserID(c)`. `TestRouteAccess` in `cmd/api` checks every registered route, so a new public route must be added to its list. The role comes from the access token, so a role change takes effect only when the token expires.

**Errors are handled in two ways.** `auth` and `book` handlers have a local `handleError` that switches on domain sentinels and uses `pkg/response`; a new sentinel needs a case there or it becomes a 500. `cart`, `order` and `payment` use `middlewares.HandleError`, which only recognises `*errs.DomainError`. The `cart` and `order` handlers have a `handleError` that converts their sentinels first; in `payment` plain sentinel errors (such as `ErrPaymentNotFound`) currently become 500s.

**Logging.** Use `logger.FromContext(ctx)` in handlers and use cases to get the request-scoped zap logger set by `RequestLogger`.

**Money** is `decimal.Decimal` in the domain and `NUMERIC(12,2)` in Postgres, which sqlc exposes as `string`.

### Known traps

- Numeric validate tags such as `gt=0` panic on `decimal.Decimal`. Validate prices with `domain.NewPrice`.
- `Price` has only an unexported field and no JSON methods, so a book entity loses its price in a JSON round trip. This is why the book repositories no longer cache in Redis; no module uses Redis yet.

## Frontend architecture

Next.js 16 App Router, React 19, Tailwind 4, shadcn/ui ("new-york" style). The `@/*` alias maps to `src/*`.

- `src/app/(auth)` and `src/app/(root)` are route groups with separate layouts; pages stay thin and render components from `src/features/<feature>/`.
- `src/features/<feature>/` holds a feature's components and zod schemas (`validate/`). Forms use react-hook-form with `zodResolver`.
- `src/components/ui/` is shadcn-generated; shared app components go in `components/common` and `components/layout`.

The frontend does not call the API yet: the login form's submit handler only logs its data. UI text is in Vietnamese.

## Project planning and conventions

`docs/PLAN.md`, `docs/README.md` and `docs/tasks/` hold the roadmap in Vietnamese. They are gitignored, so they may be absent from a fresh clone. When present, read `PLAN.md` before starting feature work: it sets the order of work, overrides the task files where they differ, and records design decisions (for example, direct port calls in a shared transaction instead of an event bus). Its status and environment notes can lag behind the code.

- Branches: `<type>/<slug>` from `main`, with type one of `feat`, `fix`, `refactor`, `chore`, `docs`, `test`. One PR per task.
- Commits: Conventional Commits with the module as scope, e.g. `fix(auth): use minutes for jwt expiration`.
- Before a PR: `go build ./... && go vet ./... && go test ./...` for the API; `npm run lint && npm run build` for the frontend. Regenerate Swagger when the API changes.
