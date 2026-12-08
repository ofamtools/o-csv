package values

import "errors"

// Result represents every outcome and failure as inspectable values.
type Result struct {
	properties  []Property
	diagnostics []Diagnostic
}

func NewResult(properties []Property, diagnostics []Diagnostic) Result {
	return Result{properties: cloneProperties(properties), diagnostics: cloneValues(diagnostics)}
}
func (r Result) Properties() []Property    { return cloneProperties(r.properties) }
func (r Result) Diagnostics() []Diagnostic { return cloneValues(r.diagnostics) }
func (r Result) OK() bool                  { return len(r.diagnostics) == 0 }
func (r Result) Value() any                { return PropertiesToMap(r.properties) }
func (r Result) Error() error {
	var errs []error
	for _, d := range r.diagnostics {
		errs = append(errs, errors.New(d.Message()))
	}
	return errors.Join(errs...)
}
