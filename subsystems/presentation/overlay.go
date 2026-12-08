package presentation

import (
	"encoding/json"
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

type Overlay struct {
	page  values.Page
	frame values.Frame
}

func NewOverlay(page values.Page, frame values.Frame) *Overlay {
	return &Overlay{page: page, frame: frame}
}
func (o *Overlay) Nodes() ([]ui.ViewNode, error) {
	def := o.page.Definition()
	data, err := json.Marshal(def.Property("nodes"))
	if err != nil {
		return nil, err
	}
	var nodes []ui.ViewNode
	if err = json.Unmarshal(data, &nodes); err != nil {
		return nil, fmt.Errorf("page %s: %w", def.ID(), err)
	}
	for i := range nodes {
		nodes[i] = NewNodeProjection(nodes[i], o.frame).Node()
	}
	if fmt.Sprint(def.Property("container")) == "overlay" {
		title, _ := def.Property("title").(string)
		return []ui.ViewNode{{
			ID:       def.ID() + ".overlay",
			Kind:     ui.KindOverlay,
			Title:    title,
			Props:    map[string]any{"widthPct": 70, "heightPct": 75},
			Children: nodes,
		}}, nil
	}
	return nodes, nil
}
func (o *Overlay) Empty() bool { return o.page.Definition().Property("nodes") == nil }
