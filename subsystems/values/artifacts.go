package values

type Artifacts struct{ properties []Property }

func NewArtifacts(properties []Property) Artifacts {
	return Artifacts{properties: append([]Property(nil), properties...)}
}
func (a Artifacts) Each(visit func(Property) bool) {
	for _, p := range a.properties {
		if !visit(p) {
			return
		}
	}
}
