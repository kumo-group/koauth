package system

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/pkg/hashutil"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: Register
//@description: 用户注册
//@param: u model.SysUser
//@return: userInter system.SysUser, err error

type UserService struct{}

var UserServiceApp = new(UserService)

func (userService *UserService) Register(ctx context.Context, u system.SysUser) (userInter system.SysUser, err error) {
	var user system.SysUser
	if !errors.Is(global.KMA_DB.WithContext(ctx).Where("username = ?", u.Username).First(&user).Error, gorm.ErrRecordNotFound) { // 判断用户名是否注册
		return userInter, errors.New("用户名已注册")
	}
	// 否则 附加uuid 密码hash加密 注册
	cfg := (&SecurityConfigService{}).Current(ctx)
	u.MustChangePassword = cfg.ForceNewUserChangePassword
	u.Password = hashutil.BcryptHash(u.Password)
	u.UUID = uuid.New()
	now := time.Now()
	u.PasswordUpdatedAt = &now
	err = global.KMA_DB.WithContext(ctx).Create(&u).Error
	return u, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@author: [SliverHorn](https://github.com/SliverHorn)
//@function: Login
//@description: 用户登录
//@param: u *model.SysUser
//@return: err error, userInter *model.SysUser

func (userService *UserService) Login(ctx context.Context, u *system.SysUser) (userInter *system.SysUser, err error) {
	if nil == global.KMA_DB {
		return nil, fmt.Errorf("db not init")
	}

	var user system.SysUser
	err = global.KMA_DB.WithContext(ctx).Where("username = ?", u.Username).Preload("Authorities").Preload("Authority").Preload("Departments").Preload("Positions").Preload("Dept").First(&user).Error
	if err == nil {
		if ok := hashutil.BcryptCheck(u.Password, user.Password); !ok {
			return nil, errors.New("密码错误")
		}
		MenuServiceApp.UserAuthorityDefaultRouter(ctx, &user)
	}
	return &user, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: ChangePassword
//@description: 修改用户密码
//@param: u *model.SysUser, newPassword string
//@return: err error

func (userService *UserService) ChangePassword(ctx context.Context, u *system.SysUser, newPassword string) (err error) {
	var user system.SysUser
	err = global.KMA_DB.WithContext(ctx).Select("id, password").Where("id = ?", u.ID).First(&user).Error
	if err != nil {
		return err
	}
	if ok := hashutil.BcryptCheck(u.Password, user.Password); !ok {
		return errors.New("原密码错误")
	}
	pwd := hashutil.BcryptHash(newPassword)
	now := time.Now()
	err = global.KMA_DB.WithContext(ctx).Model(&user).Updates(map[string]interface{}{
		"password":             pwd,
		"password_updated_at":  now,
		"must_change_password": false,
	}).Error
	return err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetUserInfoList
//@description: 分页获取数据
//@param: info request.PageInfo
//@return: err error, list interface{}, total int64

func (userService *UserService) GetUserInfoList(ctx context.Context, info systemReq.GetUserList) (list interface{}, total int64, err error) {
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(&system.SysUser{})
	var userList []system.SysUser

	if info.NickName != "" {
		db = db.Where("nick_name LIKE ?", "%"+info.NickName+"%")
	}
	if info.Phone != "" {
		db = db.Where("phone LIKE ?", "%"+info.Phone+"%")
	}
	if info.Username != "" {
		db = db.Where("username LIKE ?", "%"+info.Username+"%")
	}
	if info.Email != "" {
		db = db.Where("email LIKE ?", "%"+info.Email+"%")
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	orderStr := "id desc"
	if info.OrderKey != "" {
		allowedOrders := map[string]bool{
			"id":        true,
			"username":  true,
			"nick_name": true,
			"phone":     true,
			"email":     true,
		}
		if allowedOrders[info.OrderKey] {
			orderStr = info.OrderKey
			if info.Desc {
				orderStr = info.OrderKey + " desc"
			}
		}
	}

	err = db.Limit(limit).Offset(offset).Order(orderStr).Preload("Authorities").Preload("Authority").Preload("Departments").Preload("Positions").Preload("Dept").Find(&userList).Error
	return userList, total, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetUserAuthority
//@description: 设置一个用户的权限
//@param: uuid uuid.UUID, authorityId string
//@return: err error

func (userService *UserService) SetUserAuthority(ctx context.Context, id uint, authorityId uint) (err error) {

	db := global.KMA_DB.WithContext(ctx)
	assignErr := db.Where("sys_user_id = ? AND sys_authority_authority_id = ?", id, authorityId).First(&system.SysUserAuthority{}).Error
	if errors.Is(assignErr, gorm.ErrRecordNotFound) {
		return errors.New("该用户无此角色")
	}
	if assignErr != nil {
		return fmt.Errorf("查询用户角色绑定失败: %w", assignErr)
	}

	var authority system.SysAuthority
	if err = db.Where("authority_id = ?", authorityId).First(&authority).Error; err != nil {
		return fmt.Errorf("查询目标角色失败: %w", err)
	}
	effective, err := loadRoleEffective(db, authorityId)
	if err != nil {
		return fmt.Errorf("解析角色有效权限失败: %w", err)
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return fmt.Errorf("读取权限资源目录失败: %w", err)
	}
	if _, valid, _ := permissionDefaultRouter(idx, effective, authority.DefaultRouter); !valid {
		return errors.New("找不到默认路由,无法切换本角色")
	}

	if err = db.Model(&system.SysUser{}).Where("id = ?", id).Update("authority_id", authorityId).Error; err != nil {
		return fmt.Errorf("更新用户当前角色失败: %w", err)
	}
	return nil
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetUserAuthorities
//@description: 设置一个用户的权限
//@param: id uint, authorityIds []string
//@return: err error

func (userService *UserService) SetUserAuthorities(ctx context.Context, adminAuthorityID, id uint, authorityIds []uint) (err error) {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user system.SysUser
		TxErr := tx.Where("id = ?", id).First(&user).Error
		if TxErr != nil {
			logger.WithCtx(ctx).Mod("biz").Debug(TxErr.Error())
			return errors.New("查询用户数据失败")
		}
		TxErr = tx.Delete(&[]system.SysUserAuthority{}, "sys_user_id = ?", id).Error
		if TxErr != nil {
			return TxErr
		}
		var useAuthority []system.SysUserAuthority
		for _, v := range authorityIds {
			e := AuthorityServiceApp.CheckAuthorityIDAuth(ctx, adminAuthorityID, v)
			if e != nil {
				return e
			}
			useAuthority = append(useAuthority, system.SysUserAuthority{
				SysUserId: id, SysAuthorityAuthorityId: v,
			})
		}
		TxErr = tx.Create(&useAuthority).Error
		if TxErr != nil {
			return TxErr
		}
		TxErr = tx.Model(&user).Update("authority_id", authorityIds[0]).Error
		if TxErr != nil {
			return TxErr
		}
		// 返回 nil 提交事务
		return nil
	})
}

// SetUserDepartments 设置用户归属部门(多部门)与主部门
// 可见范围由 deptIds 决定; 主部门(primaryDeptId)用于数据归属/盖章, 为空时取集合首个, 且必须落在归属集合内
func (userService *UserService) SetUserDepartments(ctx context.Context, id uint, deptIds []uint, primaryDeptId uint) (err error) {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user system.SysUser
		if txErr := tx.Where("id = ?", id).First(&user).Error; txErr != nil {
			logger.WithCtx(ctx).Mod("biz").Debug(txErr.Error())
			return errors.New("查询用户数据失败")
		}
		if txErr := tx.Delete(&[]system.SysUserDepartment{}, "sys_user_id = ?", id).Error; txErr != nil {
			return txErr
		}
		if len(deptIds) > 0 {
			records := make([]system.SysUserDepartment, 0, len(deptIds))
			for _, deptId := range deptIds {
				records = append(records, system.SysUserDepartment{SysUserId: id, SysDepartmentId: deptId})
			}
			if txErr := tx.Create(&records).Error; txErr != nil {
				return txErr
			}
		}
		// 计算主部门
		pid := primaryDeptId
		if pid == 0 && len(deptIds) > 0 {
			pid = deptIds[0]
		}
		if pid != 0 {
			inSet := false
			for _, deptId := range deptIds {
				if deptId == pid {
					inSet = true
					break
				}
			}
			if !inSet {
				return errors.New("主部门必须在归属部门范围内")
			}
		}
		return tx.Model(&system.SysUser{}).Where("id = ?", id).Update("dept_id", pid).Error
	})
}

// SetUserPositions 设置用户岗位(多岗位)
func (userService *UserService) SetUserPositions(ctx context.Context, id uint, positionIds []uint) (err error) {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if txErr := tx.Delete(&[]system.SysUserPosition{}, "sys_user_id = ?", id).Error; txErr != nil {
			return txErr
		}
		if len(positionIds) > 0 {
			records := make([]system.SysUserPosition, 0, len(positionIds))
			for _, positionId := range positionIds {
				records = append(records, system.SysUserPosition{SysUserId: id, SysPositionId: positionId})
			}
			if txErr := tx.Create(&records).Error; txErr != nil {
				return txErr
			}
		}
		return nil
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteUser
//@description: 删除用户
//@param: id float64
//@return: err error

func (userService *UserService) DeleteUser(ctx context.Context, id int) (err error) {
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).Delete(&system.SysUser{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&[]system.SysUserAuthority{}, "sys_user_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Delete(&[]system.SysUserDepartment{}, "sys_user_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Delete(&[]system.SysUserPosition{}, "sys_user_id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetUserInfo
//@description: 设置用户信息
//@param: reqUser model.SysUser
//@return: err error, user model.SysUser

func (userService *UserService) SetUserInfo(ctx context.Context, req system.SysUser) error {
	return global.KMA_DB.WithContext(ctx).Model(&system.SysUser{}).
		Select("updated_at", "nick_name", "header_img", "phone", "email", "enable").
		Where("id=?", req.ID).
		Updates(map[string]interface{}{
			"updated_at": time.Now(),
			"nick_name":  req.NickName,
			"header_img": req.HeaderImg,
			"phone":      req.Phone,
			"email":      req.Email,
			"enable":     req.Enable,
		}).Error
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetSelfInfo
//@description: 设置用户信息
//@param: reqUser model.SysUser
//@return: err error, user model.SysUser

func (userService *UserService) SetSelfInfo(ctx context.Context, req system.SysUser) error {
	return global.KMA_DB.WithContext(ctx).Model(&system.SysUser{}).
		Where("id=?", req.ID).
		Updates(req).Error
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetSelfSetting
//@description: 设置用户配置
//@param: req datatypes.JSON, uid uint
//@return: err error

func (userService *UserService) SetSelfSetting(ctx context.Context, req common.JSONMap, uid uint) error {
	return global.KMA_DB.WithContext(ctx).Model(&system.SysUser{}).Where("id = ?", uid).Update("origin_setting", req).Error
}

//@author: [piexlmax](https://github.com/piexlmax)
//@author: [SliverHorn](https://github.com/SliverHorn)
//@function: GetUserInfo
//@description: 获取用户信息
//@param: uuid uuid.UUID
//@return: err error, user system.SysUser

func (userService *UserService) GetUserInfo(ctx context.Context, uuid uuid.UUID) (user system.SysUser, err error) {
	var reqUser system.SysUser
	err = global.KMA_DB.WithContext(ctx).Preload("Authorities").Preload("Authority").Preload("Departments").Preload("Positions").Preload("Dept").First(&reqUser, "uuid = ?", uuid).Error
	if err != nil {
		return reqUser, err
	}
	// 为多部门解析 "公司/部门" 全路径, 供个人页「所属架构」展示; 失败不阻断用户信息返回
	if e := SysDepartmentServiceApp.FillNamePaths(ctx, reqUser.Departments); e != nil {
		logger.WithCtx(ctx).Mod("biz").Err(e).Warn("解析部门全路径失败")
	}
	MenuServiceApp.UserAuthorityDefaultRouter(ctx, &reqUser)
	return reqUser, err
}

//@author: [SliverHorn](https://github.com/SliverHorn)
//@function: FindUserById
//@description: 通过id获取用户信息
//@param: id int
//@return: err error, user *model.SysUser

func (userService *UserService) FindUserById(ctx context.Context, id int) (user *system.SysUser, err error) {
	var u system.SysUser
	err = global.KMA_DB.WithContext(ctx).Where("id = ?", id).First(&u).Error
	return &u, err
}

//@author: [SliverHorn](https://github.com/SliverHorn)
//@function: FindUserByUuid
//@description: 通过uuid获取用户信息
//@param: uuid string
//@return: err error, user *model.SysUser

func (userService *UserService) FindUserByUuid(ctx context.Context, uuid string) (user *system.SysUser, err error) {
	var u system.SysUser
	if err = global.KMA_DB.WithContext(ctx).Where("uuid = ?", uuid).First(&u).Error; err != nil {
		return &u, errors.New("用户不存在")
	}
	return &u, nil
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: ResetPassword
//@description: 修改用户密码
//@param: ID uint
//@return: err error

func (userService *UserService) ResetPassword(ctx context.Context, ID uint, password string) (err error) {
	now := time.Now()
	err = global.KMA_DB.WithContext(ctx).Model(&system.SysUser{}).Where("id = ?", ID).Updates(map[string]interface{}{
		"password":            hashutil.BcryptHash(password),
		"password_updated_at": now,
	}).Error
	return err
}
