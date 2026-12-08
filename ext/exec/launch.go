package exec

import (
	"flag"
	"fmt"
	"io"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/tutorial"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func parseLaunch(spec tutorial.Spec, base string) (values.Launch, error) {
	fields := strings.Fields(spec.Command)
	if len(fields) > 0 && filepath.Base(fields[0]) == spec.Tool {
		fields = fields[1:]
	}
	flags := flag.NewFlagSet("tutorial", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Bool("edit", false, "")
	delim := flags.String("delim", "", "")
	noHeader := flags.Bool("no-header", false, "")
	if err := flags.Parse(fields); err != nil {
		return values.Launch{}, err
	}
	delimiter, err := parseDelimiter(*delim)
	if err != nil {
		return values.Launch{}, err
	}
	path := flags.Arg(0)
	if path != "" && !filepath.IsAbs(path) {
		path = filepath.Join(workingDirectory(base, spec.WorkDir), path)
	}
	return values.NewLaunch(path, delimiter, !*noHeader, spec.Width, spec.Height), nil
}
func parseDelimiter(text string) (rune, error) {
	switch strings.ToLower(text) {
	case "":
		return 0, nil
	case "tab", "\\t":
		return '\t', nil
	case "comma":
		return ',', nil
	case "pipe":
		return '|', nil
	case "semicolon":
		return ';', nil
	}
	if utf8.RuneCountInString(text) != 1 {
		return 0, fmt.Errorf("delimiter must be one character: %q", text)
	}
	r, _ := utf8.DecodeRuneInString(text)
	return r, nil
}
func workingDirectory(base, relative string) string {
	if filepath.IsAbs(relative) {
		return relative
	}
	return filepath.Join(base, relative)
}
