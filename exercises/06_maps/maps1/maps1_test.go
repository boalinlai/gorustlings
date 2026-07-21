package maps1

import (
	"reflect"
	"testing"
)

func TestWordCount(t *testing.T) {
	got := WordCount([]string{"a", "b", "a", "c", "b", "a"})
	want := map[string]int{"a": 3, "b": 2, "c": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WordCount(...) = %v, want %v", got, want)
	}
}

func TestWordCountEmpty(t *testing.T) {
	got := WordCount(nil)
	if len(got) != 0 {
		t.Fatalf("WordCount(nil) = %v, want empty map", got)
	}
}
