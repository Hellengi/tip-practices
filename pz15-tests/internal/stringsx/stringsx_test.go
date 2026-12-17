package stringsx

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	cases := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{"empty string", "", 5, ""},
		{"max is zero", "hello", 0, ""},
		{"max is negative", "hello", -3, ""},
		{"max equals length", "hello", 5, "hello"},
		{"max greater than length", "hello", 10, "hello"},
		{"string is cut", "hello", 2, "he"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, Clip(c.s, c.max))
			assert.Equal(t, c.want, ClipRunes(c.s, c.max))
		})
	}
}

func TestClip_Cyrillic(t *testing.T) {
	assert.False(t, utf8.ValidString(Clip("привет", 3)))
	assert.Equal(t, "при", ClipRunes("привет", 3))
}
