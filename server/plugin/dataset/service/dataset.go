package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kumo-group/koauth/core/global"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	"github.com/kumo-group/koauth/plugin/dataset/model"
	"gorm.io/gorm"
)

type DatasetService struct{}

func (s DatasetService) Create(ctx context.Context, input model.SaveDataset) (dataset model.Dataset, err error) {
	input, err = normalizeAndValidateSave(input)
	if err != nil {
		return dataset, err
	}
	if global.KMA_DB == nil {
		return dataset, fmt.Errorf("数据库尚未初始化")
	}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		dataset = model.Dataset{
			Name:        input.Name,
			Code:        input.Code,
			Description: input.Description,
			Status:      input.Status,
		}
		if err := tx.Create(&dataset).Error; err != nil {
			return err
		}
		revision := revisionFromRequest(dataset.ID, 1, input)
		if err := tx.Create(&revision).Error; err != nil {
			return err
		}
		if joins := joinsFromRequest(revision.ID, input.Source.Joins); len(joins) > 0 {
			if err := tx.Create(&joins).Error; err != nil {
				return err
			}
		}
		fields := fieldsFromRequest(revision.ID, input.Fields)
		if len(fields) > 0 {
			if err := tx.Create(&fields).Error; err != nil {
				return err
			}
		}
		parameters := parametersFromRequest(revision.ID, input.Parameters)
		if len(parameters) > 0 {
			if err := tx.Create(&parameters).Error; err != nil {
				return err
			}
		}
		if err := replaceGrants(tx, dataset.ID, input.Grants); err != nil {
			return err
		}
		dataset.DraftRevisionID = &revision.ID
		return tx.Model(&dataset).Update("draft_revision_id", revision.ID).Error
	})
	return dataset, err
}

func (s DatasetService) Update(ctx context.Context, input model.SaveDataset) (dataset model.Dataset, err error) {
	if input.ID == 0 {
		return dataset, fmt.Errorf("数据集 ID 不能为空")
	}
	input, err = normalizeAndValidateSave(input)
	if err != nil {
		return dataset, err
	}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&dataset, input.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrDatasetNotFound
			}
			return err
		}
		if dataset.Code != input.Code {
			return fmt.Errorf("已创建的数据集不能修改 Code")
		}
		if dataset.DraftRevisionID == nil {
			return fmt.Errorf("数据集没有可编辑草稿")
		}
		updates := map[string]any{
			"name": input.Name, "description": input.Description, "status": input.Status,
		}
		if err := tx.Model(&dataset).Updates(updates).Error; err != nil {
			return err
		}
		revisionUpdates := map[string]any{
			"type": input.Type, "connection_alias": input.Source.ConnectionAlias,
			"table_name": input.Source.TableName, "sql": input.Source.SQL,
			"cache_enabled": input.Source.CacheEnabled, "cache_ttl": input.Source.CacheTTL,
			"timeout": input.Source.Timeout, "max_rows": input.Source.MaxRows,
		}
		if err := tx.Model(&model.DatasetRevision{}).Where("id = ? AND published_at IS NULL", *dataset.DraftRevisionID).Updates(revisionUpdates).Error; err != nil {
			return err
		}
		if err := replaceJoins(tx, *dataset.DraftRevisionID, input.Source.Joins); err != nil {
			return err
		}
		if err := tx.Unscoped().Where("revision_id = ?", *dataset.DraftRevisionID).Delete(&model.DatasetField{}).Error; err != nil {
			return err
		}
		if fields := fieldsFromRequest(*dataset.DraftRevisionID, input.Fields); len(fields) > 0 {
			if err := tx.Create(&fields).Error; err != nil {
				return err
			}
		}
		if err := tx.Unscoped().Where("revision_id = ?", *dataset.DraftRevisionID).Delete(&model.DatasetParameter{}).Error; err != nil {
			return err
		}
		if parameters := parametersFromRequest(*dataset.DraftRevisionID, input.Parameters); len(parameters) > 0 {
			if err := tx.Create(&parameters).Error; err != nil {
				return err
			}
		}
		return replaceGrants(tx, dataset.ID, input.Grants)
	})
	return dataset, err
}

