package presentation

import (
	"fmt"
	"maps"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/ochazuke/ui"
)

// NodeProjection fills data slots of the same page vocabulary for any container.
type NodeProjection struct {
	node  ui.ViewNode
	frame values.Frame
}

func NewNodeProjection(node ui.ViewNode, frame values.Frame) *NodeProjection {
	return &NodeProjection{node: node, frame: frame}
}
func (p *NodeProjection) Node() ui.ViewNode {
	node := p.node
	node.Props = maps.Clone(node.Props)
	if node.Props == nil {
		node.Props = map[string]any{}
	}
	node.Facts = maps.Clone(node.Facts)
	if node.Facts == nil {
		node.Facts = map[string]any{}
	}
	source, _ := node.Props["source"].(string)
	for key, value := range NewSourceProjection(source, p.frame).Properties() {
		node.Props[key] = value
	}
	node.Facts["empty"] = p.frame.Empty()
	node = p.applyLayout(node)
	children := make([]ui.ViewNode, len(node.Children))
	for i, child := range node.Children {
		children[i] = NewNodeProjection(child, p.frame).Node()
	}
	node.Children = children
	if node.Props["trailSource"] != nil {
		node.SetTrail(trail(p.frame))
		if placement := p.settingString("trail.placement"); placement != "" {
			node.Props["trailPlacement"] = placement
		}
	}
	return node
}
func (p *NodeProjection) applyLayout(node ui.ViewNode) ui.ViewNode {
	if node.Kind != ui.KindSplit || node.Props["setting"] != "show.layout" {
		return node
	}
	if ratio, ok := p.settingFloat("detailRatio"); ok && ratio > 0 && ratio < 1 {
		node.Ratio = ratio
	}
	if p.settingString("show.layout") == "compact" && len(node.Children) > 0 {
		node.Kind = ui.KindVStack
		node.Children = node.Children[:1]
	}
	return node
}
func (p *NodeProjection) settingString(key string) string {
	settings, _ := p.frame.State("settings").(map[string]any)
	value, _ := settings[key].(string)
	return value
}
func (p *NodeProjection) settingFloat(key string) (float64, bool) {
	settings, _ := p.frame.State("settings").(map[string]any)
	value, ok := settings[key].(float64)
	return value, ok
}
func trail(frame values.Frame) []ui.Crumb {
	name := fmt.Sprint(frame.State("name"))
	if name == "" || name == "<nil>" {
		name = "sheet"
	}
	crumbs := []ui.Crumb{{Label: name, Command: "file.open"}}
	if row := frame.Location().Row().String(); row != "" {
		crumbs = append(crumbs, ui.Crumb{Label: "row " + row, Command: "motion.top"})
	}
	if col := frame.Location().Column().String(); col != "" {
		crumbs = append(crumbs, ui.Crumb{Label: col, Command: "motion.start"})
	}
	return crumbs
}
