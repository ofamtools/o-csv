package workspace

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"strings"
)

func (s *Session) filterAll(values.Intent) values.Result {
	delete(s.query, "column")
	return s.filterOpen()
}
func (s *Session) filterColumn(values.Intent) values.Result {
	s.query["column"] = s.pair.Locations().Row().Column().String()
	return s.filterOpen()
}
func (s *Session) filterOpen() values.Result {
	if err := s.runtime.ModeTo("input"); err != nil {
		return failure(err)
	}
	return failure(s.runtime.FocusTo("filter"))
}
func (s *Session) filterClear(values.Intent) values.Result {
	s.query["search"] = ""
	s.query["where"] = []string{}
	delete(s.query, "column")
	s.status = "filter cleared"
	return success(nil)
}
func (s *Session) filterMode(values.Intent) values.Result {
	records := s.definitions.Records("matcher")
	if len(records) == 0 {
		return success(nil)
	}
	current := text(s.query["mode"])
	if current == "" {
		current = "substring"
	}
	index := 0
	for i, record := range records {
		if record.ID() == current {
			index = i
		}
	}
	next := records[(index+1)%len(records)].ID()
	s.query["mode"] = next
	s.status = "match mode: " + next
	return success(nil)
}
func (s *Session) inputInsert(i values.Intent) values.Result {
	s.query["search"] = text(s.query["search"]) + text(i.Arg("text"))
	return success(nil)
}
func (s *Session) inputBackspace(values.Intent) values.Result {
	s.query["search"] = chop(text(s.query["search"]))
	return success(nil)
}
func (s *Session) inputAccept(values.Intent) values.Result {
	if err := s.runtime.ModeTo("normal"); err != nil {
		return failure(err)
	}
	return failure(s.runtime.FocusTo("grid"))
}
func (s *Session) inputCancel(i values.Intent) values.Result {
	s.filterClear(i)
	return s.inputAccept(i)
}
func (s *Session) sortCycle(values.Intent) values.Result {
	column := s.pair.Locations().Row().Column().String()
	if text(s.query["sort"]) != column {
		s.query["sort"] = column
		s.query["desc"] = false
		s.status = "sorted ascending"
	} else if s.query["desc"] != true {
		s.query["desc"] = true
		s.status = "sorted descending"
	} else {
		delete(s.query, "sort")
		delete(s.query, "desc")
		s.status = "file order"
	}
	return success(nil)
}
func (s *Session) Help() string {
	lines := []string{}
	for _, record := range s.definitions.Records("binding") {
		lines = append(lines, fmt.Sprintf("%s  %s (%s)", strings.Join(stringList(record.Property("keys")), " "), text(record.Property("hint")), text(record.Property("command"))))
	}
	return strings.Join(lines, "\n")
}
func (s *Session) Palette() []map[string]any {
	items := []map[string]any{}
	needle := strings.ToLower(text(s.query["palette"]))
	for _, record := range s.definitions.Records("verb") {
		label := text(record.Property("description"))
		if strings.Contains(strings.ToLower(record.ID()+" "+label), needle) {
			items = append(items, map[string]any{"id": record.ID(), "label": record.ID(), "description": label})
		}
	}
	return items
}
func (s *Session) paletteInsert(i values.Intent) values.Result {
	s.query["palette"] = text(s.query["palette"]) + text(i.Arg("text"))
	return success(nil)
}
func (s *Session) paletteBackspace(values.Intent) values.Result {
	s.query["palette"] = chop(text(s.query["palette"]))
	return success(nil)
}
func (s *Session) paletteConfirm(values.Intent) values.Result {
	items := s.Palette()
	if len(items) == 0 {
		return success(nil)
	}
	if err := s.runtime.Close(); err != nil {
		return failure(err)
	}
	return s.Apply(intent(text(items[0]["id"]), nil))
}
