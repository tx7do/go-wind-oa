package utils

import (
	"reflect"
	"testing"
)

func TestFilterBlacklist(t *testing.T) {
	in := []string{"a", "b", "c", "d", "b"}
	got := FilterBlacklist(in, []string{"b", "d"})
	want := []string{"a", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterBlacklist = %v, want %v", got, want)
	}
	if empty := FilterBlacklist([]string{}, []string{"a"}); len(empty) != 0 {
		t.Fatalf("empty slice = %v", empty)
	}
}

func TestNumberSliceToString(t *testing.T) {
	if got := NumberSliceToString([]int64{1, 20, 300}); got != "1,20,300" {
		t.Fatalf("NumberSliceToString = %q, want 1,20,300", got)
	}
	if got := NumberSliceToString(nil); got != "" {
		t.Fatalf("NumberSliceToString(nil) = %q, want empty", got)
	}
}