func (s DatasetService) Publish(ctx context.Context, datasetID uint) (dataset model.Dataset, err error) {
	if global.KMA_DB == nil {
		return dataset, fmt.Errorf("数据库尚未初始化")
	}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&dataset, datasetID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrDatasetNotFound
			}
			return err
		}
		if dataset.DraftRevisionID == nil {
			return fmt.Errorf("数据集没有可发布的草稿")
		}
		var draft model.DatasetRevision
		if err := tx.Preload("Fields").Preload("Parameters").Preload("Joins").First(&draft, *dataset.DraftRevisionID).Error; err != nil {
			return err
		}
		if len(draft.Fields) == 0 {
			return fmt.Errorf("发布前必须配置字段")
		}
		now := time.Now()
		if err := tx.Model(&draft).Update("published_at", now).Error; err != nil {
			return err
		}
		next := draft
		next.KMA_MODEL = pgorm.KMA_MODEL{}
		next.Revision = draft.Revision + 1
		next.PublishedAt = nil
		next.Fields = nil
		next.Parameters = nil
		next.Joins = nil
		if err := tx.Create(&next).Error; err != nil {
			return err
		}
		if err := tx.Create(cloneFields(next.ID, draft.Fields)).Error; err != nil {
			return err
		}
		if len(draft.Parameters) > 0 {
			if err := tx.Create(cloneParameters(next.ID, draft.Parameters)).Error; err != nil {
				return err
			}
		}
		if len(draft.Joins) > 0 {
			if err := tx.Create(cloneJoins(next.ID, draft.Joins)).Error; err != nil {
				return err
			}
		}
		dataset.PublishedRevisionID = &draft.ID
		dataset.DraftRevisionID = &next.ID
		return tx.Model(&dataset).Updates(map[string]any{
			"published_revision_id": draft.ID,
			"draft_revision_id":     next.ID,
		}).Error
	})
	return dataset, err
}

func (s DatasetService) Get(ctx context.Context, id uint) (detail model.DatasetDetail, err error) {
	err = global.KMA_DB.WithContext(ctx).First(&detail.Dataset, id).Error
	if err != nil {
		return detail, err
	}
	if detail.Dataset.DraftRevisionID != nil {
		var revision model.DatasetRevision
		if err = global.KMA_DB.WithContext(ctx).Preload("Fields").Preload("Parameters").Preload("Joins", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort ASC, id ASC")
		}).First(&revision, *detail.Dataset.DraftRevisionID).Error; err != nil {
			return detail, err
		}
		detail.Revision = &revision
	}
	err = global.KMA_DB.WithContext(ctx).Where("dataset_id = ?", id).Order("authority_id").Find(&detail.Grants).Error
	return detail, err
}

func revisionFromRequest(datasetID uint, revision int, input model.SaveDataset) model.DatasetRevision {
	return model.DatasetRevision{
		DatasetID:       datasetID,
		Revision:        revision,
		Type:            input.Type,
		ConnectionAlias: input.Source.ConnectionAlias,
		SourceTable:     input.Source.TableName,
		SQL:             input.Source.SQL,
		CacheEnabled:    input.Source.CacheEnabled,
		CacheTTL:        input.Source.CacheTTL,
		Timeout:         input.Source.Timeout,
		MaxRows:         input.Source.MaxRows,
	}
}

func fieldsFromRequest(revisionID uint, fields []model.FieldConfig) []model.DatasetField {
	result := make([]model.DatasetField, 0, len(fields))
	for _, field := range fields {
		result = append(result, model.DatasetField{
			RevisionID: revisionID, Name: field.Name, Label: field.Label, Type: field.Type,
			SourceAlias: field.SourceAlias, SourceField: field.SourceField,
			OriginalType: field.OriginalType, Role: field.Role, DefaultAggregation: field.DefaultAggregation,
			Unit: field.Unit, TimeGrain: field.TimeGrain, Precision: field.Precision, Format: field.Format,
			Sort: field.Sort, Visible: field.Visible, Filterable: field.Filterable, Sortable: field.Sortable,
			Aggregatable: field.Aggregatable, Description: field.Description,
		})
	}
	return result
}

