package main

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestChatLines(t *testing.T) {
	for _, end := range []string{"", "/quit\nignored\n"} {
		var got []string
		err := sendLines(strings.NewReader("\n"+strings.Repeat("a", maxLine+1)+"\nselam\nhello\n"+end), func(p []byte) error { got = append(got, string(p)); return nil })
		if err != nil || !slices.Equal(got, []string{"selam", "hello", ""}) {
			t.Fatal(got, err)
		}
	}
}

func TestChatQuotesControlBytesAndStopsOnEmptyFrame(t *testing.T) {
	var out bytes.Buffer
	msgs := []string{"hi\x1b[2J", "", "ignored"}
	err := receiveLines(&out, func() ([]byte, error) { s := msgs[0]; msgs = msgs[1:]; return []byte(s), nil })
	if err != nil || out.String() != "← \"hi\\x1b[2J\"\n" || len(msgs) != 1 {
		t.Fatal(out.String(), err)
	}
	if err := receiveLines(io.Discard, func() ([]byte, error) { return nil, io.ErrUnexpectedEOF }); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}
