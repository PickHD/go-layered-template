package controller

import (
	"go-layered-template/internal/service"
	"go-layered-template/pkg/logger"
	"go-layered-template/pkg/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

type HealthController interface {
	Check(ctx echo.Context) error
}

type healthControllerImpl struct {
	healthSvc service.HealthService
}

func NewHealthController(healthSvc service.HealthService) HealthController {
	return &healthControllerImpl{
		healthSvc: healthSvc,
	}
}

func (c *healthControllerImpl) Check(ctx echo.Context) error {
	if err := c.healthSvc.Check(); err != nil {
		logger.Errorw("health check failed: ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, err.Error(), nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "OK", nil, nil, nil)
}
