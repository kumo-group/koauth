package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/notify/model"
)

// ReceiverSpec 描述一组接收人。业务方用下面的构造器表达意图，
// 具体展开成哪些用户由 notify 负责。
type ReceiverSpec struct {
	Kind  string
	IDs   []uint
	Addrs []string
}

const (
	receiverKindUser       = "user"
	receiverKindRole       = "role"
	receiverKindDepartment = "department"
	receiverKindPosition   = "position"
	receiverKindEmail      = "email"
	receiverKindWebhook    = "webhook"
	receiverKindPhone      = "phone"
)

// Users 指定用户
func Users(ids ...uint) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindUser, IDs: ids}
}

// Roles 按角色展开为用户，含主角色与多角色关联
func Roles(ids ...uint) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindRole, IDs: ids}
}

// Departments 按部门展开为用户
func Departments(ids ...uint) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindDepartment, IDs: ids}
}

// Positions 按岗位展开为用户，岗位可跨部门
func Positions(ids ...uint) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindPosition, IDs: ids}
}

// Emails 直接指定邮箱地址，不要求是系统用户
func Emails(addrs ...string) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindEmail, Addrs: addrs}
}

// Phones 直接指定手机号
func Phones(addrs ...string) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindPhone, Addrs: addrs}
}

// Webhooks 直接指定 webhook 地址
func Webhooks(addrs ...string) ReceiverSpec {
	return ReceiverSpec{Kind: receiverKindWebhook, Addrs: addrs}
}

// resolvedReceivers 接收人解析结果
type resolvedReceivers struct {
	userIDs  []uint
	emails   []string
	phones   []string
	webhooks []string
}

func (r resolvedReceivers) empty() bool {
	return len(r.userIDs) == 0 && len(r.emails) == 0 && len(r.phones) == 0 && len(r.webhooks) == 0
}

func (r resolvedReceivers) count() int {
	return len(r.userIDs) + len(r.emails) + len(r.phones) + len(r.webhooks)
}

// resolveReceivers 把接收人声明展开为具体用户与地址
func resolveReceivers(ctx context.Context, specs []ReceiverSpec) (resolvedReceivers, error) {
	result := resolvedReceivers{}
	userSet := map[uint]struct{}{}
	emailSet := map[string]struct{}{}
	phoneSet := map[string]struct{}{}
	webhookSet := map[string]struct{}{}

	for _, spec := range specs {
		switch spec.Kind {
		case receiverKindUser:
			for _, id := range spec.IDs {
				if id != 0 {
					userSet[id] = struct{}{}
				}
			}
		case receiverKindRole:
			ids, err := usersByRole(ctx, spec.IDs)
			if err != nil {
				return result, err
			}
			for _, id := range ids {
				userSet[id] = struct{}{}
			}
		case receiverKindDepartment:
			ids, err := usersByRelation(ctx, new(system.SysUserDepartment), "sys_department_id", spec.IDs, "部门")
			if err != nil {
				return result, err
			}
			for _, id := range ids {
				userSet[id] = struct{}{}
			}
		case receiverKindPosition:
			ids, err := usersByRelation(ctx, new(system.SysUserPosition), "sys_position_id", spec.IDs, "岗位")
			if err != nil {
				return result, err
			}
			for _, id := range ids {
				userSet[id] = struct{}{}
			}
		case receiverKindEmail:
			collectAddrs(emailSet, spec.Addrs)
		case receiverKindPhone:
			collectAddrs(phoneSet, spec.Addrs)
		case receiverKindWebhook:
			collectAddrs(webhookSet, spec.Addrs)
		default:
			return result, fmt.Errorf("不支持的接收人类型[%s]", spec.Kind)
		}
	}

	result.userIDs = sortedUints(userSet)
	result.emails = sortedStrings(emailSet)
	result.phones = sortedStrings(phoneSet)
	result.webhooks = sortedStrings(webhookSet)
	return result, nil
}

func usersByRole(ctx context.Context, roleIDs []uint) ([]uint, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	db := global.KMA_DB.WithContext(ctx)
	var viaAuthority []uint
	if err := db.Model(new(system.SysUserAuthority)).
		Where("sys_authority_authority_id IN ?", roleIDs).
		Distinct("sys_user_id").
		Pluck("sys_user_id", &viaAuthority).Error; err != nil {
		return nil, fmt.Errorf("按角色查询接收人失败: %w", err)
	}
	var viaMain []uint
	if err := db.Model(new(system.SysUser)).
		Where("authority_id IN ?", roleIDs).
		Pluck("id", &viaMain).Error; err != nil {
		return nil, fmt.Errorf("按角色查询接收人失败: %w", err)
	}
	return append(viaAuthority, viaMain...), nil
}

func usersByRelation(ctx context.Context, table any, column string, ids []uint, label string) ([]uint, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var userIDs []uint
	if err := global.KMA_DB.WithContext(ctx).Model(table).
		Where(column+" IN ?", ids).
		Distinct("sys_user_id").
		Pluck("sys_user_id", &userIDs).Error; err != nil {
		return nil, fmt.Errorf("按%s查询接收人失败: %w", label, err)
	}
	return userIDs, nil
}

// userContacts 批量查询用户的邮箱与手机号，供邮件、短信通道寻址
type userContact struct {
	ID    uint
	Email string
	Phone string
}

func userContacts(ctx context.Context, userIDs []uint) (map[uint]userContact, error) {
	contacts := map[uint]userContact{}
	if len(userIDs) == 0 {
		return contacts, nil
	}
	var rows []userContact
	if err := global.KMA_DB.WithContext(ctx).Model(new(system.SysUser)).
		Select("id", "email", "phone").
		Where("id IN ?", userIDs).
		Find(&rows).Error; err != nil {
		return contacts, fmt.Errorf("查询用户联系方式失败: %w", err)
	}
	for _, row := range rows {
		contacts[row.ID] = row
	}
	return contacts, nil
}

// receiverKeyOf 生成投递去重键，与唯一索引配合保证同一消息同一通道同一接收人只有一条投递
func receiverKeyOf(receiverType string, userID uint, addr string) string {
	if receiverType == model.ReceiverUser {
		return fmt.Sprintf("user:%d", userID)
	}
	return receiverType + ":" + strings.ToLower(strings.TrimSpace(addr))
}

func collectAddrs(set map[string]struct{}, addrs []string) {
	for _, addr := range addrs {
		addr = strings.TrimSpace(addr)
		if addr != "" {
			set[addr] = struct{}{}
		}
	}
}

func sortedUints(set map[uint]struct{}) []uint {
	result := make([]uint, 0, len(set))
	for id := range set {
		result = append(result, id)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func sortedStrings(set map[string]struct{}) []string {
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
