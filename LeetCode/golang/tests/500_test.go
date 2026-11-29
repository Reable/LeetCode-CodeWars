package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestFindWords(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		want  []string
	}{
		{
			name:  "leetcode example",
			words: []string{"Hello", "Alaska", "Dad", "Peace"},
			want:  []string{"Alaska", "Dad"},
		},
		{
			name:  "all words valid",
			words: []string{"Alaska", "Dad", "qwerty", "type"},
			want:  []string{"Alaska", "Dad", "qwerty", "type"},
		},
		{
			name:  "all words invalid",
			words: []string{"Hello", "World", "Go"},
			want:  []string{},
		},
		{
			name:  "uppercase words",
			words: []string{"QWERTY", "ASDF", "ZXCV", "HELLO"},
			want:  []string{"QWERTY", "ASDF", "ZXCV"},
		},
		{
			name:  "mixed case",
			words: []string{"Dad", "Alaska", "Qwerty", "Hello"},
			want:  []string{"Dad", "Alaska", "Qwerty"},
		},
		{
			name:  "single character words",
			words: []string{"a", "Q", "z", "M"},
			want:  []string{"a", "Q", "z", "M"},
		},
		{
			name:  "empty input",
			words: []string{},
			want:  []string{},
		},
		{
			name:  "empty string",
			words: []string{""},
			want:  []string{},
		},
		{
			name:  "special characters",
			words: []string{"123", "hello!", "a-b", "@"},
			want:  []string{},
		},
		{
			name:  "repeated valid words",
			words: []string{"Dad", "Dad", "Alaska"},
			want:  []string{"Dad", "Dad", "Alaska"},
		},
		{
			name:  "different keyboard rows",
			words: []string{"qaz", "wsx", "edc", "rfv"},
			want:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FindWords500(tt.words)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"findWords(%v) = %v, want %v",
					tt.words,
					got,
					tt.want,
				)
			}
		})
	}
}
