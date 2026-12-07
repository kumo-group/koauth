package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/gorm"
)

type inboxService struct{}

// inboxRow 收件箱联表查询的中间结果
type inboxRow struct {
	ID           uint
	MessageID    uint
	ReadAt       *time.Time
	RecalledAt   *time.Time
	CreatedAt    time.Time
	Category     string
	TemplateCode string
	Title        string
	Link         string
	Priority     string
	SenderID     uint
	BizType      string
	BizID        string
	Payload      []byte
}

func inboxQuery(ctx context.Context, userID uint) *gorm.DB {
	return global.KMA_DB.WithContext(ctx).
		Model(new(model.Delivery)).
		Joins("JOIN kma_notify_messages ON kma_notify_messages.id = kma_notify_deliveries.message_id AND kma_notify_messages.deleted_at IS NULL").
		Where("kma_notify_deliveries.channel = ?", model.ChannelInApp).
		Where("kma_notify_deliveries.receiver_id = ?", userID).
		Where("kma_notify_deliveries.status <> ?", model.DeliverySuppressed).
		// 已撤回且未读的条目直接不再出现在收件箱；已读的保留并在前端标注
		Where("kma_notify_deliveries.recalled_at IS NULL OR kma_notify_deliveries.read_at IS NOT NULL")
}

// List 我的站内信
func (s *inboxService) List(ctx context.Context, userID uint, search model.InboxSearch) ([]model.InboxItem, int64, error) {
	limit, offset := search.LimitOffset()
	db := inboxQuery(ctx, userID)
	if search.Category != "" {
		db = db.Where("kma_notify_messages.category = ?", search.Category)
	}
	if search.Unread != nil {
		if *search.Unread {
			db = db.Where("kma_notify_deliveries.read_at IS NULL")
		} else {
			db = db.Where("kma_notify_deliveries.read_at IS NOT NULL")
		}
	}
	if search.StartAt != nil {
		db = db.Where("kma_notify_deliveries.created_at >= ?", search.StartAt)
	}
	if search.EndAt != nil {
		db = db.Where("kma_notify_deliveries.created_at <= ?", search.EndAt)
	}
	if keyword := strings.TrimSpace(search.Keyword); keyword != "" {
		db = db.Where("kma_notify_messages.title LIKE ?", "%"+keyword+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}

	var rows []inboxRow
	err := db.Select(
		"kma_notify_deliveries.id AS id",
		"kma_notify_deliveries.message_id AS message_id",
		"kma_notify_deliveries.read_at AS read_at",
		"kma_notify_deliveries.recalled_at AS recalled_at",
		"kma_notify_deliveries.created_at AS created_at",
		"kma_notify_messages.category AS category",
		"kma_notify_messages.template_code AS template_code",
		"kma_notify_messages.title AS title",
		"kma_notify_messages.link AS link",
		"kma_notify_messages.priority AS priority",
		"kma_notify_messages.sender_id AS sender_id",
		"kma_notify_messages.biz_type AS biz_type",
		"kma_notify_messages.biz_id AS biz_id",
		"kma_notify_messages.payload AS payload",
	).Order("kma_notify_deliveries.id DESC").Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]model.InboxItem, 0, len(rows))
	templates := map[string]model.Template{}
	for _, row := range rows {
		item := model.InboxItem{
			ID: row.ID, MessageID: row.MessageID, Category: row.Category,
			TemplateCode: row.TemplateCode, Title: row.Title, Link: row.Link,
			Priority: row.Priority, SenderID: row.SenderID, BizType: row.BizType, BizID: row.BizID,
			ReadAt: row.ReadAt, RecalledAt: row.RecalledAt, CreatedAt: row.CreatedAt,
		}
		item.Body = renderInboxBody(ctx, templates, row)
		items = append(items, item)
	}
	return items, total, nil
}

// renderInboxBody 站内信正文按模板实时渲染，模板缺失时退化为标题，不让列表开天窗
func renderInboxBody(ctx context.Context, cache map[string]model.Template, row inboxRow) string {
	tpl, ok := cache[row.TemplateCode]
	if !ok {
		loaded, err := loadTemplateByCode(ctx, row.TemplateCode)
		if err != nil {
			return row.Title
		}
		cache[row.TemplateCode] = loaded
		tpl = loaded
	}
	content, err := renderTemplate(tpl, model.ChannelInApp, varsFromJSON(row.Payload))
	if err != nil || strings.TrimSpace(content.Body) == "" {
		return row.Title
	}
	return content.Body
}

// UnreadCount 未读数，总数与分类分组，供菜单角标消费
func (s *inboxService) UnreadCount(ctx context.Context, userID uint) (model.UnreadCount, error) {
	result := model.UnreadCount{Categories: map[string]int64{}}
	type groupRow struct {
		Category string
		Total    int64
	}
	var rows []groupRow
	err := inboxQuery(ctx, userID).
		Where("kma_notify_deliveries.read_at IS NULL").
		Select("kma_notify_messages.category AS category", "COUNT(*) AS total").
		Group("kma_notify_messages.category").
		Find(&rows).Error
	if err != nil {
		return result, err
	}
	for _, row := range rows {
		result.Categories[row.Category] = row.Total
		result.Total += row.Total
	}
	return result, nil
}

// MarkRead 标记已读，只能操作自己的站内信
func (s *inboxService) MarkRead(ctx context.Context, userID uint, ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, errors.New("请选择要标记的消息")
	}
	now := time.Now().UTC()
	result := global.KMA_DB.WithContext(ctx).Model(new(model.Delivery)).
		Where("id IN ? AND receiver_id = ? AND channel = ? AND read_at IS NULL", ids, userID, model.ChannelInApp).
		Update("read_at", now)
	return result.RowsAffected, result.Error
}

// MarkAllRead 全部已读，可按分类
func (s *inboxService) MarkAllRead(ctx context.Context, userID uint, category string) (int64, error) {
	now := time.Now().UTC()
	db := global.KMA_DB.WithContext(ctx).Model(new(model.Delivery)).
		Where("receiver_id = ? AND channel = ? AND read_at IS NULL", userID, model.ChannelInApp)
	if category != "" {
		db = db.Where("message_id IN (?)",
			global.KMA_DB.WithContext(ctx).Model(new(model.Message)).Select("id").Where("category = ?", category))
	}
	result := db.Update("read_at", now)
	return result.RowsAffected, result.Error
}

// Remove 移除自己的站内信，软删除保留投递审计
func (s *inboxService) Remove(ctx context.Context, userID uint, ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, errors.New("请选择要移除的消息")
	}
	result := global.KMA_DB.WithContext(ctx).
		Where("id IN ? AND receiver_id = ? AND channel = ?", ids, userID, model.ChannelInApp).
		Delete(new(model.Delivery))
	return result.RowsAffected, result.Error
}
