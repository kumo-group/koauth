package system

import (
	"context"
	"errors"
	"strconv"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/response"
	"github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

type AuthorityBtnService struct{}

var AuthorityBtnServiceApp = new(AuthorityBtnService)

func (a *AuthorityBtnService) GetAuthorityBtn(ctx context.Context, req request.SysAuthorityBtnReq) (res response.SysAuthorityBtnRes, err error) {
	var authorityBtn []system.SysAuthorityBtn
	err = global.KMA_DB.WithContext(ctx).Find(&authorityBtn, "authority_id = ? and sys_menu_id = ?", req.AuthorityId, req.MenuID).Error
	if err != nil {
		return
	}
	var selected []uint
	for _, v := range authorityBtn {
		selected = append(selected, v.SysBaseMenuBtnID)
	}
	res.Selected = selected
	return res, err
}

func (a *AuthorityBtnService) SetAuthorityBtn(ctx context.Context, actorID uint, req request.SysAuthorityBtnReq) error {
	return AuthorityPermissionServiceApp.SetDirectButtons(ctx, actorID, req.AuthorityId, req.MenuID, req.Selected)
}

func (a *AuthorityBtnService) CanRemoveAuthorityBtn(ctx context.Context, ID string) (err error) {
	id, err := strconv.ParseUint(ID, 10, 64)
	if err != nil {
		return err
	}
	if err = EnsurePermissionResourcesUnreferenced(ctx, global.KMA_DB, "button", []uint{uint(id)}); err != nil {
		return err
	}
	fErr := global.KMA_DB.WithContext(ctx).First(&system.SysAuthorityBtn{}, "sys_base_menu_btn_id = ?", ID).Error
	if errors.Is(fErr, gorm.ErrRecordNotFound) {
		return nil
	}
	return errors.New("此按钮正在被使用无法删除")
}
