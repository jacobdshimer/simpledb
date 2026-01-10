package file_test

import (
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"simpledb/internal/file"
	"testing"
)

const (
	fName = "testfile"
)

var (
	tDir string
	m    *file.Manager
)

func TestManager(t *testing.T) {
	tDir = t.TempDir()
	m = file.NewManager(tDir, 8)

	blockZero := file.NewBlockID(fName, 0)
	blockOne := file.NewBlockID(fName, 1)

	index, err := m.GetIndex(blockZero)
	require.NoError(t, err)
	require.Equal(t, 0, index)

	// test writing to page 0
	testWrite(t, blockZero, "aaaabbbb")
	testRead(t, blockZero, "aaaabbbb")
	testContents(t, "aaaabbbb")

	index, err = m.GetIndex(blockZero)
	require.NoError(t, err)
	require.Equal(t, 1, index)

	// test writing to page 1
	testWrite(t, blockOne, "ccccdddd")
	testRead(t, blockOne, "ccccdddd")
	testContents(t, "aaaabbbbccccdddd")

	index, err = m.GetIndex(blockZero)
	require.NoError(t, err)
	require.Equal(t, 2, index)

	// test overwriting page 0
	testWrite(t, blockZero, "eeeeffff")
	testRead(t, blockZero, "eeeeffff")
	testContents(t, "eeeeffffccccdddd")

	err = m.Close()
	require.NoError(t, err)
}

func testWrite(t *testing.T, blockID *file.BlockID, contents string) {
	page := file.NewPage(m.BlockSize())
	n, err := page.Write(0, []byte(contents))

	require.NoError(t, err)
	require.Equal(t, len(contents), n)

	n, err = m.Write(blockID, page)
	require.NoError(t, err)
	require.Equal(t, len(page.Bytes()), n)
}

func testRead(t *testing.T, blockID *file.BlockID, contents string) {
	page := file.NewPage(m.BlockSize())
	n, err := m.Read(blockID, page)

	require.NoError(t, err)
	require.Equal(t, len(contents), n)
	require.Equal(t, page.Bytes(), []byte(contents))
}

func testContents(t *testing.T, expected string) {
	data, err := os.ReadFile(filepath.Join(tDir, fName))
	require.NoError(t, err)
	require.Equal(t, expected, string(data))
}
