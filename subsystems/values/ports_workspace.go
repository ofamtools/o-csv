package values

type AdapterRegistry interface {
	ByKey(string) (Adapter, bool)
	Register(Definition, Adapter) error
}
type DefinitionStore interface {
	Snapshot() Definitions
	Apply(Change) error
}
type Buffer interface {
	Snapshot() RowSource
	Source() Source
	Record(RowID) (Record, bool)
	Revision() Revision
	NextRevision() Revision
	Apply(Change) (Revision, error)
	Undo() (Change, bool)
	Redo() (Change, bool)
	Dirty() bool
	InsertBlank(int) (RowID, error)
	Delete(RowID) (bool, error)
}
type QueryExecutor func(RowSource, Query) (DataPage, error)
type BufferFactory func(Dataset, Source) Buffer
type BufferOpener func(Source) (Buffer, error)
type BufferSaver func(Buffer, Source) (Revision, error)
