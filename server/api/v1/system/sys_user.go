package system

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/pkg/gorm"
	systemSvc "github.com/kumo-group/koauth/service/system"
	"github.com/redis/go-redis/v9"
)

// Login
// @Tags     Base
// @Summary  用户登录
// @Produce   application/json
// @Param    data  body      systemReq.Login                                             true  "用户名, 密码, 验证码"
// @Success  200   {object}  common.Response{data=systemRes.LoginResponse,msg=string}  "返回包括用户信息,token,过期时间"
// @Router   /base/login [post]
func (b *BaseApi) Login(c *gin.Context) {
	var l systemReq.Login
	err := c.ShouldBindJSON(&l)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(l, common.LoginVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}

	cfg := securityConfigService.Current(c.Request.Context())

	// 1. 账号锁定检查
	if cfg.LockEnable && systemSvc.IsAccountLocked(c.Request.Context(), l.Username) {
		common.FailWithMessage("账号已锁定，请 "+strconv.Itoa(cfg.LockDuration)+" 分钟后再试", c)
		loginLogService.CreateLoginLog(c.Request.Context(), system.SysLoginLog{
			Username: l.Username, Ip: c.ClientIP(), Agent: c.Request.UserAgent(),
			Status: false, ErrorMessage: "账号已锁定",
		})
		return
	}

	// 2. 验证码检查（按 IP 计数）
	key := c.ClientIP()
	openCaptcha := cfg.CaptchaOpen
	openCaptchaTimeOut := cfg.CaptchaTimeout
	v, ok := global.KMA_CACHE.Get(key)
	if !ok {
		global.KMA_CACHE.Set(key, int64(1), time.Second*time.Duration(openCaptchaTimeOut))
	}
	var oc = openCaptcha == 0 || openCaptcha < interfaceToInt(v)
	if oc && (l.Captcha == "" || l.CaptchaId == "" || !store.Verify(l.CaptchaId, l.Captcha, true)) {
		global.KMA_CACHE.Increment(key, 1)
		common.FailWithMessage("验证码错误", c)
		loginLogService.CreateLoginLog(c.Request.Context(), system.SysLoginLog{
			Username: l.Username, Ip: c.ClientIP(), Agent: c.Request.UserAgent(),
			Status: false, ErrorMessage: "验证码错误",
		})
		return
	}

	// 3. 凭证校验
	u := &system.SysUser{Username: l.Username, Password: l.Password}
	user, err := userService.Login(c.Request.Context(), u)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("登陆失败! 用户名不存在或者密码错误!")
		global.KMA_CACHE.Increment(key, 1)
		systemSvc.RecordLoginFail(c.Request.Context(), l.Username, cfg)
		common.FailWithMessage("用户名不存在或者密码错误", c)
		loginLogService.CreateLoginLog(c.Request.Context(), system.SysLoginLog{
			Username: l.Username, Ip: c.ClientIP(), Agent: c.Request.UserAgent(),
			Status: false, ErrorMessage: "用户名不存在或者密码错误",
		})
		return
	}
	if user.Enable != 1 {
		logger.WithCtx(c.Request.Context()).Mod("biz").Error("登陆失败! 用户被禁止登录!")
		global.KMA_CACHE.Increment(key, 1)
		common.FailWithMessage("用户被禁止登录", c)
		loginLogService.CreateLoginLog(c.Request.Context(), system.SysLoginLog{
			Username: l.Username, Ip: c.ClientIP(), Agent: c.Request.UserAgent(),
			Status: false, ErrorMessage: "用户被禁止登录", UserID: user.ID,
		})
		return
	}

	// 4. 登录成功 清除失败计数与锁
	systemSvc.ClearLoginFail(c.Request.Context(), l.Username)

	// 5. 初始密码或密码过期检查
	needChange := systemSvc.ShouldForcePasswordChange(c.Request.Context(), *user, cfg, time.Now())
	b.TokenNext(c, *user, needChange)
}

