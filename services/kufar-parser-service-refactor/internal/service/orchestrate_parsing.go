package service

// import (
// 	"context"
// 	"errors"
// 	"fmt"
// 	"sync"

// 	"kufar-parser-service-refactor/internal/adapters/incomingport"
// 	"kufar-parser-service-refactor/internal/contextkeys"
// 	"kufar-parser-service-refactor/internal/domain/valueobject"
// 	"kufar-parser-service-refactor/internal/service/outgoingport"

// 	"github.com/google/uuid"
// )

// type FetchLinksServicePort interface{
// 	Fetch(ctx context.Context, cat, loc string, taskID uuid.UUID) (int, error)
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

// func (s *OrchestrateParsingService) Orchestrate(ctx context.Context, searches []incomingport.Search, taskID uuid.UUID) error {
// 	baseLogger := contextkeys.LoggerFromContext(ctx)
// 	svcLogger := baseLogger.WithFields(outgoingport.Fields{
// 		"service": "OrchestrateParsing",
// 		"searches_amount": len(searches),
// 	})

// 	svcLogger.Debug(ctx, "starting to perform searches", nil)

// 	if len(searches) == 0 {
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
// 		search incomingport.Search
// 		err              error
// 	}
// 	resultsChan := make(chan searchResult, len(searches))

// 	for _, search := range searches {
// 		wg.Add(1)
// 		go func(search incomingport.Search) {
// 			defer wg.Done()

// 			newLinksFound, err := s.fetchLinksSvc.Fetch(ctx, search.Category, search.Location, taskID)
// 			if err != nil {
// 				svcLogger.Error(ctx, "search failed for criteria", err, outgoingport.Fields{
// 					"category": search.Category,
// 					"location": search.Location,
// 				})
// 			}
// 			resultsChan <- searchResult{
// 				linksCount: newLinksFound, 
// 				search: search,
// 				err: err,
// 			}

// 		}(search)
// 	}


// 	go func() {		//deadlock prevention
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
// 			multiErr = errors.Join(multiErr, fmt.Errorf("criteria: category %s, location: %s: %w", result.search.Category, result.search.Location, result.err))
// 		}
// 		totalNewLinksFound += result.linksCount
// 	}

// 	svcLogger.Info(ctx, "all searches completed", outgoingport.Fields{
// 		"total_new_links_found": totalNewLinksFound,
// 		"successful_searches": successfulSearches,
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
