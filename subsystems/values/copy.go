package values

import "slices"

func cloneValues[T any](items []T) []T { return slices.Clone(items) }
func cloneProperties(items []Property) []Property {
	result := make([]Property, len(items))
	for i, p := range items {
		result[i] = p.Bind(p.Value())
	}
	return result
}
func cloneJSON(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = cloneJSON(x)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = cloneJSON(x)
		}
		return out
	case []string:
		return slices.Clone(v)
	case map[string]string:
		out := make(map[string]string, len(v))
		for k, x := range v {
			out[k] = x
		}
		return out
	default:
		return value
	}
}