// TokenNext 登录以后签发 jwt
func (b *BaseApi) TokenNext(c *gin.Context, user system.SysUser, mustChangePwd bool) {
	token, claims, err := systemReq.LoginTokenWithExpire(&user, mustChangePwd)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取token失败!")
		common.FailWithMessage("获取token失败", c)
		return
	}
	// 记录登录成功日志
	loginLogService.CreateLoginLog(c.Request.Context(), system.SysLoginLog{
		Username: user.Username, Ip: c.ClientIP(), Agent: c.Request.UserAgent(),
		Status: true, UserID: user.ID, ErrorMessage: "登录成功",
	})
	if !global.KMA_CONFIG.System.UseMultipoint {
		systemReq.SetToken(c, token, int(claims.RegisteredClaims.ExpiresAt.Unix()-time.Now().Unix()))
		common.OkWithDetailed(systemRes.LoginResponse{
			User:               user,
			Token:              token,
			ExpiresAt:          claims.RegisteredClaims.ExpiresAt.Unix() * 1000,
			NeedChangePassword: mustChangePwd,
		}, "登录成功", c)
		return
	}

	if jwtStr, err := jwtService.GetRedisJWT(c.Request.Context(), user.Username); err == redis.Nil {
		if err := systemReq.SetRedisJWT(token, user.Username); err != nil {
			logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置登录状态失败!")
			common.FailWithMessage("设置登录状态失败", c)
			return
		}
		systemReq.SetToken(c, token, int(claims.RegisteredClaims.ExpiresAt.Unix()-time.Now().Unix()))
		common.OkWithDetailed(systemRes.LoginResponse{
			User: user, Token: token,
			ExpiresAt:          claims.RegisteredClaims.ExpiresAt.Unix() * 1000,
			NeedChangePassword: mustChangePwd,
		}, "登录成功", c)
	} else if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置登录状态失败!")
		common.FailWithMessage("设置登录状态失败", c)
	} else {
		var blackJWT system.JwtBlacklist
		blackJWT.Jwt = jwtStr
		if err := jwtService.JsonInBlacklist(c.Request.Context(), blackJWT); err != nil {
			common.FailWithMessage("jwt作废失败", c)
			return
		}
		if err := systemReq.SetRedisJWT(token, user.GetUsername()); err != nil {
			common.FailWithMessage("设置登录状态失败", c)
			return
		}
		systemReq.SetToken(c, token, int(claims.RegisteredClaims.ExpiresAt.Unix()-time.Now().Unix()))
		common.OkWithDetailed(systemRes.LoginResponse{
			User: user, Token: token,
			ExpiresAt:          claims.RegisteredClaims.ExpiresAt.Unix() * 1000,
			NeedChangePassword: mustChangePwd,
		}, "登录成功", c)
	}
}

// Register
// @Tags     SysUser
// @Summary  用户注册账号
// @Produce   application/json
// @Param    data  body      systemReq.Register                                            true  "用户名, 昵称, 密码, 角色ID"
// @Success  200   {object}  common.Response{data=systemRes.SysUserResponse,msg=string}  "用户注册账号,返回包括用户信息"
// @Router   /user/admin_register [post]
func (b *BaseApi) Register(c *gin.Context) {
	var r systemReq.Register
	err := c.ShouldBindJSON(&r)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(r, common.RegisterVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err = system.ValidatePasswordComplexity(r.Password, securityConfigService.Current(c.Request.Context())); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	var authorities []system.SysAuthority
	for _, v := range r.AuthorityIds {
		authorities = append(authorities, system.SysAuthority{
			AuthorityId: v,
		})
	}
	user := &system.SysUser{Username: r.Username, NickName: r.NickName, Password: r.Password, HeaderImg: r.HeaderImg, AuthorityId: r.AuthorityId, Authorities: authorities, Enable: r.Enable, Phone: r.Phone, Email: r.Email}
	userReturn, err := userService.Register(c.Request.Context(), *user)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("注册失败!")
		common.FailWithDetailed(systemRes.SysUserResponse{User: userReturn}, "注册失败", c)
		return
	}
	common.OkWithDetailed(systemRes.SysUserResponse{User: userReturn}, "注册成功", c)
}

// ChangePassword
// @Tags      SysUser
// @Summary   用户修改密码
// @Security  ApiKeyAuth
// @Produce  application/json
// @Param     data  body      systemReq.ChangePasswordReq    true  "用户名, 原密码, 新密码"
// @Success   200   {object}  common.Response{msg=string}  "用户修改密码"
// @Router    /user/changePassword [post]
func (b *BaseApi) ChangePassword(c *gin.Context) {
	var req systemReq.ChangePasswordReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(req, common.ChangePasswordVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err = system.ValidatePasswordComplexity(req.NewPassword, securityConfigService.Current(c.Request.Context())); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	uid := systemReq.GetUserID(c)
	u := &system.SysUser{KMA_MODEL: gorm.KMA_MODEL{ID: uid}, Password: req.Password}
	err = userService.ChangePassword(c.Request.Context(), u, req.NewPassword)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("修改失败!")
		common.FailWithMessage("修改失败，原密码与当前账户不符", c)
		return
	}
	common.OkWithMessage("修改成功", c)
}

