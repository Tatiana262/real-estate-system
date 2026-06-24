package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"kufar-parser-service-refactor/internal/contextkeys"
	"kufar-parser-service-refactor/internal/domain/valueobject"
	"kufar-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
)

type FetchLinksService struct {
	fetcher     outgoingport.Fetcher
	queueSender outgoingport.LinkPublisher
	repo        outgoingport.Repositorier
	reporter    outgoingport.Reporter
}

func NewFetchLinksService(
	fetcher outgoingport.Fetcher,
	queueSender outgoingport.LinkPublisher,
	repositorier outgoingport.Repositorier,
	reporter    outgoingport.Reporter,
) *FetchLinksService {
	return &FetchLinksService{
		fetcher:     fetcher,
		queueSender: queueSender,
		repo:        repositorier,
		reporter:    reporter,
	}
}

type sourceResult struct {
	sourceType valueobject.SourceType
	linksFound int
	latestTime time.Time
	err        error
}

func (s *FetchLinksService) Fetch(ctx context.Context, cat, loc string, taskID uuid.UUID) error {
	svcLogger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service":  "FetchLinksService",
		"category": cat,
		"loc":      loc,
	})

	svcLogger.Info(ctx, "starting to fetch links", nil)

	criteria, err := s.repo.GetCriteriaWithProgress(ctx, cat, loc)
	if err != nil {
		svcLogger.Error(ctx, "failed to get search criteria by id", err, nil)
		return fmt.Errorf("failed to get search criteria from db: %w", err)
	}

	if len(criteria.SourcesProgresses()) == 0 {
		svcLogger.Warn(ctx, "criteria has no sources configured", nil)
		return nil
	}

	var wg sync.WaitGroup
	resultChan := make(chan sourceResult, len(criteria.SourcesProgresses()))

	for _, sourceProgress := range criteria.SourcesProgresses() {
		wg.Add(1)

		go func(srcProg valueobject.SearchSourceProgress) {
			defer wg.Done()

			var localLinksFound int
			var localLatestTime time.Time

			// Защита от дубликатов (VIP и обычные) в рамках ОДНОЙ горутины
			processedIDs := make(map[int64]bool)

			handle := func(link valueobject.LinkInfo) (bool, error) {
				if processedIDs[link.AdID] {
					return true, nil
				}

				if !link.ListedAt.After(srcProg.LastRunTime) {
					if link.IsVIP {
						// Старое VIP объявление. Пропускаем его, но ГОВОРИМ ПРОДОЛЖАТЬ (true)
						return true, nil
					}
					return false, nil
				}

				if err := s.queueSender.PublishLink(ctx, link, taskID); err != nil {
					return false, fmt.Errorf("%w: for ad %d: %v", outgoingport.ErrQueuePublishFailure, link.AdID, err)
				}

				processedIDs[link.AdID] = true
				localLinksFound++

				if !link.IsVIP && link.ListedAt.After(localLatestTime) {
					localLatestTime = link.ListedAt
				}

				
				return true, nil
			}

			fetchErr := s.fetcher.FetchSingleSourceLinks(ctx, criteria.Category(), criteria.Location(), srcProg.Type, handle)

			resultChan <- sourceResult{
				sourceType: srcProg.Type,
				linksFound: localLinksFound,
				latestTime: localLatestTime,
				err:        fetchErr,
			}
		}(sourceProgress)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var totalNewLinksFound int
	var multiErr error

	for res := range resultChan {
		if res.err != nil {
			svcLogger.Error(ctx, "Fetch failed for specific source", res.err, outgoingport.Fields{
				"source_type": res.sourceType,
			})
			multiErr = errors.Join(multiErr, fmt.Errorf("source %s failed: %w", res.sourceType, res.err))
		}

		totalNewLinksFound += res.linksFound

		if !res.latestTime.IsZero() {
			dbErr := s.repo.UpdateSourceProgress(ctx, criteria.ID(), res.sourceType, res.latestTime)
			if dbErr != nil {
				svcLogger.Error(ctx, "Failed to update source progress in DB", dbErr, outgoingport.Fields{
					"source_type": res.sourceType,
					"latest_time": res.latestTime,
				})
				multiErr = errors.Join(multiErr, fmt.Errorf("failed to update db for %s: %w", res.sourceType, dbErr))
			}
		}
	}

	svcLogger.Info(ctx, "Total links found", outgoingport.Fields{
		"links_count": totalNewLinksFound,
	})
	
	report, err := valueobject.NewTaskReport(totalNewLinksFound)
	if err != nil {
		svcLogger.Error(ctx, "failed to create task report", err, nil)
		return fmt.Errorf("failed to create task report: %w", err)
	}

	if err := s.reporter.Report(ctx, taskID, report); err != nil {
		svcLogger.Error(ctx, "failed to send expectations report for task", err, nil)
		multiErr = errors.Join(multiErr, fmt.Errorf("%w: report failed: %v", outgoingport.ErrQueuePublishFailure, err))
	}

	return multiErr
}
