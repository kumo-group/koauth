package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/customform/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type formService struct{}

func (s *formService) CreateDefinition(ctx context.Context, input model.DefinitionInput) (definition model.Definition, err error) {
	schema, options, err := normalizeDefinition(input.Name, input.Code, input.Schema, input.Options)
	if err != nil {
		return definition, err
	}
	definition = model.Definition{
		Name:         strings.TrimSpace(input.Name),
		Code:         input.Code,
		Description:  strings.TrimSpace(input.Description),
		Status:       model.StatusDraft,
		DraftSchema:  datatypes.JSON(schema),
		DraftOptions: datatypes.JSON(options),
		Revision:     1,
	}
	err = global.KMA_DB.WithContext(ctx).Create(&definition).Error
	return definition, err
}

func (s *formService) UpdateDefinition(ctx context.Context, input model.DefinitionInput) (definition model.Definition, err error) {
	if input.ID == 0 || input.Revision == 0 {
		return definition, fmt.Errorf("缺少表单ID或修订号")
	}
	schema, options, err := normalizeDefinition(input.Name, input.Code, input.Schema, input.Options)
	if err != nil {
		return definition, err
	}
	db := global.KMA_DB.WithContext(ctx)
	if err = db.Where("id = ?", input.ID).First(&definition).Error; err != nil {
		return definition, mapDefinitionError(err)
	}
	if definition.Status == model.StatusArchived {
		return definition, ErrArchived
	}
	if input.Code != definition.Code {
		return definition, fmt.Errorf("表单编码创建后不能修改")
	}
	updates := map[string]any{
		"name":          strings.TrimSpace(input.Name),
		"description":   strings.TrimSpace(input.Description),
		"draft_schema":  datatypes.JSON(schema),
		"draft_options": datatypes.JSON(options),
		"revision":      gorm.Expr("revision + 1"),
	}
	result := db.Model(&model.Definition{}).
		Where("id = ? AND revision = ?", input.ID, input.Revision).
		Updates(updates)
	if result.Error != nil {
		return definition, result.Error
	}
	if result.RowsAffected == 0 {
		return definition, ErrRevisionConflict
	}
	err = db.Where("id = ?", input.ID).First(&definition).Error
	return definition, mapDefinitionError(err)
}

func (s *formService) GetDefinition(ctx context.Context, id uint) (definition model.Definition, err error) {
	err = global.KMA_DB.WithContext(ctx).Where("id = ?", id).First(&definition).Error
	return definition, mapDefinitionError(err)
}

func (s *formService) ListDefinitions(ctx context.Context, info model.DefinitionSearch) (list []model.DefinitionSummary, total int64, err error) {
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&model.Definition{})
	if keyword := strings.TrimSpace(info.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("name LIKE ? OR code LIKE ?", like, like)
	}
	if info.Status != "" {
		db = db.Where("status = ?", info.Status)
	}
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Select(
		"id", "created_at", "updated_at", "name", "code", "description", "status", "revision",
		"published_revision", "current_version_id", "current_version_number", "published_at",
	).Order("updated_at DESC").Scan(&list).Error
	return list, total, err
}

func (s *formService) Publish(ctx context.Context, input model.RevisionRequest) (version model.Version, err error) {
	if input.ID == 0 || input.Revision == 0 {
		return version, fmt.Errorf("缺少表单ID或修订号")
	}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var definition model.Definition
		if findErr := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", input.ID).First(&definition).Error; findErr != nil {
			return mapDefinitionError(findErr)
		}
		if definition.Status == model.StatusArchived {
			return ErrArchived
		}
		if definition.Revision != input.Revision {
			return ErrRevisionConflict
		}
		if _, _, validateErr := normalizeDefinition(definition.Name, definition.Code, definition.DraftSchema, definition.DraftOptions); validateErr != nil {
			return validateErr
		}
		var rules []map[string]any
		if decodeErr := decodeJSON(definition.DraftSchema, &rules); decodeErr != nil {
			return decodeErr
		}
		fields, collectErr := collectFields(rules)
		if collectErr != nil {
			return collectErr
		}
		if len(fields) == 0 {
			return fmt.Errorf("至少添加一个表单字段后才能发布")
		}

		var maxVersion uint
		if maxErr := tx.Model(&model.Version{}).Where("form_id = ?", definition.ID).
			Select("COALESCE(MAX(version), 0)").Scan(&maxVersion).Error; maxErr != nil {
			return maxErr
		}
		now := time.Now()
		version = model.Version{
			FormID:         definition.ID,
			Version:        maxVersion + 1,
			SourceRevision: definition.Revision,
			Schema:         append(datatypes.JSON(nil), definition.DraftSchema...),
			Options:        append(datatypes.JSON(nil), definition.DraftOptions...),
			Checksum:       versionChecksum(definition.DraftSchema, definition.DraftOptions),
			PublishedAt:    now,
		}
		if createErr := tx.Create(&version).Error; createErr != nil {
			return createErr
		}
		updates := map[string]any{
			"status":                 model.StatusPublished,
			"published_revision":     definition.Revision,
			"current_version_id":     version.ID,
			"current_version_number": version.Version,
			"published_at":           now,
		}
		return tx.Model(&model.Definition{}).Where("id = ? AND revision = ?", definition.ID, definition.Revision).Updates(updates).Error
	})
	return version, err
}

