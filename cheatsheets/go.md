# Go Language Commands Cheatsheet

## Module Management
```bash
go mod init <module-name>       # Initialize a new module
go mod tidy                     # Add missing and remove unused modules
go mod download                 # Download modules
go mod vendor                   # Vendor dependencies
```

## Build & Run
```bash
go build                        # Compile packages and dependencies
go run main.go                  # Compile and run program
go install                      # Compile and install package/binary
```

## Testing
```bash
go test ./...                   # Run all tests
go test -v ./...                # Run tests with verbose output
go test -cover ./...            # Run tests with coverage
```

## Code Quality
```bash
go fmt ./...                    # Format code
go vet ./...                    # Report potential issues
golint ./...                    # Run linter (if installed)
```

## Packages
```bash
go get <package>                # Add a dependency
go list -m all                  # List all modules
```

## Misc
```bash
go env                          # Show Go environment variables
go clean -cache -modcache       # Clean build and module cache
```
