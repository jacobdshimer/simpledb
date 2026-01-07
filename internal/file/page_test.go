package file

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestPage(t *testing.T) {
	p := NewPage(8)

	n, err := p.Write(0, []byte("aaaabbbb"))
	require.NoError(t, err)
	require.Equal(t, 8, n)

	dst := make([]byte, 8)
	n = p.Read(0, dst)
	require.Equal(t, 8, n)
	require.Equal(t, []byte("aaaabbbb"), dst)

	_, err = p.Write(0, []byte("thisisareallylongmessage"))
	require.Error(t, err)
	require.ErrorIs(t, err, ExceedsPageBounds)
}