func (s *formService) ListVersions(ctx context.Context, formID uint) (versions []model.Version, err error) {
	if _, err = s.GetDefinition(ctx, formID); err != nil {
		return nil, err
	}
	err = global.KMA_DB.WithContext(ctx).Where("form_id = ?", formID).Order("version DESC").Find(&versions).Error
	return versions, err
}

func (s *formService) ActivateVersion(ctx context.Context, input model.ActivateVersionRequest) (definition model.Definition, err error) {
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if findErr := tx.Where("id = ?", input.ID).First(&definition).Error; findErr != nil {
			return mapDefinitionError(findErr)
		}
		if definition.Status == model.StatusArchived {
			return ErrArchived
		}
		var version model.Version
		if findErr := tx.Where("id = ? AND form_id = ?", input.VersionID, input.ID).First(&version).Error; findErr != nil {
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				return ErrVersionNotFound
			}
			return findErr
		}
		now := time.Now()
		updates := map[string]any{
			"status":                 model.StatusPublished,
			"published_revision":     version.SourceRevision,
			"current_version_id":     version.ID,
			"current_version_number": version.Version,
			"published_at":           now,
		}
		if updateErr := tx.Model(&model.Definition{}).Where("id = ?", input.ID).Updates(updates).Error; updateErr != nil {
			return updateErr
		}
		return tx.Where("id = ?", input.ID).First(&definition).Error
	})
	return definition, err
}

func (s *formService) Archive(ctx context.Context, input model.RevisionRequest) error {
	result := global.KMA_DB.WithContext(ctx).Model(&model.Definition{}).
		Where("id = ? AND revision = ? AND status <> ?", input.ID, input.Revision, model.StatusArchived).
		Updates(map[string]any{"status": model.StatusArchived, "revision": gorm.Expr("revision + 1")})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRevisionConflict
	}
	return nil
}

func (s *formService) GetRuntimeForm(ctx context.Context, id, versionID uint) (runtime model.RuntimeForm, err error) {
	definition, err := s.GetDefinition(ctx, id)
	if err != nil {
		return runtime, err
	}
	if versionID == 0 && definition.Status == model.StatusArchived {
		return runtime, ErrArchived
	}
	if versionID == 0 && definition.CurrentVersionID == 0 {
		return runtime, ErrNotPublished
	}
	if versionID == 0 {
		versionID = definition.CurrentVersionID
	}
	var version model.Version
	err = global.KMA_DB.WithContext(ctx).Where("id = ? AND form_id = ?", versionID, definition.ID).First(&version).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return runtime, ErrVersionNotFound
		}
		return runtime, err
	}
	return model.RuntimeForm{
		ID:          definition.ID,
		Name:        definition.Name,
		Code:        definition.Code,
		Description: definition.Description,
		Version:     version,
	}, nil
}

// ValidateFlowVersion checks whether a version can be attached to a new flow definition.
func (s *formService) ValidateFlowVersion(ctx context.Context, formID, versionID uint) (model.Version, error) {
	if formID == 0 || versionID == 0 {
		return model.Version{}, fmt.Errorf("表单引用缺少formID或versionID")
	}
	definition, err := s.GetDefinition(ctx, formID)
	if err != nil {
		return model.Version{}, err
	}
	if definition.Status == model.StatusArchived {
		return model.Version{}, ErrArchived
	}
	var version model.Version
	err = global.KMA_DB.WithContext(ctx).Where("id = ? AND form_id = ?", versionID, formID).First(&version).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Version{}, ErrVersionNotFound
	}
	return version, err
}

// ValidateFlowSubmission validates one flow step payload against its immutable form version.
func (s *formService) ValidateFlowSubmission(ctx context.Context, formID, versionID uint, payload []byte) error {
	if formID == 0 || versionID == 0 {
		return fmt.Errorf("表单引用缺少formID或versionID")
	}
	var version model.Version
	if err := global.KMA_DB.WithContext(ctx).Where("id = ? AND form_id = ?", versionID, formID).First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrVersionNotFound
		}
		return err
	}
	data := map[string]any{}
	if len(payload) > 0 {
		if err := decodeJSON(payload, &data); err != nil {
			return fmt.Errorf("表单数据必须是JSON对象: %w", err)
		}
	}
	var rules []map[string]any
	if err := decodeJSON(version.Schema, &rules); err != nil {
		return err
	}
	fields, err := collectFields(rules)
	if err != nil {
		return err
	}
	formData := make(map[string]any, len(fields))
	for _, field := range fields {
		if value, exists := data[field.Key]; exists {
			formData[field.Key] = value
		}
	}
	return validateSubmission(version.Schema, formData)
}

func versionChecksum(schema, options []byte) string {
	hash := sha256.New()
	_, _ = hash.Write(schema)
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write(options)
	return hex.EncodeToString(hash.Sum(nil))
}

func mapDefinitionError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrDefinitionNotFound
	}
	return err
}
