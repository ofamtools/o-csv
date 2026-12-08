package oden

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ",") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }
func Parse(operation string, args []string) (map[string]any, int, error) {
	fs := flag.NewFlagSet(operation, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	file := ""
	sub := operation == "show" || operation == "columns" || operation == "stats"
	if sub {
		if len(args) == 0 || strings.HasPrefix(args[0], "-") && args[0] != "-" {
			return nil, 2, errors.New("FILE comes first, flags after it")
		}
		file, args = args[0], args[1:]
	}
	delim := fs.String("delim", "", "delimiter")
	header := fs.Bool("no-header", false, "first row is data")
	format := fs.String("format", "table", "output format")
	edit := fs.Bool("edit", false, "edit interaction")
	search := fs.String("search", "", "search")
	mode := fs.String("mode", "substring", "match mode")
	sort := fs.String("sort", "", "sort column")
	desc := fs.Bool("desc", false, "descending")
	limit := fs.Int("limit", 0, "limit")
	var where repeated
	fs.Var(&where, "where", "column predicate")
	spec := fs.String("spec", "docs/tutorials/o-csv.json", "tutorial spec")
	out := fs.String("out", "docs/tutorials/out", "output directory")
	vhs := fs.Bool("vhs", false, "render video")
	if err := fs.Parse(args); err != nil {
		return nil, 2, err
	}
	if !sub {
		file = fs.Arg(0)
	} else if fs.NArg() > 0 {
		return nil, 2, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return map[string]any{"file": file, "delim": *delim, "no-header": *header, "format": *format, "edit": *edit, "search": *search, "mode": *mode, "sort": *sort, "desc": *desc, "limit": *limit, "where": []string(where), "spec": *spec, "out": *out, "vhs": *vhs}, 0, nil
}
