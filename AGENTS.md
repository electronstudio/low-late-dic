# Build Commands
- Build: `make build` or `go build -o stream .`
- Clean: `make clean` or `go clean`
- Run: `make run` or `./stream`
- Test: `make test` or `go test -v ./...`
- Format: `make fmt` or `go fmt ./...`
- Executable: `./stream`

# Code Style Guidelines
- Language: Go 1.21+
- Naming: PascalCase for exported, camelCase for unexported
- Imports: Group imports (standard, third-party, local)
- Error handling: Use explicit error returns, log.Fatal() for fatal errors
- Formatting: Use `gofmt` and `golangci-lint`
- Types: Use built-in types (int, float32, string, []float32)
- Comments: Go doc comments for exported functions
- Dependencies: Minimal external dependencies, prefer standard library
- Concurrency: Use goroutines and channels for concurrent operations