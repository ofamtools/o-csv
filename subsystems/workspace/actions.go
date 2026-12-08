package workspace

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"strings"
	"unicode"
)

func (s *Session) Operations() map[string]func(values.Intent) values.Result {
	return map[string]func(values.Intent) values.Result{
		"selection.follow": s.follow, "property.change": s.change, "setting.set": s.settingSet,
		"motion.left": s.moveLeft, "motion.right": s.moveRight, "motion.start": s.moveStart, "motion.end": s.moveEnd,
		"detail.scroll.down": s.moveRight, "detail.scroll.up": s.moveLeft,
		"filter.all": s.filterAll, "filter.column": s.filterColumn, "filter.clear": s.filterClear, "filter.mode.cycle": s.filterMode,
		"input.insert": s.inputInsert, "input.backspace": s.inputBackspace, "input.accept": s.inputAccept, "input.cancel": s.inputCancel,
		"sort.cycle": s.sortCycle, "history.undo": s.undo, "history.redo": s.redo,
		"edit.row": s.editRow, "edit.insert": s.insert, "edit.delete": s.delete, "edit.toggle": s.editToggle,
		"edit.upper": s.upper, "edit.lower": s.lower, "edit.title": s.title,
		"form.insert": s.formInsert, "form.backspace": s.formBackspace, "form.clear": s.formClear, "form.submit": s.formSubmit, "form.cancel": s.closePage,
		"yank.cell": s.yankCell, "yank.row": s.yankRow, "file.save": s.saveFile, "app.close": s.closeApp,
		"help.open": s.helpOpen, "help.close": s.closePage, "palette.open": s.paletteOpen, "palette.close": s.closePage, "palette.insert": s.paletteInsert, "palette.backspace": s.paletteBackspace, "picker.confirm": s.paletteConfirm,
		"file.open": s.filesOpen, "files.close": s.closePage, "pathpicker.open": s.fileSelect,
		"detail.toggle": s.detailToggle, "split.grow": s.splitGrow, "split.shrink": s.splitShrink, "split.reset": s.splitReset,
	}
}
func (s *Session) settingSet(i values.Intent) values.Result {
	key := text(i.Arg("key"))
	if key == "" {
		return failure(fmt.Errorf("setting key required"))
	}
	s.settings[key] = i.Arg("value")
	return success(nil)
}
func (s *Session) moveLeft(i values.Intent) values.Result  { return s.moveColumn(-stepCount(i)) }
func (s *Session) moveRight(i values.Intent) values.Result { return s.moveColumn(stepCount(i)) }
func (s *Session) moveStart(values.Intent) values.Result {
	s.column = 0
	return success(nil)
}
func (s *Session) moveEnd(values.Intent) values.Result {
	s.column = max(0, s.page.Columns().ItemCount()-1)
	return success(nil)
}
func (s *Session) moveColumn(delta int) values.Result {
	s.column = max(0, min(s.column+delta, s.page.Columns().ItemCount()-1))
	return success(nil)
}
func stepCount(i values.Intent) int {
	n := integer(i.Arg("count"))
	if n <= 0 {
		return 1
	}
	return n
}
func (s *Session) follow(i values.Intent) values.Result {
	cursor := integer(i.Arg("cursor"))
	if text(i.Arg("axis")) == "column" {
		s.column = cursor
		if s.edit != nil {
			s.edit.Focus(cursor)
		}
	} else {
		s.row = cursor
	}
	return success(nil)
}
func (s *Session) change(i values.Intent) values.Result {
	row := s.pair.Locations().Row().Row()
	if id := text(i.Arg("row")); id != "" {
		row = values.NewRowID(id)
	}
	record, ok := s.buffer.Record(row)
	if !ok {
		return failure(fmt.Errorf("unknown row %q", row.String()))
	}
	property, ok := record.Property(text(i.Arg("property")))
	if !ok {
		return failure(fmt.Errorf("unknown property"))
	}
	_, err := s.buffer.Apply(values.NewChange([]values.Property{property}, []values.Property{property.Bind(i.Arg("value"))}, []values.Ref{record.Ref()}, s.buffer.Revision(), s.buffer.NextRevision()))
	return failure(err)
}
func (s *Session) editRow(values.Intent) values.Result {
	record, ok := s.buffer.Record(s.pair.Locations().Row().Row())
	if !ok {
		return success(nil)
	}
	s.edit = NewEditSession(record, s.column)
	return s.openPage("form")
}
func (s *Session) formInsert(i values.Intent) values.Result {
	if s.edit != nil {
		s.edit.Replace(s.edit.Text() + text(i.Arg("text")))
	}
	return success(nil)
}
func (s *Session) formBackspace(values.Intent) values.Result {
	if s.edit != nil {
		s.edit.Replace(chop(s.edit.Text()))
	}
	return success(nil)
}
func (s *Session) formClear(values.Intent) values.Result {
	if s.edit != nil {
		s.edit.Replace("")
	}
	return success(nil)
}
func (s *Session) formSubmit(values.Intent) values.Result {
	if s.edit == nil {
		return success(nil)
	}
	_, err := s.buffer.Apply(s.edit.Change(s.buffer.Revision(), s.buffer.NextRevision()))
	if err != nil {
		return failure(err)
	}
	s.edit = nil
	return failure(s.runtime.Close())
}
func (s *Session) editToggle(values.Intent) values.Result {
	s.settings["edit"] = s.Setting("edit") != true
	return success(nil)
}
func (s *Session) insert(values.Intent) values.Result {
	_, err := s.buffer.InsertBlank(s.row + 1)
	if err == nil {
		s.row++
	}
	return failure(err)
}
func (s *Session) delete(values.Intent) values.Result {
	_, err := s.buffer.Delete(s.pair.Locations().Row().Row())
	return failure(err)
}
func (s *Session) undo(values.Intent) values.Result { s.buffer.Undo(); return success(nil) }
func (s *Session) redo(values.Intent) values.Result { s.buffer.Redo(); return success(nil) }
func (s *Session) transform(fn func(string) string) values.Result {
	location := s.pair.Locations().Row()
	cell, _ := s.buffer.Snapshot().Cell(location.Row(), location.Column())
	return s.change(intent("property.change", map[string]any{"property": location.Column().String(), "value": fn(cell.Text())}))
}
func (s *Session) upper(values.Intent) values.Result { return s.transform(strings.ToUpper) }
func (s *Session) lower(values.Intent) values.Result { return s.transform(strings.ToLower) }
func (s *Session) title(values.Intent) values.Result {
	return s.transform(func(value string) string {
		words := strings.Fields(value)
		for i, word := range words {
			r := []rune(strings.ToLower(word))
			if len(r) > 0 {
				r[0] = unicode.ToUpper(r[0])
			}
			words[i] = string(r)
		}
		return strings.Join(words, " ")
	})
}
func (s *Session) yankCell(values.Intent) values.Result {
	location := s.pair.Locations().Row()
	cell, _ := s.buffer.Snapshot().Cell(location.Row(), location.Column())
	err := s.transfer.Copy(cell.Text())
	s.status = "copied to register"
	return failure(err)
}
func (s *Session) yankRow(values.Intent) values.Result {
	format := s.Source().Format()
	format = values.NewFormat(format.Key(), format.Delimiter(), false, format.Codec())
	data, err := format.Codec().Encode(s.buffer.Snapshot().Row(s.pair.Locations().Row().Row()), format)
	if err != nil {
		return failure(err)
	}
	return failure(s.transfer.Copy(strings.TrimSuffix(string(data), "\n")))
}
func (s *Session) saveFile(values.Intent) values.Result {
	_, err := s.save(s.buffer, s.Source())
	if err == nil {
		s.status = "saved"
	}
	return failure(err)
}
func (s *Session) closeApp(values.Intent) values.Result {
	if s.buffer.Dirty() && !s.closePending {
		s.closePending = true
		s.status = "unsaved edits; q again to quit"
		return success(nil)
	}
	return failure(s.runtime.Command("app.quit", nil))
}
func (s *Session) openPage(id string) values.Result {
	record, ok := s.definitions.Get("page", id)
	if !ok {
		return failure(fmt.Errorf("unknown page %q", id))
	}
	return failure(s.runtime.Open(values.NewPage(record, nil)))
}
func (s *Session) helpOpen(values.Intent) values.Result { return s.openPage("help") }
func (s *Session) paletteOpen(values.Intent) values.Result {
	s.query["palette"] = ""
	return s.openPage("palette")
}
func (s *Session) filesOpen(values.Intent) values.Result { return s.openPage("files") }
func (s *Session) closePage(values.Intent) values.Result {
	s.edit = nil
	return failure(s.runtime.Close())
}
func (s *Session) fileSelect(i values.Intent) values.Result {
	path := text(i.Arg("path"))
	if path == "" {
		return failure(fmt.Errorf("select a path"))
	}
	buffer, err := s.open(values.NewSource(path, s.Source().Format()))
	if err != nil {
		return failure(err)
	}
	schema, _ := s.definitions.Get("schema", "csv.row")
	s.buffer = s.factory(NewProperties(schema, buffer.Snapshot(), path).Dataset(), buffer.Source())
	s.row = 0
	return failure(s.runtime.Close())
}
func (s *Session) detailToggle(values.Intent) values.Result {
	layout := "split"
	if s.Setting("show.layout") == "split" {
		layout = "compact"
	}
	s.settings["show.layout"] = layout
	return success(nil)
}
func (s *Session) splitGrow(values.Intent) values.Result   { return s.split(.05) }
func (s *Session) splitShrink(values.Intent) values.Result { return s.split(-.05) }
func (s *Session) splitReset(values.Intent) values.Result {
	s.settings["detailRatio"] = .6
	return success(nil)
}
func (s *Session) split(delta float64) values.Result {
	ratio, _ := s.Setting("detailRatio").(float64)
	s.settings["detailRatio"] = max(.1, min(.9, ratio+delta))
	return success(nil)
}
func chop(value string) string {
	r := []rune(value)
	if len(r) == 0 {
		return ""
	}
	return string(r[:len(r)-1])
}
