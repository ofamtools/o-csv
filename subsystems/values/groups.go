package values

import "sort"

type Groups struct{ members map[string]RowSequence }

func NewGroups(members map[string]RowSequence) Groups {
	copy := make(map[string]RowSequence, len(members))
	for k, v := range members {
		copy[k] = v
	}
	return Groups{members: copy}
}
func (g Groups) Keys() []string {
	keys := make([]string, 0, len(g.members))
	for k := range g.members {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func (g Groups) Rows(key string) RowSequence { return g.members[key] }
