package service

import (
	"context"
	"errors"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

func (s DatasetService) Describe(ctx context.Context, code string, revisionNumber int) (description model.DatasetDescription, err error) {
	var dataset model.Dataset
	if err = global.KMA_DB.WithContext(ctx).Where("code = ?", code).First(&dataset).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return description, ErrDatasetNotFound
		}
		return description, err
	}
	if dataset.Status != model.DatasetStatusEnabled {
		return description, ErrDatasetDisabled
	}
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return description, ErrDatasetForbidden
	}
	if !identity.IsSystem {
		var count int64
		if err = global.KMA_DB.WithContext(ctx).Model(&model.DatasetGrant{}).
			Where("dataset_id = ? AND authority_id = ? AND can_describe = ?", dataset.ID, identity.AuthorityID, true).
			Count(&count).Error; err != nil {
			return description, err
		}
		if count == 0 {
			return description, ErrDatasetForbidden
		}
	}
	if dataset.PublishedRevisionID == nil {
		return description, ErrDatasetNotPublished
	}
	var revision model.DatasetRevision
	query := global.KMA_DB.WithContext(ctx).
		Preload("Fields", func(db *gorm.DB) *gorm.DB { return db.Order("sort ASC, id ASC") }).
		Preload("Parameters", func(db *gorm.DB) *gorm.DB { return db.Order("sort ASC, id ASC") }).
		Where("dataset_id = ? AND published_at IS NOT NULL", dataset.ID)
	if revisionNumber > 0 {
		query = query.Where("revision = ?", revisionNumber)
	} else {
		query = query.Where("id = ?", *dataset.PublishedRevisionID)
	}
	if err = query.First(&revision).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return description, ErrDatasetNotPublished
		}
		return description, err
	}
	description = model.DatasetDescription{
		Code: dataset.Code, Name: dataset.Name, Revision: revision.Revision, Type: revision.Type,
		Columns: resultColumns(revision.Fields, nil), Parameters: descriptionParameters(revision.Parameters),
		Capabilities: model.Capabilities{
			Pagination:   revision.Type == model.DatasetTypeTable,
			Filter:       revision.Type == model.DatasetTypeTable,
			Sort:         revision.Type == model.DatasetTypeTable,
			Aggregate:    revision.Type == model.DatasetTypeTable,
			TimeGrain:    false,
			StreamExport: revision.Type == model.DatasetTypeTable,
		},
	}
	return description, nil
}

func descriptionParameters(parameters []model.DatasetParameter) []model.Parameter {
	result := make([]model.Parameter, 0, len(parameters))
	for _, parameter := range parameters {
		result = append(result, model.Parameter{
			Name: parameter.Name, Label: parameter.Label, Type: parameter.Type,
			Field: parameter.Field, Operator: parameter.Operator,
			Required: parameter.Required, DefaultValue: parameter.DefaultValue,
			OptionsJSON: parameter.OptionsJSON, Description: parameter.Description, Sort: parameter.Sort,
		})
	}
	return result
}
