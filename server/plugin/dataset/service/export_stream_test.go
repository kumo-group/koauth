package service

import (
	"context"
	"testing"

	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model/request"
	datasetRes "github.com/kumo-group/koauth/plugin/dataset/model/response"
	"github.com/stretchr/testify/require"
)

func TestStreamExportRejectsInvalidConsumerAndLimit(t *testing.T) {
	_, err := (DatasetService{}).StreamExport(context.Background(), datasetReq.ExecuteDataset{}, 100, 100, nil)
	require.Error(t, err)
	consumer := func([]datasetRes.Column, []map[string]any) error { return nil }
	_, err = (DatasetService{}).StreamExport(context.Background(), datasetReq.ExecuteDataset{}, 100, 0, consumer)
	require.Error(t, err)
}
