package values

type Diagnostic struct {
	code    string
	message string
}

func NewDiagnostic(code, message string) Diagnostic { return Diagnostic{code: code, message: message} }
func (d Diagnostic) Code() string                   { return d.code }
func (d Diagnostic) Message() string                { return d.message }
func (d Diagnostic) Error() string                  { return d.message }
