package functions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"golang-load-tester/internal"
)

// MediaType represents different media types
type MediaType int32

const (
	MediaType_UNKNOWN MediaType = 0
	MediaType_IMAGE   MediaType = 1
	MediaType_VIDEO   MediaType = 2
	MediaType_AUDIO   MediaType = 3
)

// ProcessingOptions represents media processing options
type ProcessingOptions struct {
	Quality  string   `json:"quality,omitempty"`
	Format   string   `json:"format,omitempty"`
	Compress bool     `json:"compress,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

// MediaRequest represents a media processing request
// This demonstrates the structure that would be used with protobuf
type MediaRequest struct {
	MediaUuid string             `json:"media_uuid,omitempty"`
	UserId    string             `json:"user_id,omitempty"`
	MediaType MediaType          `json:"media_type,omitempty"`
	Options   *ProcessingOptions `json:"options,omitempty"`
	Timestamp int64              `json:"timestamp,omitempty"`
}

// ProtobufExampleFunction implements a protobuf-style request function
// Note: This uses JSON serialization for simplicity, but demonstrates
// the pattern that would be used with actual protobuf serialization
type ProtobufExampleFunction struct {
	targetURL string
}

// NewProtobufExampleFunction creates a new protobuf example function
func NewProtobufExampleFunction(targetURL string) *ProtobufExampleFunction {
	return &ProtobufExampleFunction{
		targetURL: targetURL,
	}
}

// GenerateRequest creates an HTTP request with protobuf-style payload
func (p *ProtobufExampleFunction) GenerateRequest() (*http.Request, error) {
	// Generate randomized media request
	mediaRequest := p.generateRandomMediaRequest()

	// Serialize to JSON (in real protobuf implementation, this would be proto.Marshal)
	data, err := json.Marshal(mediaRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", p.targetURL, bytes.NewBuffer(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers (would be application/x-protobuf for real protobuf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Go-Load-Tester-Protobuf/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Protobuf-Example", "true")

	return req, nil
}

// GetMetadata returns metadata about this request function
func (p *ProtobufExampleFunction) GetMetadata() internal.FunctionMetadata {
	return internal.FunctionMetadata{
		Name:        "ProtobufExampleFunction",
		Description: "Example function that generates protobuf-style media processing requests with randomized MediaUuid and other dynamic fields",
		HTTPMethod:  "POST",
		ContentType: "application/json",
	}
}

// generateRandomMediaRequest creates a randomized MediaRequest
func (p *ProtobufExampleFunction) generateRandomMediaRequest() *MediaRequest {
	// Seed random number generator with current time
	rand.Seed(time.Now().UnixNano())

	// Generate random MediaUuid (UUID-like format)
	mediaUuid := fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		rand.Uint32(),
		rand.Uint32()&0xffff,
		rand.Uint32()&0xffff,
		rand.Uint32()&0xffff,
		rand.Uint64()&0xffffffffffff,
	)

	// Generate random user ID
	userId := fmt.Sprintf("user_%d", rand.Intn(10000))

	// Random media type
	mediaTypes := []MediaType{MediaType_IMAGE, MediaType_VIDEO, MediaType_AUDIO}
	mediaType := mediaTypes[rand.Intn(len(mediaTypes))]

	// Random processing options
	qualities := []string{"low", "medium", "high", "ultra"}
	formats := []string{"mp4", "webm", "jpg", "png", "mp3", "wav"}
	tags := []string{"urgent", "batch", "preview", "final", "test"}

	// Select random subset of tags
	selectedTags := make([]string, 0, 3)
	numTags := rand.Intn(3) + 1
	for i := 0; i < numTags; i++ {
		selectedTags = append(selectedTags, tags[rand.Intn(len(tags))])
	}

	options := &ProcessingOptions{
		Quality:  qualities[rand.Intn(len(qualities))],
		Format:   formats[rand.Intn(len(formats))],
		Compress: rand.Intn(2) == 1,
		Tags:     selectedTags,
	}

	return &MediaRequest{
		MediaUuid: mediaUuid,
		UserId:    userId,
		MediaType: mediaType,
		Options:   options,
		Timestamp: time.Now().Unix(),
	}
}
