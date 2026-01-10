package wal

import (
	"encoding/binary"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestLogRecord(t *testing.T) {
	lr := NewLogRecord([]byte("hello world"))

	tl := lr.totalLength()
	require.Equal(t, len("hello world")+4, tl)

	b := lr.bytes()

	offsetBytes := make([]byte, 4)
	copy(offsetBytes, b[:4])
	offset := binary.NativeEndian.Uint32(offsetBytes)

	require.Equal(t, uint32(11), offset)

	withoutOffset := make([]byte, 11)
	copy(withoutOffset, b[4:])
	require.Equal(t, []byte("hello world"), withoutOffset)
}
