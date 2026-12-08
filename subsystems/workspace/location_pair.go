package workspace

import "ofam.dev/o-csv/subsystems/values"

type LocationPair struct {
	row    values.Location
	detail values.Location
}

func NewLocationPair(location values.Location) *LocationPair {
	return &LocationPair{row: location, detail: location}
}
func (p *LocationPair) Follow(location values.Location) values.Locations {
	p.row, p.detail = location, location
	return p.Locations()
}
func (p *LocationPair) Locations() values.Locations { return values.NewLocations(p.row, p.detail) }
func (p *LocationPair) Empty() bool                 { return p.row.Empty() }
