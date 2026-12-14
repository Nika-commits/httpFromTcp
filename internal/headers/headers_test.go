package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParser(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\nFooFoo:      barbar    \r\n\r\n")

	n, done, err := headers.Parse(data)

	require.NoError(t, err)
	require.NotNil(t, headers)
	host, _ := headers.Get("host")
	foofoo, _ := headers.Get("FooFoo")
	misi, _ := headers.Get("Misi")

	assert.Equal(t, "localhost:42069", host)
	assert.Equal(t, "barbar", foofoo)
	assert.Equal(t, "", misi)
	assert.Equal(t, 50, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	//Test: Invalid Token
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Duplicate Key
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nHost: localhost:10882\r\nHost: localhost:10000 \r\n\r\n")
	n, done, err = headers.Parse(data)
	// require.Error(t, err)
	// assert.Equal(t, 0, n)
	host, _ = headers.Get("host")
	assert.Equal(t, "localhost:42069, localhost:10882, localhost:10000", host)
	assert.True(t, done)
}
