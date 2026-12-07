package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExportPageSizeIsPrivateAndBounded(t *testing.T) {
	require.Zero(t, exportPageSizeFromContext(context.Background()))
	ctx := context.WithValue(context.Background(), exportPageSizeKey{}, 500)
	require.Equal(t, 500, exportPageSizeFromContext(ctx))
	ctx = context.WithValue(context.Background(), exportPageSizeKey{}, maxExportPageSize+1)
	require.Zero(t, exportPageSizeFromContext(ctx))
}
