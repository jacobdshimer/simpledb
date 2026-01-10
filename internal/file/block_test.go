package file

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestBlockID(t *testing.T) {

	blk := NewBlockID("test", 0)
	require.Equal(t, 0, blk.number)

	blk.MoveToNext()
	require.Equal(t, 1, blk.number)
}
