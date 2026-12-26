# Repository Notes

- This Go service posts Spotify playback updates and serves a Vite/React frontend. Keep deployment and environment instructions in `README.md`.
- From the repository root, use the Go version in `go.mod` and golangci-lint v2.16.0. Run `go mod tidy -diff`, `golangci-lint run`, and `go test -race -coverprofile=coverage.out ./...`.
- In `frontend/`, use the Node version in CI and the pnpm version in `package.json`. Run `pnpm install --frozen-lockfile`, `pnpm test:run`, `pnpm lint`, `pnpm format:check`, `pnpm knip`, and `pnpm build`. Then use `CGO_ENABLED=0 go build -o server ./cmd/server` at the repository root.
- For QA without external credentials, use the Go and Vitest suites rather than starting the service with live Spotify, Twitter, or Misskey accounts.
- Optionally run `lefthook install` to enable the pre-commit checks.
