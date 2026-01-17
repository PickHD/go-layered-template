package bootstrap

import (
	"go-layered-template/internal/config"
	"go-layered-template/internal/controller"
	"go-layered-template/internal/infrastructure"
	"go-layered-template/internal/repository"
	"go-layered-template/internal/service"

	"go-layered-template/pkg/logger"

	"gorm.io/gorm"
)

type Container struct {
	Config *config.Config
	DB     *gorm.DB

	HealthController controller.HealthController
}

func NewContainer() (*Container, error) {
	cfg := config.NewConfiguration()

	db, err := infrastructure.NewDatabaseConnection(cfg.DatabaseConfig)
	if err != nil {
		logger.Errorw("failed to connect db", err)

		return nil, err
	}

	healthRepo := repository.NewHealthRepository(db)

	healthSvc := service.NewHealthService(healthRepo)

	healthCtrl := controller.NewHealthController(healthSvc)

	return &Container{
		Config: cfg,
		DB:     db,

		HealthController: healthCtrl,
	}, nil
}

// Close properly closes all resources
func (c *Container) Close() error {
	if c.DB != nil {
		sqlDB, err := c.DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}

	return nil
}
