package repository

type Repositories struct {
	Services *ServiceRepository
	Metrics  *MetricsRepository
	Alerts   *AlertRepository
}

func NewRepositories(db *Postgres) *Repositories {
	return &Repositories{
		Services: NewServiceRepository(db),
		Metrics:  NewMetricsRepository(db),
		Alerts:   NewAlertRepository(db),
	}
}
