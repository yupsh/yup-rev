package program_test

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"

	"github.com/yupsh/yup-rev/program"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program.New(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
	}, []clitest.Case{
		{Args: []string{"one", "-"}, Stdin: stdin, Stdout: "2 b\n01 a\n01 a\n1 C\nb\na\n"},
		{Stdin: stdin, Stdout: "b\na\n"},
	})
}
