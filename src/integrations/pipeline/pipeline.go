package pipeline

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/caravela-ai/integrations"
)

// DataType represents the type of data being collected
type DataType string

const (
	TypeUser          DataType = "user"
	TypeIssue         DataType = "issue"
	TypePullRequest   DataType = "pull_request"
	TypeWorkItem      DataType = "work_item"
	TypeNotification  DataType = "notification"
	TypeMessage       DataType = "message"
	TypeChannel       DataType = "channel"
)

// CollectedData represents data collected from an integration
type CollectedData struct {
	Source    string      // The integration source (e.g., "github", "slack")
	Type      DataType    // The type of data collected
	Data      interface{} // The generic data structure
	Timestamp time.Time   // When the data was collected
	Error     error       // Any error that occurred during collection
}

// Pipeline manages the data collection and mapping process
type Pipeline struct {
	integrations []integrations.Integration
	batchSize    int
	timeout      time.Duration
}

// NewPipeline creates a new pipeline instance
func NewPipeline(integrations []integrations.Integration, batchSize int, timeout time.Duration) *Pipeline {
	return &Pipeline{
		integrations: integrations,
		batchSize:    batchSize,
		timeout:      timeout,
	}
}

// CollectData starts the data collection process and returns a channel of collected data
func (p *Pipeline) CollectData(ctx context.Context, dataTypes []DataType) <-chan CollectedData {
	out := make(chan CollectedData)

	go func() {
		defer close(out)

		// Create a wait group to track all goroutines
		var wg sync.WaitGroup

		// Start a goroutine for each integration
		for _, integration := range p.integrations {
			wg.Add(1)
			go func(i integrations.Integration) {
				defer wg.Done()
				p.collectFromIntegration(ctx, i, dataTypes, out)
			}(integration)
		}

		// Wait for all goroutines to complete
		wg.Wait()
	}()

	return out
}

// collectFromIntegration collects data from a single integration
func (p *Pipeline) collectFromIntegration(ctx context.Context, integration integrations.Integration, dataTypes []DataType, out chan<- CollectedData) {
	// Create a context with timeout
	ctxWithTimeout, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	source := integration.GetType()

	for _, dataType := range dataTypes {
		// Skip if context is cancelled
		if ctxWithTimeout.Err() != nil {
			return
		}

		var err error
		timestamp := time.Now()

		switch dataType {
		case TypeUser:
			if data, err := integration.GetUsers(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypeUser,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}

		case TypeIssue:
			if data, err := integration.GetIssues(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypeIssue,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}

		case TypePullRequest:
			if data, err := integration.GetPullRequests(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypePullRequest,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}

		case TypeWorkItem:
			if data, err := integration.GetWorkItems(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypeWorkItem,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}

		case TypeNotification:
			if data, err := integration.GetNotifications(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypeNotification,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}

		case TypeMessage:
			if data, err := integration.GetMessages(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypeMessage,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}

		case TypeChannel:
			if data, err := integration.GetChannels(ctxWithTimeout); err == nil {
				for _, item := range data {
					out <- CollectedData{
						Source:    source,
						Type:     TypeChannel,
						Data:     item,
						Timestamp: timestamp,
					}
				}
			}
		}

		if err != nil {
			out <- CollectedData{
				Source:    source,
				Type:     dataType,
				Error:    fmt.Errorf("failed to collect %s data from %s: %w", dataType, source, err),
				Timestamp: timestamp,
			}
		}
	}
} 