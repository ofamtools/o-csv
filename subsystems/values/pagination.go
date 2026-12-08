package values

type Pagination struct{ offset, capacity int }

func NewPagination(offset, capacity int) Pagination {
	return Pagination{offset: offset, capacity: capacity}
}
func (p Pagination) Offset() int      { return p.offset }
func (p Pagination) Capacity() int    { return p.capacity }
func (p Pagination) Next() Pagination { return NewPagination(p.offset+p.capacity, p.capacity) }
func (p Pagination) Prev() Pagination { return NewPagination(max(0, p.offset-p.capacity), p.capacity) }
func (p Pagination) AtTop() bool      { return p.offset == 0 }
