package repositories

import "math"

type SingleResult[Model any] struct {
	Value Model
	Error error
}

type SliceResult[Model any] struct {
	Value      []Model
	Page       int
	PageSize   int
	Total      int64
	TotalPages int
	HasNext    bool
	HasPrev    bool
	Error      error
}

func NewSliceResult[Model any](value []Model, total int64, page, pageSize int) SliceResult[Model] {
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	return SliceResult[Model]{
		Value:      value,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}
