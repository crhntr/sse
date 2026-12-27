package sse_test

import (
	"strings"
	"testing"

	"github.com/crhntr/sse"
)

func TestWriteEventStringData(t *testing.T) {
	for _, tt := range []struct {
		name, data, want string
	}{
		{"single line", "one", "data: one\n"},
		{"multiple lines", "one\ntwo", "data: one\ndata: two\n"},
		{"mixed endings", "one\r\ntwo\rthree", "data: one\ndata: two\ndata: three\n"},
		{"empty lines", "\none\n\ntwo\n", "data: \ndata: one\ndata: \ndata: two\ndata: \n"},
		{"empty message", "", "data: \n"},
		{"whitespace", "  one\n two ", "data:   one\ndata:  two \n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := sse.WriteEventString(&out, 7, "update", tt.data); err != nil {
				t.Fatal(err)
			}
			want := "id: 7\nevent: update\n" + tt.want + "\n"
			if got := out.String(); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
