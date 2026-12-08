package workspace

import (
	"io"
	"ofam.dev/o-csv/ext/oden"
	"ofam.dev/o-csv/subsystems/values"
)

func Execute(args []string, out, err io.Writer, definitions values.Definitions, version string, dispatch func(values.Intent) values.Result) int {
	return oden.New(definitions, version, dispatch).Run(args, out, err)
}
func ConfigDir() string                                  { return oden.ConfigDir() }
func Start(run func([]string, io.Writer, io.Writer) int) { oden.Start(run) }
