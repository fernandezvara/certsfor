package badger

import (
	"context"
	"testing"

	"github.com/fernandezvara/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type item struct {
	Name string `json:"name"`
}

func TestRoundTrip(t *testing.T) {

	ctx := context.Background()
	dir := t.TempDir()

	s, err := Driver{}.Open(ctx, dir)
	require.NoError(t, err)

	assert.NoError(t, s.Ping(ctx))

	// empty collection / missing key
	_, err = s.GetAll(ctx, "col")
	assert.ErrorIs(t, err, rest.ErrNotFound)
	assert.ErrorIs(t, s.Get(ctx, "col", "a", &item{}), rest.ErrNotFound)

	require.NoError(t, s.Set(ctx, "col", "a", item{Name: "one"}))
	require.NoError(t, s.Set(ctx, "col", "b", item{Name: "two"}))
	require.NoError(t, s.Set(ctx, "other", "a", item{Name: "x"}))

	var got item
	require.NoError(t, s.Get(ctx, "col", "a", &got))
	assert.Equal(t, "one", got.Name)

	all, err := s.GetAll(ctx, "col")
	require.NoError(t, err)
	assert.Len(t, all, 2)

	// data survives close/reopen
	require.NoError(t, s.Close())
	s, err = Driver{}.Open(ctx, dir)
	require.NoError(t, err)
	defer s.Close()

	require.NoError(t, s.Get(ctx, "col", "b", &got))
	assert.Equal(t, "two", got.Name)

	ok, err := s.Delete(ctx, "col", "b")
	assert.True(t, ok)
	assert.NoError(t, err)
	ok, err = s.Delete(ctx, "col", "b")
	assert.False(t, ok)
	assert.ErrorIs(t, err, rest.ErrNotFound)
}
