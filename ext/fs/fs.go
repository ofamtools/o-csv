package fs

import (
	"fmt"
	"io"
	"ofam.dev/o-csv/subsystems/values"
	"os"
	"path/filepath"
)

type Driver struct{}

func New() *Driver { return &Driver{} }
func (d *Driver) Read(source values.Source) ([]byte, error) {
	if source.Path() == "" {
		return nil, nil
	}
	if source.Path() == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(source.Path())
}
func (d *Driver) Close() error { return nil }
func (d *Driver) WriteAtomic(source values.Source, data []byte) (err error) {
	target := source.Path()
	if target == "" || target == "-" {
		return fmt.Errorf("save destination requires a file path")
	}
	if resolved, e := filepath.EvalSymlinks(target); e == nil {
		target = resolved
	}
	file, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*.tmp")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer func() {
		if err != nil {
			file.Close()
			os.Remove(temporary)
		}
	}()
	if info, e := os.Stat(target); e == nil {
		if err = file.Chmod(info.Mode().Perm()); err != nil {
			return err
		}
	}
	if _, err = file.Write(data); err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, target)
}
