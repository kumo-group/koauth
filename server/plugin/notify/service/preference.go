package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type preferenceService struct{}

// GetMy 读取当前用户的偏好与免打扰设置
func (s *preferenceService) GetMy(ctx context.Context, userID uint) (model.PreferenceView, error) {
	view := model.PreferenceView{Items: []model.Preference{}}
	db := global.KMA_DB.WithContext(ctx)
	if err := db.Where("user_id = ?", userID).Order("category asc, channel asc").Find(&view.Items).Error; err != nil {
		return view, err
	}
	var quiet model.QuietHours
	quietQuery := db.Model(new(model.QuietHours)).Where("user_id = ?", userID)
	var quietCount int64
	if err := quietQuery.Count(&quietCount).Error; err != nil {
		return view, err
	}
	runtime := RuntimeConfig()
	if quietCount == 0 {
		view.QuietStart = runtime.DefaultQuietStart
		view.QuietEnd = runtime.DefaultQuietEnd
		view.Timezone = runtime.DefaultTimezone
		return view, nil
	}
	result := quietQuery.Limit(1).Find(&quiet)
	if result.Error != nil {
		return view, result.Error
	}
	if result.RowsAffected == 0 {
		view.QuietStart = runtime.DefaultQuietStart
		view.QuietEnd = runtime.DefaultQuietEnd
		view.Timezone = runtime.DefaultTimezone
		return view, nil
	}
	view.QuietEnabled = quiet.Enabled
	view.QuietStart = quiet.Start
	view.QuietEnd = quiet.End
	view.Timezone = quiet.Timezone
	return view, nil
}

// UpdateMy 覆盖式保存当前用户的偏好与免打扰设置
func (s *preferenceService) UpdateMy(ctx context.Context, userID uint, input model.PreferenceUpdate) error {
	for _, item := range input.Items {
		if !model.IsValidCategory(item.Category) {
			return fmt.Errorf("%w: %s", ErrInvalidCategory, item.Category)
		}
		if !model.IsValidChannel(item.Channel) {
			return fmt.Errorf("%w: %s", ErrInvalidChannel, item.Channel)
		}
	}
	if input.QuietEnabled {
		if err := validateClock(input.QuietStart); err != nil {
			return fmt.Errorf("免打扰开始时间非法: %w", err)
		}
		if err := validateClock(input.QuietEnd); err != nil {
			return fmt.Errorf("免打扰结束时间非法: %w", err)
		}
	}
	timezone := strings.TrimSpace(input.Timezone)
	if timezone == "" {
		timezone = RuntimeConfig().DefaultTimezone
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return fmt.Errorf("时区[%s]无效: %w", timezone, err)
	}

	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range input.Items {
			record := model.Preference{UserID: userID, Category: item.Category, Channel: item.Channel, Enabled: item.Enabled}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}, {Name: "category"}, {Name: "channel"}},
				DoUpdates: clause.AssignmentColumns([]string{"enabled", "updated_at"}),
			}).Create(&record).Error; err != nil {
				return err
			}
		}
		quiet := model.QuietHours{
			UserID:   userID,
			Enabled:  input.QuietEnabled,
			Start:    strings.TrimSpace(input.QuietStart),
			End:      strings.TrimSpace(input.QuietEnd),
			Timezone: timezone,
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"enabled", "start", "end", "timezone", "updated_at"}),
		}).Create(&quiet).Error
	})
}

// preferenceMatrix 一次性把相关用户的偏好读出来，避免每个接收人一次查询
type preferenceMatrix struct {
	disabled map[uint]map[string]bool // userID → channel → 是否关闭
	quiet    map[uint]model.QuietHours
}

func loadPreferences(ctx context.Context, userIDs []uint, category string) (preferenceMatrix, error) {
	matrix := preferenceMatrix{disabled: map[uint]map[string]bool{}, quiet: map[uint]model.QuietHours{}}
	if len(userIDs) == 0 {
		return matrix, nil
	}
	db := global.KMA_DB.WithContext(ctx)
	var items []model.Preference
	if err := db.Where("user_id IN ? AND category = ?", userIDs, category).Find(&items).Error; err != nil {
		return matrix, err
	}
	for _, item := range items {
		if item.Enabled {
			continue
		}
		if matrix.disabled[item.UserID] == nil {
			matrix.disabled[item.UserID] = map[string]bool{}
		}
		matrix.disabled[item.UserID][item.Channel] = true
	}
	var quiets []model.QuietHours
	if err := db.Where("user_id IN ? AND enabled = ?", userIDs, true).Find(&quiets).Error; err != nil {
		return matrix, err
	}
	for _, quiet := range quiets {
		matrix.quiet[quiet.UserID] = quiet
	}
	return matrix, nil
}

// channelEnabled 用户是否接收该通道。未显式关闭即为接收。
func (m preferenceMatrix) channelEnabled(userID uint, channelCode string) bool {
	if channels, ok := m.disabled[userID]; ok {
		return !channels[channelCode]
	}
	return true
}

// quietUntil 计算免打扰的解除时刻。不在免打扰时段内返回 nil。
// 站内信不受影响，只有外发通道会被推迟——丢弃消息在审批场景里是事故。
func (m preferenceMatrix) quietUntil(userID uint, now time.Time) *time.Time {
	quiet, ok := m.quiet[userID]
	if !ok || !quiet.Enabled {
		return nil
	}
	return quietWindowEnd(quiet.Start, quiet.End, quiet.Timezone, now)
}

func quietWindowEnd(start, end, timezone string, now time.Time) *time.Time {
	startMinutes, err := clockMinutes(start)
	if err != nil {
		return nil
	}
	endMinutes, err := clockMinutes(end)
	if err != nil {
		return nil
	}
	if startMinutes == endMinutes {
		return nil
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = time.Local
	}
	local := now.In(location)
	current := local.Hour()*60 + local.Minute()

	inWindow := false
	if startMinutes < endMinutes {
		inWindow = current >= startMinutes && current < endMinutes
	} else {
		// 跨零点，例如 22:00 - 08:00
		inWindow = current >= startMinutes || current < endMinutes
	}
	if !inWindow {
		return nil
	}

	endTime := time.Date(local.Year(), local.Month(), local.Day(), endMinutes/60, endMinutes%60, 0, 0, location)
	if !endTime.After(local) {
		endTime = endTime.AddDate(0, 0, 1)
	}
	result := endTime.UTC()
	return &result
}

func clockMinutes(value string) (int, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, errors.New("时间需为 HH:MM 格式")
	}
	hour, err := strconv.Atoi(parts[0])
	if err != nil || hour < 0 || hour > 23 {
		return 0, errors.New("小时超出范围")
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return 0, errors.New("分钟超出范围")
	}
	return hour*60 + minute, nil
}

func validateClock(value string) error {
	_, err := clockMinutes(value)
	return err
}
