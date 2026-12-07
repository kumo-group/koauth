package upload

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildFileHeaderStreamsLargeSource(t *testing.T) {
	payload := bytes.Repeat([]byte("report-data-"), 200000)
	source := filepath.Join(t.TempDir(), "report.bin")
	require.NoError(t, os.WriteFile(source, payload, 0o600))
	header, cleanup, err := BuildFileHeader(source, "report", "report.bin")
	require.NoError(t, err)
	defer cleanup()
	require.EqualValues(t, len(payload), header.Size)
	file, err := header.Open()
	require.NoError(t, err)
	defer file.Close()
	actual, err := io.ReadAll(file)
	require.NoError(t, err)
	require.Equal(t, payload, actual)
}
