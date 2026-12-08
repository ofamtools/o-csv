// Package oden owns the process and command-line transport.
package oden

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/cli"
	"ofam.dev/ochazuke/core"
	"ofam.dev/oden"
	"os"
	"path/filepath"
	"strings"
)

type Driver struct {
	definitions values.Definitions
	version     string
	dispatch    func(values.Intent) values.Result
}

func New(definitions values.Definitions, version string, dispatch func(values.Intent) values.Result) *Driver {
	return &Driver{definitions: definitions, version: version, dispatch: dispatch}
}
func (d *Driver) Run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		return d.invoke("interactive", args[1:], stdout, stderr)
	}
	info := cli.AppInfo{Name: "o-csv", Version: d.version, Summary: "CSV workspace", Modes: d.modes, Bindings: d.bindings, Specs: d.specs, Manifest: d.manifest(), Query: d.query}
	info.RunTUI = func(_ context.Context, args []string) error {
		return d.invokeError("interactive", args, stdout, stderr)
	}
	app := cli.NewApp(info, args, oden.WithStdio(os.Stdin, stdout, stderr))
	for _, route := range d.definitions.Records("route") {
		name := fmt.Sprint(route.Property("name"))
		adapter := fmt.Sprint(route.Property("adapter"))
		handler := func(c *oden.Ctx) error { return d.invokeError(adapter, c.Args, stdout, stderr) }
		command := oden.Command{Name: name, Summary: fmt.Sprint(route.Property("summary")), Usage: fmt.Sprint(route.Property("usage")), Handle: handler}
		decode(route.Property("aliases"), &command.Aliases)
		if parent, child, ok := strings.Cut(name, "."); ok {
			command.Name = child
			app.Add(oden.Command{Name: parent, Children: []oden.Command{command}})
		} else {
			app.Add(command)
		}
	}
	app.Default = info.RunTUI
	err := app.Run(context.Background())
	if err == nil {
		return 0
	}
	var exit *oden.ExitError
	if errors.As(err, &exit) {
		return exit.Code
	}
	fmt.Fprintln(stderr, "o-csv:", err)
	return 1
}
func (d *Driver) invokeError(operation string, args []string, out, errOut io.Writer) error {
	code := d.invoke(operation, args, out, errOut)
	if code != 0 {
		return &oden.ExitError{Code: code}
	}
	return nil
}
func (d *Driver) invoke(operation string, args []string, out, errOut io.Writer) int {
	parsed, code, err := Parse(operation, args)
	if err != nil {
		fmt.Fprintln(errOut, "o-csv:", err)
		return code
	}
	result := d.dispatch(values.NewIntent(operation, values.PropertiesFromMap(parsed)))
	if err := result.Error(); err != nil {
		fmt.Fprintln(errOut, "o-csv:", err)
		return 1
	}
	props := values.PropertiesToMap(result.Properties())
	if content, ok := props["output"].(string); ok {
		fmt.Fprint(out, content)
	}
	return 0
}
func (d *Driver) modes() []core.Mode {
	var out []core.Mode
	decode(d.records("mode"), &out)
	return out
}
func (d *Driver) bindings() []core.Binding {
	var out []core.Binding
	decode(d.records("binding"), &out)
	return out
}
func (d *Driver) specs() []core.CommandSpec {
	var out []core.CommandSpec
	decode(d.records("verb"), &out)
	return out
}
func (d *Driver) records(kind string) []map[string]any {
	out := []map[string]any{}
	for _, r := range d.definitions.Records(kind) {
		out = append(out, r.PropertyMap())
	}
	return out
}
func (d *Driver) manifest() *oden.ExtManifest {
	var manifest oden.ExtManifest
	for _, r := range d.definitions.Records("manifest") {
		decode(r.PropertyMap(), &manifest)
		break
	}
	manifest.Version = d.version
	return &manifest
}
func (d *Driver) query(_ context.Context, kind string, args []string) (oden.ExtQueryResult, error) {
	props := map[string]any{"kind": kind}
	if len(args) > 0 {
		props["file"] = args[0]
		props["search"] = strings.Join(args[1:], " ")
	}
	result := d.dispatch(values.NewIntent("query", values.PropertiesFromMap(props)))
	if result.Error() != nil {
		return oden.ExtQueryResult{}, result.Error()
	}
	var out oden.ExtQueryResult
	decode(values.PropertiesToMap(result.Properties()), &out)
	return out, nil
}
func decode(value any, into any) { data, _ := json.Marshal(value); _ = json.Unmarshal(data, into) }
func ConfigDir() string {
	if path := os.Getenv("XDG_CONFIG_HOME"); path != "" {
		return filepath.Join(path, "o-csv")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "o-csv")
}
func Start(run func([]string, io.Writer, io.Writer) int) {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
