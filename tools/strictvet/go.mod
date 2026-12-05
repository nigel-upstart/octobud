// The strict vet tool `make lint` runs on the backend and TUI modules. It is
// its own module so that pinning golang.org/x/tools here changes neither
// module's dependencies.
module github.com/octobud-hq/octobud/tools/strictvet

go 1.26.0

require golang.org/x/tools v0.53.0

require (
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)
