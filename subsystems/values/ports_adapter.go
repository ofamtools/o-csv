package values

// Adapter is a sealed callable capability; pure ports are resolved before plans run.
type Adapter struct {
	invoke  func(Intent) Result
	codec   Codec
	matcher Matcher
}

func NewAdapter(invoke func(Intent) Result, codec Codec, matcher Matcher) Adapter {
	return Adapter{invoke: invoke, codec: codec, matcher: matcher}
}
func (a Adapter) Invoke(intent Intent) Result {
	if a.invoke == nil {
		return NewResult(nil, []Diagnostic{NewDiagnostic("adapter.operation", "adapter has no intent operation")})
	}
	return a.invoke(intent)
}
func (a Adapter) Codec() (Codec, bool)     { return a.codec, a.codec != nil }
func (a Adapter) Matcher() (Matcher, bool) { return a.matcher, a.matcher != nil }
