package ar

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func member(name, size, body string) string {
	return fmt.Sprintf("%-16s%-12d%-6d%-6d%-8s%-10s`\n%s", name, 0, 0, 0, "100644", size, body)
}

func TestReader_ReadsMembers(t *testing.T) {
	rd := NewReader(strings.NewReader(GlobalHeader + member("one", "4", "abcd") + member("two", "0", "") + member("three", "2", "ef")))

	for _, want := range []struct{ name, body string }{{"one", "abcd"}, {"two", ""}, {"three", "ef"}} {
		h, err := rd.Next()
		require.NoError(t, err)
		assert.Equal(t, Header{Name: want.name, Size: int64(len(want.body))}, *h)
		body, err := io.ReadAll(rd)
		require.NoError(t, err)
		assert.Equal(t, want.body, string(body))
	}

	_, err := rd.Next()
	assert.ErrorIs(t, err, io.EOF)
}

func TestReader_OddSizePadding(t *testing.T) {
	archive := GlobalHeader + member("odd", "3", "abc\n") + member("next", "2", "de")

	for _, read := range []int{0, 1, 3} {
		t.Run(fmt.Sprintf("%d bytes read before Next", read), func(t *testing.T) {
			rd := NewReader(strings.NewReader(archive))
			_, err := rd.Next()
			require.NoError(t, err)
			_, err = io.CopyN(io.Discard, rd, int64(read))
			require.NoError(t, err)

			h, err := rd.Next()
			require.NoError(t, err)
			assert.Equal(t, "next", h.Name)
		})
	}
}

func TestReader_InvalidSizeIsError(t *testing.T) {
	for _, size := range []string{"-1", "-999999999", "", "abc", "0x10", "1 2"} {
		t.Run(fmt.Sprintf("%q", size), func(t *testing.T) {
			_, err := NewReader(strings.NewReader(GlobalHeader + member("bad", size, "abcd"))).Next()
			assert.ErrorContains(t, err, "invalid ar member size")
		})
	}
}

func TestReader_TruncatedInput(t *testing.T) {
	archive := GlobalHeader + member("one", "4", "abcd")

	tests := []struct {
		name  string
		input string
		want  error
	}{
		{"empty", "", io.EOF},
		{"global header only", GlobalHeader, io.EOF},
		{"inside a member header", archive[:len(GlobalHeader)+30], io.ErrUnexpectedEOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewReader(strings.NewReader(tt.input)).Next()
			assert.ErrorIs(t, err, tt.want)
		})
	}

	t.Run("inside a member body", func(t *testing.T) {
		rd := NewReader(strings.NewReader(archive[:len(archive)-2]))
		_, err := rd.Next()
		require.NoError(t, err)
		body, err := io.ReadAll(rd)
		require.NoError(t, err)
		assert.Equal(t, "ab", string(body))
		_, err = rd.Next()
		assert.ErrorIs(t, err, io.EOF)
	})
}
