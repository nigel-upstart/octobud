// Package architecture enforces the hexagonal layering described in
// docs/adr/0001-hexagonal-architecture.md. It has no runtime code: its test
// fails when a package imports across a forbidden boundary.
package architecture
