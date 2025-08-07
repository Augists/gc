# CRUSH.md - Codebase Guidelines for 'gc'

This file outlines essential commands and code style guidelines for agents working within this repository.

## Build/Lint/Test Commands:

### gc (Go)

- **Build:** `go build -o gc`
- **Lint:** `go vet ./...` and `golangci-lint run ./...` (if `golangci-lint` is installed)
- **Test All:** `go test ./...`
- **Run Single Test:** `go test -run <TestFunctionName> ./<package_path>` (e.g., `go test -run TestConfigLoading ./config`)

## Code Style Guidelines:

### General

- **Formatting:** Adhere to `go fmt` standards. Run `go fmt ./...` to format all code.
- **Error Handling:** Use Go's multiple return values for error propagation. Prefer explicit error handling over panics for recoverable errors.

### Go

- **Imports:** Group imports: standard library, then third-party, then internal project packages. Each group separated by a blank line. Use alias when import names conflict.
- **Naming Conventions:**
    - Variables/Functions/Packages: `camelCase` (e.g., `someVariable`, `doSomething`)
    - Constants: `PascalCase` or `SCREAMING_SNAKE_CASE` for exported vs. internal constants. Prefer `PascalCase` for exported, `camelCase` for internal.
    - Structs/Interfaces: `PascalCase`
    - Acronyms: Consistent casing (e.g., `HTTP`, `API`)
- **Types:** Utilize Go's strong typing system. Define custom types and structs for clarity and data integrity.
- **Comments:** Comment exported functions, types, and constants. Explain *why* certain decisions were made.
