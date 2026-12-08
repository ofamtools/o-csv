package workspace

import "ofam.dev/o-csv/subsystems/values"

type runtimePort interface {
	Open(values.Page) error
	Close() error
	HasOverlay() bool
	Overlay() string
	Reveal(values.Locations) error
	Focus() string
	Mode() string
	FocusTo(string) error
	ModeTo(string) error
	Command(string, map[string]any) error
	SendKey(string) error
	RenderANSI() string
	Resize(int, int) error
	Quitting() bool
}
