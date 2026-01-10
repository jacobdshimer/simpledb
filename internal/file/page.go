package file

import (
	"encoding/binary"
	"errors"
)

var (
	ExceedsPageBounds = errors.New("data exceeds page bounds")
)

type Page struct {
	data []byte
}

func NewPage(size int) *Page {
	return &Page{make([]byte, size)}
}

// Read copies the data from the specified offset into the passed in bytes array
func (p *Page) Read(offset int, dst []byte) int {
	return copy(dst, p.data[offset:])
}

// Write copies the data into the page at the specified offset
func (p *Page) Write(offset int, data []byte) (int, error) {
	if offset+len(data) > len(p.data) {
		return 0, ExceedsPageBounds
	}

	n := copy(p.data[offset:], data)
	return n, nil
}

func (p *Page) WriteInt(offset int, data int) (int, error) {
	lengthBytes := make([]byte, 4)
	binary.NativeEndian.PutUint32(lengthBytes, uint32(data))
	return p.Write(offset, lengthBytes)
}

// Size returns the size of the page
func (p *Page) Size() int { return len(p.data) }

// Bytes returns the bytes in the page
func (p *Page) Bytes() []byte { return p.data }
