# Repository Guidelines

## Product Context
EcoLoop Moldova is a workflow + traceability platform that diverts edible surplus food to donation/discount and routes inedible organics to processors (compost/feed/biogas).  
When implementing features, prioritize MVP flows from `README.md`: donation offer lifecycle, organic batch lifecycle, and impact reporting (`kg diverted`, `CO2` estimate, pickup outcomes).

## Project Structure & Module Organization
- `ecoloop-frontend/`: Angular app (UI for donors, NGOs, operators, processors, admin).
- `ecoloop-backend/`: Go backend (HTTP server with Sponge-style layering).
  - `internal/server`: app bootstrap and dependency wiring
  - `internal/routers`: route registration + middleware chain
  - `internal/handler`: HTTP request/response handlers
  - `internal/auth`: auth domain/service/repository/JWT
- `README.md`: source of truth for product scope, personas, core journeys, and stack.

Keep domain naming aligned with README entities: `Offer`, `Batch`, `HandoverRecord`, `ProcessingLot`, `ProductListing`.

## Build, Test, and Development Commands
Frontend (`ecoloop-frontend`):
- `npm install`: install dependencies.
- `npm start`: run Angular dev server.
- `npm run build`: production build.
- `npm test`: run unit tests.

Backend (`ecoloop-backend`):
- `sponge -v` / `sponge plugins`: verify Sponge toolchain.
- `make docs`: validate OpenAPI spec path and print Swagger URL.
- `make run` or `go run ./cmd/...`: run backend service.
- Swagger UI endpoint: `/swagger/index.html`.

## Coding Style & Naming Conventions
- Frontend: TypeScript + Angular conventions (`kebab-case` file names, `PascalCase` classes, `camelCase` members).
- Styling: Tailwind + daisyUI in global styles; prefer utility classes + daisyUI components over custom CSS.
- Backend: idiomatic Go (`gofmt` formatting, concise package names, explicit error handling).
- Use domain-driven names from product flows, not generic placeholders.

## Testing Guidelines
- Frontend: place tests next to components/services (`*.spec.ts`).
- Backend: table-driven tests for handlers/services/dao (`*_test.go`).
- Validate key journey states (e.g., `posted -> reserved -> collected`, `logged -> picked_up -> received -> processed`) and KPI calculations.

## Commit & Pull Request Guidelines
- Use Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`).
- Keep PRs focused to one domain area (offers, batches, traceability, reporting).
- PR description should include:
  - business flow affected,
  - data model/API changes,
  - test evidence (`npm test`, `go test`, build/run output),
  - screenshots for UI changes.
