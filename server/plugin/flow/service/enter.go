package service

var Service = new(service)

type service struct {
	Flow       FlowService
	Task       TaskService
	Grant      GrantService
	Config     ConfigService
	Version    VersionService
	Work       WorkService
	Delegation DelegationService
	Migration  MigrationService
	Notify     NotificationService
	Timeout    TimeoutService
	Checkup    CheckupService
}
