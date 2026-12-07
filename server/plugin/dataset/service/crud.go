package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	datasetReq "github.com/kumo-group/koauth/plugin/dataset/model"
	"gorm.io/gorm"
)

func (s DatasetService) List(ctx context.Context, info datasetReq.DatasetSearch) (list []model.Dataset, total int64, err error) {
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&model.Dataset{})
	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+strings.TrimSpace(info.Name)+"%")
	}
	if info.Code != "" {
		db = db.Where("code LIKE ?", "%"+strings.TrimSpace(info.Code)+"%")
	}
	if info.Status != "" {
		db = db.Where("status = ?", info.Status)
	}
	if info.Type != "" {
		db = db.Joins("JOIN kma_dataset_revisions dataset_revision ON dataset_revision.id = kma_datasets.draft_revision_id").
			Where("dataset_revision.type = ?", info.Type)
	}
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Preload("DraftRevision").Preload("PublishedRevision").Order("id DESC").Find(&list).Error
	return list, total, err
}

func (s DatasetService) Delete(ctx context.Context, id uint) error {
	result := global.KMA_DB.WithContext(ctx).Delete(&model.Dataset{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrDatasetNotFound
	}
	return nil
}

func (s DatasetService) UpdateFields(ctx context.Context, input datasetReq.UpdateFields) error {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		revisionID, err := findDraftRevisionID(tx, input.DatasetID)
		if err != nil {
			return err
		}
		var revision model.DatasetRevision
		if err = tx.Preload("Joins").Select("id", "type").First(&revision, revisionID).Error; err != nil {
			return err
		}
		fields, err := normalizeFieldConfigs(input.Fields, revision.Type, modelJoinAliases(revision.Joins))
		if err != nil {
			return err
		}
		input.Fields = fields
		if err = tx.Unscoped().Where("revision_id = ?", revisionID).Delete(&model.DatasetField{}).Error; err != nil {
			return err
		}
		entities := fieldsFromRequest(revisionID, input.Fields)
		if len(entities) == 0 {
			return nil
		}
		return tx.Create(&entities).Error
	})
}

func (s DatasetService) UpdateParameters(ctx context.Context, input datasetReq.UpdateParameters) error {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		revisionID, err := findDraftRevisionID(tx, input.DatasetID)
		if err != nil {
			return err
		}
		var revision model.DatasetRevision
		if err = tx.Preload("Fields").Select("id", "type", "sql").First(&revision, revisionID).Error; err != nil {
			return err
		}
		fields := make([]datasetReq.FieldConfig, 0, len(revision.Fields))
		for _, field := range revision.Fields {
			fields = append(fields, datasetReq.FieldConfig{Name: field.Name, Filterable: field.Filterable})
		}
		input.Parameters, err = normalizeParameterConfigs(input.Parameters, revision.Type, fields)
		if err != nil {
			return err
		}
		if revision.Type == model.DatasetTypeSQL {
			if err = validateSQLParameterSet(revision.SQL, input.Parameters); err != nil {
				return err
			}
		}
		if err = tx.Unscoped().Where("revision_id = ?", revisionID).Delete(&model.DatasetParameter{}).Error; err != nil {
			return err
		}
		parameters := parametersFromRequest(revisionID, input.Parameters)
		if len(parameters) == 0 {
			return nil
		}
		return tx.Create(&parameters).Error
	})
}

func (s DatasetService) UpdateGrants(ctx context.Context, input datasetReq.UpdateGrants) error {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dataset model.Dataset
		if err := tx.Select("id").First(&dataset, input.DatasetID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrDatasetNotFound
			}
			return err
		}
		return replaceGrants(tx, dataset.ID, input.Grants)
	})
}

func findDraftRevisionID(tx *gorm.DB, datasetID uint) (uint, error) {
	var dataset model.Dataset
	if err := tx.Select("id", "draft_revision_id").First(&dataset, datasetID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrDatasetNotFound
		}
		return 0, err
	}
	if dataset.DraftRevisionID == nil {
		return 0, fmt.Errorf("数据集没有可编辑草稿")
	}
	return *dataset.DraftRevisionID, nil
}
