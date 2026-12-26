// Package program describes the program yup-rev, which reverses each line.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-rev"
)

const synopsis = `rev [FILE]...

Write each FILE with the characters of each line in reverse order.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[cli.None] {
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
