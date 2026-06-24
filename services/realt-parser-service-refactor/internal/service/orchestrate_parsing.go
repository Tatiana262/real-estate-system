package service

// import (
// 	"context"
// 	"errors"
// 	"fmt"
// 	"realt-parser-service-refactor/internal/contextkeys"
// 	"realt-parser-service-refactor/internal/domain/valueobject"
// 	"realt-parser-service-refactor/internal/service/outgoingport"
// 	"sync"

// 	"github.com/google/uuid"
// )

// type FetchLinksServicePort interface {
// 	Fetch(ctx context.Context, criteriaID uuid.UUID, taskID uuid.UUID) (int, error)
// }

// type OrchestrateParsingService struct {
// 	fetchLinksSvc FetchLinksServicePort
// 	reporter      outgoingport.Reporter
// }

// func NewOrchestrateParsingService(
// 	fetchLinksSvc FetchLinksServicePort,
// 	reporter outgoingport.Reporter,
// ) *OrchestrateParsingService {
// 	return &OrchestrateParsingService{
// 		fetchLinksSvc: fetchLinksSvc,
// 		reporter:      reporter,
// 	}
// }

// func (s *OrchestrateParsingService) Orchestrate(ctx context.Context, searchCriteriaIds []uuid.UUID, taskID uuid.UUID) error {
// 	baseLogger := contextkeys.LoggerFromContext(ctx)
// 	svcLogger := baseLogger.WithFields(outgoingport.Fields{
// 		"service":         "OrchestrateParsing",
// 		"searches_amount": len(searchCriteriaIds),
// 	})

// 	svcLogger.Debug(ctx, "starting to perform searches", nil)

// 	if len(searchCriteriaIds) == 0 {
// 		report, err := valueobject.NewTaskReport(0, 0)
// 		if err != nil {
// 			svcLogger.Error(ctx, "failed to create task report", err, nil)
// 			return fmt.Errorf("failed to create task report: %w", err)
// 		}
// 		if err := s.reporter.Report(ctx, taskID, report); err != nil {
// 			svcLogger.Error(ctx, "failed to send task report", err, nil)
// 		}

// 		return nil
// 	}

// 	var wg sync.WaitGroup
// 	type searchResult struct {
// 		linksCount       int
// 		searchCriteriaId uuid.UUID
// 		err              error
// 	}
// 	resultsChan := make(chan searchResult, len(searchCriteriaIds))

// 	for _, searchCrtId := range searchCriteriaIds {
// 		wg.Add(1)
// 		go func(id uuid.UUID) {
// 			defer wg.Done()

// 			newLinksFound, err := s.fetchLinksSvc.Fetch(ctx, searchCrtId, taskID)
// 			if err != nil {
// 				svcLogger.Error(ctx, "search failed for criteria", err, outgoingport.Fields{
// 					"search_criteria_id": id,
// 				})
// 			}
// 			resultsChan <- searchResult{
// 				linksCount:       newLinksFound,
// 				searchCriteriaId: id,
// 				err:              err,
// 			}

// 		}(searchCrtId)
// 	}

// 	go func() { //deadlock prevention
// 		wg.Wait()
// 		close(resultsChan)
// 	}()

// 	totalNewLinksFound := 0
// 	successfulSearches := 0
// 	var multiErr error

// 	for result := range resultsChan {
// 		if result.err == nil {
// 			successfulSearches++
// 		} else {
// 			multiErr = errors.Join(multiErr, fmt.Errorf("criteria %s: %w", result.searchCriteriaId, result.err))
// 		}
// 		totalNewLinksFound += result.linksCount
// 	}

// 	svcLogger.Info(ctx, "all searches completed", outgoingport.Fields{
// 		"total_new_links_found": totalNewLinksFound,
// 		"successful_searches":   successfulSearches,
// 	})

// 	report, err := valueobject.NewTaskReport(successfulSearches, totalNewLinksFound)
// 	if err != nil {
// 		svcLogger.Error(ctx, "failed to create task report", err, nil)
// 		return fmt.Errorf("failed to create task report: %w", err)
// 	}

// 	if err := s.reporter.Report(ctx, taskID, report); err != nil {
// 		svcLogger.Error(ctx, "failed to send final completion report for task", err, nil)
// 		multiErr = errors.Join(multiErr, fmt.Errorf("%w: report failed: %v", outgoingport.ErrQueuePublishFailure, err))
// 	}

// 	if successfulSearches == 0 {
// 		svcLogger.Error(ctx, "all searches failed", multiErr, nil)
// 		return fmt.Errorf("all searches failed: %w", multiErr)
// 	}

// 	return multiErr
// }
