// Package config owns catalog embedding and filesystem effects.
package config

import (
	"embed"
	"errors"
	"io/fs"
	"ofam.dev/o-csv/subsystems/values"
	"os"
	"path/filepath"
	"sort"
)

//go:embed catalog/*.json
var embedded embed.FS

type Driver struct{}

func New() *Driver { return &Driver{} }
func (d *Driver) Read(source values.Source) ([][]byte, error) {
	result, err := d.defaults()
	if err != nil {
		return nil, err
	}
	path := source.Path()
	if path == "" {
		return result, nil
	}
	files, err := d.paths(path)
	if err != nil {
		return result, err
	}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			return result, err
		}
		result = append(result, data)
	}
	return result, nil
}
func (d *Driver) defaults() ([][]byte, error) {
	entries, err := fs.Glob(embedded, "catalog/*.json")
	if err != nil {
		return nil, err
	}
	result := make([][]byte, 0, len(entries))
	for _, name := range entries {
		data, err := embedded.ReadFile(name)
		if err != nil {
			return nil, err
		}
		result = append(result, data)
	}
	return result, nil
}
func (d *Driver) paths(path string) ([]string, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{path}, nil
	}
	entries, err := filepath.Glob(filepath.Join(path, "*.json"))
	sort.Strings(entries)
	return entries, err
}
func (d *Driver) Write(source values.Source, data []byte) error {
	path := source.Path()
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		path = filepath.Join(path, "catalog.json")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return d.replace(path, data)
}
func (d *Driver) replace(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".catalog-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
