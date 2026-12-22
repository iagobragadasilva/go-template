// go-template is a starting point for a Go service: a command line (cobra),
// layered configuration (viper), a REST API (chi), a SQLite database (bun)
// and a SvelteKit front end served from the same binary.
package main

import "github.com/iagobragadasilva/go-template/cmd"

// version is set at build time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() { cmd.Execute(version) }
