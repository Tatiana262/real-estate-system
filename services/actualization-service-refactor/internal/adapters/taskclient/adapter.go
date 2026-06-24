package taskclient

import (
	"actualization-service-refactor/internal/contextkeys"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const taskTimeout = 10 * time.Second
const originScheduled = "SCHEDULED"
const originOnDemand = "ON_DEMAND"
const originManuallyTriggered = "MANUALLY_TRIGGERED"

type TaskClientAdapter struct {
	baseURL    string
	httpClient *http.Client
}

func NewTaskClientAdapter(baseURL string) *TaskClientAdapter {
	return &TaskClientAdapter{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: taskTimeout,
		},
	}
}

func (c *TaskClientAdapter) RegisterTask(ctx context.Context, userID uuid.UUID, campaignID *uuid.UUID, targetObjet *uuid.UUID, isManual bool) (uuid.UUID, error) {

	var body CreateTaskRequest
	if campaignID != nil {		
		body = CreateTaskRequest{
			CampaignID: campaignID.String(),
		}

		if isManual {
			body.Origin = originManuallyTriggered
		} else {
			body.Origin = originScheduled
		}
		
	} else {
		body = CreateTaskRequest{
			TargetEntityID: targetObjet.String(),
			Origin: originOnDemand,
		}
	}
	
    jsonBody, err := json.Marshal(body)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to marshal task request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/tasks", bytes.NewBuffer(jsonBody))
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create http request: %w", err)
	}

    req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", userID.String())
	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		req.Header.Set("X-Trace-ID", traceID)
	}

	resp, err := c.httpClient.Do(req)
    if err != nil { 
		return uuid.Nil, fmt.Errorf("http request to task-service failed: %w", err)
	}
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
        return uuid.Nil, fmt.Errorf("task-service returned status: %d", resp.StatusCode)
    }

    var result CreateTaskResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return uuid.Nil, fmt.Errorf("failed to decode task-service response")
	}

    return result.TaskID, nil
}

func (c *TaskClientAdapter) RecordTaskFailure(ctx context.Context, userID uuid.UUID, taskID uuid.UUID) error {
	url := fmt.Sprintf("%s/api/v1/tasks/%s/fail", c.baseURL, taskID)
    
    req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create http request: %w", err)
	}
    
	req.Header.Set("X-User-ID", userID.String())
	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		req.Header.Set("X-Trace-ID", traceID)
	}
	
    resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request to task-service failed: %w", err)
	}
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("failed to mark task as failed, status: %d", resp.StatusCode)
    }

    return nil
}
