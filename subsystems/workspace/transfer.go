package workspace

type Transfer struct {
	register string
	copy     func(string) error
}

func NewTransfer() *Transfer { return &Transfer{} }
func (t *Transfer) Copy(text string) error {
	t.register = text
	if t.copy != nil {
		return t.copy(text)
	}
	return nil
}
func (t *Transfer) Register() string                { return t.register }
func (t *Transfer) Connect(copy func(string) error) { t.copy = copy }