// GetUserList
// @Tags      SysUser
// @Summary   分页获取用户列表
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.GetUserList                                        true  "页码, 每页大小"
// @Success   200   {object}  common.Response{data=common.PageResult,msg=string}  "分页获取用户列表,返回包括列表,总数,页码,每页数量"
// @Router    /user/getUserList [post]
func (b *BaseApi) GetUserList(c *gin.Context) {
	var pageInfo systemReq.GetUserList
	err := c.ShouldBindJSON(&pageInfo)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(pageInfo, common.PageInfoVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := userService.GetUserInfoList(c.Request.Context(), pageInfo)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// SetUserAuthority
// @Tags      SysUser
// @Summary   更改用户权限
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SetUserAuth          true  "用户UUID, 角色ID"
// @Success   200   {object}  common.Response{msg=string}  "设置用户权限"
// @Router    /user/setUserAuthority [post]
func (b *BaseApi) SetUserAuthority(c *gin.Context) {
	var sua systemReq.SetUserAuth
	err := c.ShouldBindJSON(&sua)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if UserVerifyErr := common.Verify(sua, common.SetUserAuthorityVerify); UserVerifyErr != nil {
		common.FailWithMessage(UserVerifyErr.Error(), c)
		return
	}
	userID := systemReq.GetUserID(c)
	err = userService.SetUserAuthority(c.Request.Context(), userID, sua.AuthorityId)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("修改失败!")
		common.FailWithMessage(err.Error(), c)
		return
	}
	claims := systemReq.GetUserInfo(c)
	claims.AuthorityId = sua.AuthorityId
	token, err := systemReq.NewJWT().CreateToken(*claims)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("修改失败!")
		common.FailWithMessage(err.Error(), c)
		return
	}
	c.Header("new-token", token)
	c.Header("new-expires-at", strconv.FormatInt(claims.ExpiresAt.Unix(), 10))
	systemReq.SetToken(c, token, int(claims.ExpiresAt.Unix()-time.Now().Unix()))
	common.OkWithMessage("修改成功", c)
}

// SetUserAuthorities
// @Tags      SysUser
// @Summary   设置用户权限
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SetUserAuthorities   true  "用户UUID, 角色ID"
// @Success   200   {object}  common.Response{msg=string}  "设置用户权限"
// @Router    /user/setUserAuthorities [post]
func (b *BaseApi) SetUserAuthorities(c *gin.Context) {
	var sua systemReq.SetUserAuthorities
	err := c.ShouldBindJSON(&sua)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	authorityID := systemReq.GetUserAuthorityId(c)
	err = userService.SetUserAuthorities(c.Request.Context(), authorityID, sua.ID, sua.AuthorityIds)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("修改失败!")
		common.FailWithMessage("修改失败", c)
		return
	}
	common.OkWithMessage("修改成功", c)
}

// SetUserDepartments
// @Tags      SysUser
// @Summary   设置用户归属部门
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SetUserDepartments   true  "用户ID, 部门ID集合, 主部门ID"
// @Success   200   {object}  common.Response{msg=string}  "设置用户归属部门"
// @Router    /user/setUserDepartments [post]
func (b *BaseApi) SetUserDepartments(c *gin.Context) {
	var req systemReq.SetUserDepartments
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if req.ID == 0 {
		common.FailWithMessage("用户ID不能为空", c)
		return
	}
	if err := userService.SetUserDepartments(c.Request.Context(), req.ID, req.DeptIds, req.PrimaryDeptId); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置失败!")
		common.FailWithMessage("设置失败:"+err.Error(), c)
		return
	}
	common.OkWithMessage("设置成功", c)
}

// SetUserPositions
// @Tags      SysUser
// @Summary   设置用户岗位
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SetUserPositions     true  "用户ID, 岗位ID集合"
// @Success   200   {object}  common.Response{msg=string}  "设置用户岗位"
// @Router    /user/setUserPositions [post]
func (b *BaseApi) SetUserPositions(c *gin.Context) {
	var req systemReq.SetUserPositions
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if req.ID == 0 {
		common.FailWithMessage("用户ID不能为空", c)
		return
	}
	if err := userService.SetUserPositions(c.Request.Context(), req.ID, req.PositionIds); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置失败!")
		common.FailWithMessage("设置失败:"+err.Error(), c)
		return
	}
	common.OkWithMessage("设置成功", c)
}