func joinsFromRequest(revisionID uint, joins []model.JoinConfig) []model.DatasetJoin {
	result := make([]model.DatasetJoin, 0, len(joins))
	for i, join := range joins {
		result = append(result, model.DatasetJoin{
			RevisionID:  revisionID,
			Type:        join.Type,
			SourceTable: join.TableName,
			Alias:       join.Alias,
			LeftSource:  join.LeftSource,
			LeftField:   join.LeftField,
			RightField:  join.RightField,
			Sort:        i,
		})
	}
	return result
}

func replaceJoins(tx *gorm.DB, revisionID uint, joins []model.JoinConfig) error {
	if err := tx.Unscoped().Where("revision_id = ?", revisionID).Delete(&model.DatasetJoin{}).Error; err != nil {
		return err
	}
	entities := joinsFromRequest(revisionID, joins)
	if len(entities) == 0 {
		return nil
	}
	return tx.Create(&entities).Error
}

func parametersFromRequest(revisionID uint, parameters []model.ParameterConfig) []model.DatasetParameter {
	result := make([]model.DatasetParameter, 0, len(parameters))
	for _, parameter := range parameters {
		result = append(result, model.DatasetParameter{
			RevisionID: revisionID, Name: parameter.Name, Label: parameter.Label, Type: parameter.Type,
			Field: parameter.Field, Operator: parameter.Operator,
			Required: parameter.Required, DefaultValue: parameter.DefaultValue, OptionsJSON: parameter.OptionsJSON,
			Description: parameter.Description, Sort: parameter.Sort,
		})
	}
	return result
}

func replaceGrants(tx *gorm.DB, datasetID uint, grants []model.GrantConfig) error {
	if err := tx.Unscoped().Where("dataset_id = ?", datasetID).Delete(&model.DatasetGrant{}).Error; err != nil {
		return err
	}
	entities := make([]model.DatasetGrant, 0, len(grants))
	seen := make(map[uint]struct{}, len(grants))
	for _, grant := range grants {
		if grant.AuthorityID == 0 {
			return fmt.Errorf("授权角色不能为空")
		}
		if _, exists := seen[grant.AuthorityID]; exists {
			return fmt.Errorf("角色 %d 重复授权", grant.AuthorityID)
		}
		seen[grant.AuthorityID] = struct{}{}
		entities = append(entities, model.DatasetGrant{
			DatasetID: datasetID, AuthorityID: grant.AuthorityID,
			CanDescribe: grant.CanDescribe, CanExecute: grant.CanExecute,
		})
	}
	if len(entities) == 0 {
		return nil
	}
	return tx.Create(&entities).Error
}

func cloneFields(revisionID uint, source []model.DatasetField) []model.DatasetField {
	result := make([]model.DatasetField, 0, len(source))
	for _, field := range source {
		field.KMA_MODEL = pgorm.KMA_MODEL{}
		field.RevisionID = revisionID
		result = append(result, field)
	}
	return result
}

func cloneParameters(revisionID uint, source []model.DatasetParameter) []model.DatasetParameter {
	result := make([]model.DatasetParameter, 0, len(source))
	for _, parameter := range source {
		parameter.KMA_MODEL = pgorm.KMA_MODEL{}
		parameter.RevisionID = revisionID
		result = append(result, parameter)
	}
	return result
}

func cloneJoins(revisionID uint, source []model.DatasetJoin) []model.DatasetJoin {
	result := make([]model.DatasetJoin, 0, len(source))
	for _, join := range source {
		join.KMA_MODEL = pgorm.KMA_MODEL{}
		join.RevisionID = revisionID
		result = append(result, join)
	}
	return result
}
