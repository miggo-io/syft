// Package ar reads the members of an ar archive, the container format of .deb and .ipk packages.
//
// Derived from github.com/blakesmith/ar, Copyright (c) 2013 Blake Smith <blakesmith0@gmail.com>:
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.
package ar

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// GlobalHeader is the magic string every ar archive starts with.
const GlobalHeader = "!<arch>\n"

// a member header is fixed width: name (16), mtime (12), uid (6), gid (6), mode (8), size (10), end marker (2)
const (
	headerSize = 60
	nameEnd    = 16
	sizeStart  = 48
	sizeEnd    = 58
)

// Header describes one member of an archive.
type Header struct {
	Name string
	Size int64
}

// Reader gives sequential access to the members of an archive: Next moves to a member, Read reads its content.
type Reader struct {
	r         io.Reader
	remaining int64
	padding   int64
}

// NewReader returns a Reader for r, whose global header it skips.
func NewReader(r io.Reader) *Reader {
	// a short read surfaces as an error from the first Next
	_, _ = io.CopyN(io.Discard, r, int64(len(GlobalHeader)))
	return &Reader{r: r}
}

// Next skips what is left of the current member and returns the header of the next one, or io.EOF at the end.
func (rd *Reader) Next() (*Header, error) {
	skip := rd.remaining + rd.padding
	rd.remaining, rd.padding = 0, 0
	if _, err := io.CopyN(io.Discard, rd.r, skip); err != nil {
		return nil, err
	}

	buf := make([]byte, headerSize)
	if _, err := io.ReadFull(rd.r, buf); err != nil {
		return nil, err
	}

	sizeField := strings.TrimRight(string(buf[sizeStart:sizeEnd]), " ")
	size, err := strconv.ParseInt(sizeField, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid ar member size %q: %w", sizeField, err)
	}
	if size < 0 {
		return nil, fmt.Errorf("invalid ar member size %q: negative", sizeField)
	}

	rd.remaining = size
	rd.padding = size % 2 // members are aligned to an even offset
	return &Header{Name: strings.TrimRight(string(buf[:nameEnd]), " "), Size: size}, nil
}

// Read reads the content of the current member, returning io.EOF at its end.
func (rd *Reader) Read(b []byte) (int, error) {
	if rd.remaining == 0 {
		return 0, io.EOF
	}
	if int64(len(b)) > rd.remaining {
		b = b[:rd.remaining]
	}
	n, err := rd.r.Read(b)
	rd.remaining -= int64(n)
	return n, err
}