// DeleteUser
// @Tags      SysUser
// @Summary   删除用户
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.GetById                true  "用户ID"
// @Success   200   {object}  common.Response{msg=string}  "删除用户"
// @Router    /user/deleteUser [delete]
func (b *BaseApi) DeleteUser(c *gin.Context) {
	var reqId common.GetById
	err := c.ShouldBindJSON(&reqId)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(reqId, common.IdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	jwtId := systemReq.GetUserID(c)
	if jwtId == uint(reqId.ID) {
		common.FailWithMessage("删除失败, 无法删除自己。", c)
		return
	}
	err = userService.DeleteUser(c.Request.Context(), reqId.ID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("删除失败!")
		common.FailWithMessage("删除失败", c)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// SetUserInfo
// @Tags      SysUser
// @Summary   设置用户信息
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysUser                                             true  "ID, 用户名, 昵称, 头像链接"
// @Success   200   {object}  common.Response{data=map[string]interface{},msg=string}  "设置用户信息"
// @Router    /user/setUserInfo [put]
func (b *BaseApi) SetUserInfo(c *gin.Context) {
	var user systemReq.ChangeUserInfo
	err := c.ShouldBindJSON(&user)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(user, common.IdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if len(user.AuthorityIds) != 0 {
		authorityID := systemReq.GetUserAuthorityId(c)
		err = userService.SetUserAuthorities(c.Request.Context(), authorityID, user.ID, user.AuthorityIds)
		if err != nil {
			logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置失败!")
			common.FailWithMessage("设置失败", c)
			return
		}
	}
	err = userService.SetUserInfo(c.Request.Context(), system.SysUser{
		KMA_MODEL: gorm.KMA_MODEL{
			ID: user.ID,
		},
		NickName:  user.NickName,
		HeaderImg: user.HeaderImg,
		Phone:     user.Phone,
		Email:     user.Email,
		Enable:    user.Enable,
	})
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置失败!")
		common.FailWithMessage("设置失败", c)
		return
	}
	common.OkWithMessage("设置成功", c)
}

// SetSelfInfo
// @Tags      SysUser
// @Summary   设置用户信息
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysUser                                             true  "ID, 用户名, 昵称, 头像链接"
// @Success   200   {object}  common.Response{data=map[string]interface{},msg=string}  "设置用户信息"
// @Router    /user/SetSelfInfo [put]
func (b *BaseApi) SetSelfInfo(c *gin.Context) {
	var user systemReq.ChangeUserInfo
	err := c.ShouldBindJSON(&user)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	user.ID = systemReq.GetUserID(c)
	err = userService.SetSelfInfo(c.Request.Context(), system.SysUser{
		KMA_MODEL: gorm.KMA_MODEL{
			ID: user.ID,
		},
		NickName:  user.NickName,
		HeaderImg: user.HeaderImg,
		Phone:     user.Phone,
		Email:     user.Email,
		Enable:    user.Enable,
	})
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置失败!")
		common.FailWithMessage("设置失败", c)
		return
	}
	common.OkWithMessage("设置成功", c)
}

// SetSelfSetting
// @Tags      SysUser
// @Summary   设置用户配置
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      map[string]interface{}  true  "用户配置数据"
// @Success   200   {object}  common.Response{data=map[string]interface{},msg=string}  "设置用户配置"
// @Router    /user/SetSelfSetting [put]
func (b *BaseApi) SetSelfSetting(c *gin.Context) {
	var req common.JSONMap
	err := c.ShouldBindJSON(&req)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}

	err = userService.SetSelfSetting(c.Request.Context(), req, systemReq.GetUserID(c))
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置失败!")
		common.FailWithMessage("设置失败", c)
		return
	}
	common.OkWithMessage("设置成功", c)
}

// GetUserInfo
// @Tags      SysUser
// @Summary   获取用户信息
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200  {object}  common.Response{data=map[string]interface{},msg=string}  "获取用户信息"
// @Router    /user/getUserInfo [get]
func (b *BaseApi) GetUserInfo(c *gin.Context) {
	uuid := systemReq.GetUserUuid(c)
	ReqUser, err := userService.GetUserInfo(c.Request.Context(), uuid)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(gin.H{"userInfo": ReqUser}, "获取成功", c)
}

// ResetPassword
// @Tags      SysUser
// @Summary   重置用户密码
// @Security  ApiKeyAuth
// @Produce  application/json
// @Param     data  body      system.SysUser                 true  "ID"
// @Success   200   {object}  common.Response{msg=string}  "重置用户密码"
// @Router    /user/resetPassword [post]
func (b *BaseApi) ResetPassword(c *gin.Context) {
	var rps systemReq.ResetPassword
	err := c.ShouldBindJSON(&rps)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err = system.ValidatePasswordComplexity(rps.Password, securityConfigService.Current(c.Request.Context())); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = userService.ResetPassword(c.Request.Context(), rps.ID, rps.Password)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("重置失败!")
		common.FailWithMessage("重置失败"+err.Error(), c)
		return
	}
	common.OkWithMessage("重置成功", c)
}
