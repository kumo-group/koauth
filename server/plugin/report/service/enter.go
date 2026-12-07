package service

type serviceGroup struct {
	Report ReportService
	Config ConfigService
}

var Service = new(serviceGroup)
