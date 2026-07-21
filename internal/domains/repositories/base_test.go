package repositories

import (
	"testing"
)

func TestNewSliceResult_FirstPage(t *testing.T) {
	result := NewSliceResult([]string{"a", "b"}, 10, 1, 5)

	if result.Page != 1 {
		t.Errorf("Page = %d, want 1", result.Page)
	}
	if result.PageSize != 5 {
		t.Errorf("PageSize = %d, want 5", result.PageSize)
	}
	if result.Total != 10 {
		t.Errorf("Total = %d, want 10", result.Total)
	}
	if result.TotalPages != 2 {
		t.Errorf("TotalPages = %d, want 2", result.TotalPages)
	}
	if !result.HasNext {
		t.Error("first page should have next")
	}
	if result.HasPrev {
		t.Error("first page should not have prev")
	}
}

func TestNewSliceResult_MiddlePage(t *testing.T) {
	result := NewSliceResult([]string{"c", "d"}, 15, 2, 5)

	if !result.HasNext {
		t.Error("middle page should have next")
	}
	if !result.HasPrev {
		t.Error("middle page should have prev")
	}
}

func TestNewSliceResult_LastPage(t *testing.T) {
	result := NewSliceResult([]string{"i", "j"}, 10, 2, 5)

	if result.HasNext {
		t.Error("last page should not have next")
	}
	if !result.HasPrev {
		t.Error("last page should have prev")
	}
}

func TestNewSliceResult_SinglePage(t *testing.T) {
	result := NewSliceResult([]string{"a", "b", "c"}, 3, 1, 10)

	if result.TotalPages != 1 {
		t.Errorf("TotalPages = %d, want 1", result.TotalPages)
	}
	if result.HasNext {
		t.Error("single page should not have next")
	}
	if result.HasPrev {
		t.Error("single page should not have prev")
	}
}

func TestNewSliceResult_EmptyResult(t *testing.T) {
	result := NewSliceResult([]string{}, 0, 1, 10)

	if result.TotalPages != 0 {
		t.Errorf("TotalPages = %d, want 0", result.TotalPages)
	}
	if result.HasNext {
		t.Error("empty should not have next")
	}
	if result.HasPrev {
		t.Error("empty should not have prev")
	}
}

func TestNewSliceResult_ExactMultiple(t *testing.T) {
	result := NewSliceResult([]string{"a"}, 10, 2, 5)

	if result.TotalPages != 2 {
		t.Errorf("TotalPages = %d, want 2", result.TotalPages)
	}
}

func TestNewSliceResult_PreservesValue(t *testing.T) {
	vals := []string{"x", "y", "z"}
	result := NewSliceResult(vals, 3, 1, 10)

	if len(result.Value) != 3 {
		t.Errorf("Value len = %d, want 3", len(result.Value))
	}
	if result.Value[0] != "x" {
		t.Error("should preserve input values")
	}
}
