// Command yup-rev reverses each line.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-rev"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `rev [FILE]...

Write each FILE with the characters of each line in reverse order.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[cli.None] {
	return cli.Program[cli.None]{
		Name:     "rev",
		Summary:  "reverse lines characterwise",
		Synopsis: synopsis,
		Build:    build,
	}
}

// build reverses the lines of the files.
func build(inv cli.Invocation[cli.None]) (cli.Source, cli.Command, error) {
	return inv.Input(), command.Rev(), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
