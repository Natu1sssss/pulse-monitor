package service

import (
	"github.com/user/pulse/internal/repository"
	"github.com/user/pulse/internal/websocket"
)

type Services struct {
	Service *ServiceService
	Metrics *MetricsService
	Alerts  *AlertService
}

func NewServices(repos *repository.Repositories, hub *websocket.Hub) *Services {
	return &Services{
		Service: NewServiceService(repos.Services),
		Metrics: NewMetricsService(repos.Metrics, repos.Services, hub),
		Alerts:  NewAlertService(repos.Alerts, repos.Metrics, hub),
	}
}
