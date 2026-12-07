package service

var Service = new(service)

type service struct {
	Dashboard DashboardService
	Config    ConfigService
}
