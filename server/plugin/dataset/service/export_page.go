package service

import (
	"context"
	"fmt"

	"github.com/kumo-group/koauth/plugin/dataset/model"
)

const maxExportPageSize = 1000

type exportPageSizeKey struct{}

// ExecuteExportPage is the server-side export path. It keeps Execute's Dataset
// authorization, DataScope, revision, timeout and MaxRows checks, while allowing
// bounded chunks larger than the public API's interactive page size.
func (s DatasetService) ExecuteExportPage(ctx context.Context, request model.ExecuteDataset, page, pageSize int) (model.DatasetResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > maxExportPageSize {
		pageSize = maxExportPageSize
	}
	request.Page, request.PageSize = page, pageSize
	return s.Execute(context.WithValue(ctx, exportPageSizeKey{}, pageSize), request)
}

type ExportBatchConsumer func(columns []model.Column, rows []map[string]any) error

// StreamExport executes a Dataset in bounded pages and immediately hands each
// batch to the caller. It never accumulates the complete export in Dataset.
func (s DatasetService) StreamExport(ctx context.Context, request model.ExecuteDataset, batchSize, maxRows int, consume ExportBatchConsumer) (int64, error) {
	if consume == nil {
		return 0, fmt.Errorf("导出消费函数不能为空")
	}
	if batchSize <= 0 || batchSize > maxExportPageSize {
		batchSize = maxExportPageSize
	}
	if maxRows <= 0 {
		return 0, fmt.Errorf("导出最大行数必须大于 0")
	}
	page := 1
	var written int64
	for {
		pageSize := batchSize
		remaining := int64(maxRows) - written
		if remaining <= 0 {
			return written, ErrDatasetExportLimit
		}
		if int64(pageSize) > remaining+1 {
			pageSize = int(remaining + 1)
		}
		result, err := s.ExecuteExportPage(ctx, request, page, pageSize)
		if err != nil {
			return written, err
		}
		if result.Truncated {
			return written, ErrDatasetExportLimit
		}
		if int64(len(result.Rows)) > remaining || (page == 1 && request.Mode != model.QueryModeAggregate && result.Total > int64(maxRows)) {
			return written, ErrDatasetExportLimit
		}
		if len(result.Rows) > 0 {
			if err = consume(result.Columns, result.Rows); err != nil {
				return written, err
			}
			written += int64(len(result.Rows))
		}
		if request.Mode == model.QueryModeAggregate || len(result.Rows) < pageSize || written >= result.Total {
			return written, nil
		}
		page++
	}
}

func exportPageSizeFromContext(ctx context.Context) int {
	value, _ := ctx.Value(exportPageSizeKey{}).(int)
	if value < 1 || value > maxExportPageSize {
		return 0
	}
	return value
}
