package incomingport

import (
	"context"

	"github.com/google/uuid"
)


type Search struct {
	Category string 
	Location string 
}

type TaskProcessor interface {
	Fetch(ctx context.Context, cat, loc string, taskID uuid.UUID) error
}