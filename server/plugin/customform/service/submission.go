package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/customform/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (s *formService) CreateSubmission(ctx context.Context, input model.SubmissionInput) (submission model.Submission, err error) {
	definition, err := s.GetDefinition(ctx, input.FormID)
	if err != nil {
		return submission, err
	}
	if definition.Status == model.StatusArchived {
		return submission, ErrArchived
	}
	if definition.CurrentVersionID == 0 {
		return submission, ErrNotPublished
	}
	if input.VersionID != definition.CurrentVersionID {
		return submission, ErrVersionOutdated
	}
	var version model.Version
	if err = global.KMA_DB.WithContext(ctx).Where("id = ? AND form_id = ?", input.VersionID, input.FormID).First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return submission, ErrVersionNotFound
		}
		return submission, err
	}
	if err = validateSubmission(version.Schema, input.Data); err != nil {
		return submission, err
	}
	payload, err := json.Marshal(input.Data)
	if err != nil {
		return submission, err
	}
	submission = model.Submission{
		FormID:        input.FormID,
		VersionID:     version.ID,
		VersionNumber: version.Version,
		Data:          datatypes.JSON(payload),
	}
	err = global.KMA_DB.WithContext(ctx).Create(&submission).Error
	return submission, err
}

func (s *formService) ListSubmissions(ctx context.Context, info model.SubmissionSearch) (list []model.Submission, total int64, err error) {
	if _, err = s.GetDefinition(ctx, info.FormID); err != nil {
		return nil, 0, err
	}
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&model.Submission{}).Where("form_id = ?", info.FormID)
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Order("id DESC").Find(&list).Error
	return list, total, err
}

func (s *formService) GetSubmission(ctx context.Context, formID, id uint) (submission model.Submission, err error) {
	if _, err = s.GetDefinition(ctx, formID); err != nil {
		return submission, err
	}
	err = global.KMA_DB.WithContext(ctx).Where("id = ? AND form_id = ?", id, formID).First(&submission).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return submission, ErrSubmissionNotFound
	}
	return submission, err
}

func (s *formService) ExportSubmissions(ctx context.Context, formID uint) (filename string, content []byte, err error) {
	definition, err := s.GetDefinition(ctx, formID)
	if err != nil {
		return "", nil, err
	}
	var versions []model.Version
	if err = global.KMA_DB.WithContext(ctx).Where("form_id = ?", formID).Order("version ASC").Find(&versions).Error; err != nil {
		return "", nil, err
	}
	var submissions []model.Submission
	if err = global.KMA_DB.WithContext(ctx).Where("form_id = ?", formID).Order("id ASC").Limit(100001).Find(&submissions).Error; err != nil {
		return "", nil, err
	}
	if len(submissions) > 100000 {
		return "", nil, fmt.Errorf("同步导出最多支持100000条记录，请缩小数据范围")
	}

	labels := make(map[string]string)
	keys := make([]string, 0)
	for _, version := range versions {
		var rules []map[string]any
		if decodeErr := decodeJSON(version.Schema, &rules); decodeErr != nil {
			return "", nil, decodeErr
		}
		fields, collectErr := collectFields(rules)
		if collectErr != nil {
			return "", nil, collectErr
		}
		for _, field := range fields {
			if _, exists := labels[field.Key]; exists {
				continue
			}
			labels[field.Key] = fieldLabel(field)
			keys = append(keys, field.Key)
		}
	}
	var buffer bytes.Buffer
	buffer.WriteString("\xEF\xBB\xBF")
	writer := csv.NewWriter(&buffer)
	header := []string{"提交ID", "版本", "提交时间", "提交人ID"}
	for _, key := range keys {
		header = append(header, labels[key])
	}
	if err = writer.Write(header); err != nil {
		return "", nil, err
	}
	for _, submission := range submissions {
		values := make(map[string]any)
		if unmarshalErr := json.Unmarshal(submission.Data, &values); unmarshalErr != nil {
			return "", nil, unmarshalErr
		}
		row := []string{
			strconv.FormatUint(uint64(submission.ID), 10),
			strconv.FormatUint(uint64(submission.VersionNumber), 10),
			submission.CreatedAt.Format("2006-01-02 15:04:05"),
			strconv.FormatUint(uint64(submission.CreatedBy), 10),
		}
		for _, key := range keys {
			row = append(row, csvCell(values[key]))
		}
		if err = writer.Write(row); err != nil {
			return "", nil, err
		}
	}
	writer.Flush()
	if err = writer.Error(); err != nil {
		return "", nil, err
	}
	return definition.Code + "-submissions.csv", buffer.Bytes(), nil
}

func csvCell(value any) string {
	if value == nil {
		return ""
	}
	var text string
	if typed, ok := value.(string); ok {
		text = typed
	} else {
		encoded, err := json.Marshal(value)
		if err != nil {
			text = fmt.Sprint(value)
		} else {
			text = string(encoded)
		}
	}
	trimmed := strings.TrimLeft(text, " \t\r\n")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + text
	}
	return text
}
