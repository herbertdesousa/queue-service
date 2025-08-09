package controllers

import (
	"errors"
	"net/http"
	"queue-service/internals/app/dtos"
	"queue-service/internals/app/services"
	"queue-service/internals/domain/exceptions"
	"queue-service/pkg/httpserver"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"schneider.vip/problem"
)

type QueueController struct {
	queueService *services.QueueService
	logger       *zap.Logger
}

func (QueueController) Register(service *echo.Echo, queueService *services.QueueService, logger *zap.Logger) error {
	queueController := QueueController{queueService: queueService, logger: logger}

	queuesGroup := service.Group("/v1/queues")

	queuesGroup.POST("", queueController.HandleCreateQueue)

	return nil
}

func (c QueueController) HandleCreateQueue(e echo.Context) error {
	dto, err := httpserver.ParseAndValidateRequest[dtos.CreateQueueRequest](e)

	if err != nil {
		return err
	}

	err = c.queueService.Create(dto)

	if err != nil {
		c.logger.Error("Error creating queue", zap.Error(err))

		domainExceptions := []error{exceptions.ErrQueueAlreadyExists}

		for _, domainException := range domainExceptions {
			if errors.Is(err, domainException) {
				return e.JSON(http.StatusUnprocessableEntity, problem.Of(http.StatusUnprocessableEntity).Append(problem.Detail(err.Error())))
			}
		}

		return err
	}

	return nil
}
