//go:build !nosqlite

// Only file with an external dependency: registers the pure-Go SQLite driver
// ("sqlite", modernc.org/sqlite, no CGO). Split from Main.go because it is the
// single go.mod requirement; the build tag `nosqlite` lets CORE logic tests
// compile without network/module cache.
package main

import _ "modernc.org/sqlite"
