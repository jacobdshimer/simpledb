package wal

import (
	"encoding/binary"
	"github.com/stretchr/testify/require"
	"simpledb/internal/file"
	"testing"
)

const (
	fName = "testfile"
)

var (
	tDir string
	fm   *file.Manager
)

func TestManager(t *testing.T) {
	tDir = t.TempDir()
	fm = file.NewManager(tDir, 32)

	wm, err := NewManager(fm, fName)
	require.NoError(t, err)

	tr := NewLogRecord([]byte("aaaaaaaa"))
	for i := range 3 {
		lsn, err := wm.Log(tr)

		require.NoError(t, err)
		require.Equal(t, i+1, lsn)
	}
	err = wm.Flush()
	require.NoError(t, err)

	it, err := wm.Iterate()
	require.NoError(t, err)

	var iterations int
	for lr, err := range it {
		require.NoError(t, err)
		b := lr.bytes()

		offsetBytes := make([]byte, 4)
		copy(offsetBytes, b[:4])
		offset := binary.NativeEndian.Uint32(offsetBytes)

		require.Equal(t, uint32(8), offset)

		withoutOffset := make([]byte, 8)
		copy(withoutOffset, b[4:])
		require.Equal(t, []byte("aaaaaaaa"), withoutOffset)
		iterations++
	}
	require.Equal(t, 3, iterations)

	err = fm.Close()
	require.NoError(t, err)
}
