package service

import (
	"context"
	"time"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type CampaignService struct {
	repo               outgoingport.CampaignRepository
	taskClient         outgoingport.TaskClient
	linksPublisher     outgoingport.LinkPublisher
	searchesPublisher  outgoingport.SearchPublisher
	taskTotalPublisher outgoingport.TaskTotalPublisher
	deletionPublisher  outgoingport.DeletionPublisher
	storageClient      outgoingport.StorageClient
}

func NewCampaignService(
	repo outgoingport.CampaignRepository,
	tracker outgoingport.TaskClient,
	linksPublisher outgoingport.LinkPublisher,
	searchesPublisher outgoingport.SearchPublisher,
	taskTotalPublisher outgoingport.TaskTotalPublisher,
	deletionPublisher outgoingport.DeletionPublisher,
	storage outgoingport.StorageClient,
) *CampaignService {
	return &CampaignService{
		repo:               repo,
		taskClient:         tracker,
		linksPublisher:     linksPublisher,
		searchesPublisher:  searchesPublisher,
		taskTotalPublisher: taskTotalPublisher,
		deletionPublisher:  deletionPublisher,
		storageClient:      storage,
	}
}

// executeCampaign инкапсулирует описанный вами флоу.
func (s *CampaignService) executeCampaign(ctx context.Context, campaign *aggregate.Campaign, now time.Time, isManual bool) (err error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"campaign_id": campaign.ID().String(),
		"category":    campaign.Target().Category(),
		"location":    campaign.Target().Location(),
		"source":      campaign.Target().Source(),
		"strategy":    campaign.Strategy(),
	})

	if isManual {
		if errExec := campaign.RecordManualExecution(now); errExec != nil {
			logger.Error(ctx, "Manual execution rejected", errExec, nil)
			return errExec
		}
	} else {
		if errExec := campaign.RecordScheduledExecution(now); errExec != nil {
			logger.Error(ctx, "Scheduled execution rejected", errExec, nil)
			return errExec
		}
	}

	campID := campaign.ID()
	taskID, errReg := s.taskClient.RegisterTask(ctx, campaign.CreatedBy(), &campID, nil, isManual)
	if errReg != nil {
		logger.Error(ctx, "Task-service registration failed", errReg, nil)
		return errReg
	}

	taskLogger := logger.WithFields(outgoingport.Fields{
		"task_id": taskID,
	})
	ctx = contextkeys.ContextWithLogger(ctx, taskLogger)

	defer func() {
		if err != nil {
			taskLogger.Error(ctx, "Executing campaign failed, rolling back task in task-service...", err, nil)
			if rollbackErr := s.taskClient.RecordTaskFailure(ctx, campaign.CreatedBy(), taskID); rollbackErr != nil {
				taskLogger.Error(ctx, "Task-service record task failure failed", rollbackErr, nil)
			}
		}
	}()

	err = s.repo.Update(ctx, campaign)
	if err != nil {
		logger.Error(ctx, "Failed to update campaign", err, nil)
		return err
	}

	// 3. Выбираем стратегию диспетчеризации
	switch campaign.Strategy() {

	case valueobject.StrategySearchNew:
		err = s.searchesPublisher.PublishParseCommand(ctx, taskID, campaign.Target())
		if err != nil {
			logger.Error(ctx, "Failed to publish parse command", err, nil)
			return err
		}

	case valueobject.StrategyActualizeActive, valueobject.StrategyActualizeArch:
		err = s.dispatchActualizationTasks(ctx, taskID, campaign)
		if err != nil {
			return err
		}
	}

	taskLogger.Info(ctx, "Campaign started successfully", nil)
	return nil
}

func (s *CampaignService) dispatchActualizationTasks(ctx context.Context, taskID uuid.UUID, campaign *aggregate.Campaign) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "CampaignService",
		"method":    "dispatchActualizationTasks",
	})

	objects, err := s.storageClient.GetObjectsForActualization(ctx, campaign.Strategy(), campaign.Target(), campaign.BatchSize())
	if err != nil {
		logger.Error(ctx, "Failed to get objects from storage-service", err, nil)
		return err
	}

	totalTasks := len(objects)

	err = s.taskTotalPublisher.PublishTotal(ctx, taskID, totalTasks)
	if err != nil {
		logger.Error(ctx, "Failed to publish task expectation count", err, nil)
		return err //?
	}

	logger.Info(ctx, "Found tasks to actualize", outgoingport.Fields{
		"total_tasks": totalTasks,
	})

	// 3. Публикуем каждую ссылку в RabbitMQ
	for _, obj := range objects {
		err := s.linksPublisher.PublishLinkTask(ctx, taskID, obj, campaign.Strategy())
		if err != nil {
			// Если брокер упал посреди цикла, мы логируем ошибку.
			logger.Error(ctx, "Failed to publish link", err, outgoingport.Fields{
				"link": obj.Link,
			})
		}
	}

	return nil
}
