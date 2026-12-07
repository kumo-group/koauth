package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const reportAdminAuthorityID uint = 888

type reportPermission struct {
	CanView, CanEdit, CanManage, CanExport, CanSchedule bool
}

func permissionFromGrant(grant model.Grant) reportPermission {
	p := reportPermission{
		CanView: grant.CanView, CanEdit: grant.CanEdit, CanManage: grant.CanManage,
		CanExport: grant.CanExport, CanSchedule: grant.CanSchedule,
	}
	if p.CanManage {
		p.CanEdit, p.CanExport, p.CanSchedule = true, true, true
	}
	if p.CanEdit || p.CanExport || p.CanSchedule {
		p.CanView = true
	}
	return p
}

func applyPermission(report *model.Report, p reportPermission) {
	report.CanView, report.CanEdit, report.CanManage = p.CanView, p.CanEdit, p.CanManage
	report.CanExport, report.CanSchedule = p.CanExport, p.CanSchedule
}

func reportPermissionFor(ctx context.Context, db *gorm.DB, reportID uint) (reportPermission, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return reportPermission{}, ErrReportForbidden
	}
	if identity.IsSystem || identity.AuthorityID == reportAdminAuthorityID {
		return reportPermission{true, true, true, true, true}, nil
	}
	var grant model.Grant
	err := db.WithContext(ctx).Where("report_id = ? AND authority_id = ?", reportID, identity.AuthorityID).First(&grant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return reportPermission{}, ErrReportForbidden
	}
	if err != nil {
		return reportPermission{}, err
	}
	return permissionFromGrant(grant), nil
}

func createGrants(ctx context.Context, grants []model.GrantConfig) []model.GrantConfig {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil || identity.IsSystem || identity.AuthorityID == 0 {
		return grants
	}
	for i := range grants {
		if grants[i].AuthorityID == identity.AuthorityID {
			grants[i].CanView, grants[i].CanEdit, grants[i].CanManage = true, true, true
			grants[i].CanExport, grants[i].CanSchedule = true, true
			return grants
		}
	}
	return append(grants, model.GrantConfig{
		AuthorityID: identity.AuthorityID, CanView: true, CanEdit: true, CanManage: true,
		CanExport: true, CanSchedule: true,
	})
}

func normalizeGrants(grants *[]model.GrantConfig) error {
	limits := plugin.GetConfig()
	if len(*grants) > limits.MaxGrants {
		return fmt.Errorf("%w: 授权角色最多 %d 个", ErrReportLimit, limits.MaxGrants)
	}
	seen := make(map[uint]struct{}, len(*grants))
	out := make([]model.GrantConfig, 0, len(*grants))
	for _, grant := range *grants {
		if grant.AuthorityID == 0 {
			return validationError("报表授权角色 ID 不合法")
		}
		if _, exists := seen[grant.AuthorityID]; exists {
			return validationError(fmt.Sprintf("角色 %d 的报表授权重复", grant.AuthorityID))
		}
		seen[grant.AuthorityID] = struct{}{}
		if grant.CanManage {
			grant.CanEdit, grant.CanExport, grant.CanSchedule = true, true, true
		}
		if grant.CanEdit || grant.CanExport || grant.CanSchedule {
			grant.CanView = true
		}
		if grant.CanView {
			out = append(out, grant)
		}
	}
	*grants = out
	return nil
}

func validateGrantAuthorities(tx *gorm.DB, grants []model.Grant) error {
	if len(grants) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(grants))
	for _, grant := range grants {
		ids = append(ids, grant.AuthorityID)
	}
	var count int64
	if err := tx.Model(&system.SysAuthority{}).Where("authority_id IN ?", ids).Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return validationError("报表授权包含不存在或已删除的角色")
	}
	return nil
}

func replaceGrants(tx *gorm.DB, reportID uint, grants []model.Grant) error {
	if err := tx.Unscoped().Where("report_id = ?", reportID).Delete(&model.Grant{}).Error; err != nil {
		return err
	}
	for i := range grants {
		grants[i].ID, grants[i].ReportID = 0, reportID
	}
	if len(grants) == 0 {
		return nil
	}
	return tx.Create(&grants).Error
}
