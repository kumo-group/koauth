package service

var Service = &serviceGroup{}

type serviceGroup struct {
	User    UserService
	Email   EmailService
	Session SessionService
	App        AppService
	Permission PermissionService
	Grant      GrantService
	OAuth      OAuthService
	Token      TokenService
}

func init() {
	Service.User.Email = &Service.Email
	Service.User.Session = &Service.Session
}
