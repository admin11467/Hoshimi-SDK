package initialize

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	Hoshimi "github.com/admin11467/Hoshimi-SDK"
	internal "github.com/admin11467/Hoshimi-SDK/internal/http"
	server "github.com/admin11467/Hoshimi-SDK/internal/server"
)

type initializeRequest struct {
	WorkerId string
	PodIP    string
}

type initializeResponse struct {
	config map[string]any
}

func Initialize() {

	config := Hoshimi.Config
	config.WorkerId = fmt.Sprint("%s_%s", config.HoshimiJobId, config.JobCompletionIndex)

	initializeReq := initializeRequest{
		WorkerId: config.WorkerId,
		PodIP:    config.PodIP,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	payload, err := json.Marshal(initializeReq)
	if err != nil {
		panic("Payload Configuration Error")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, config.HoshimiApiUrl, bytes.NewReader(payload))
	if err != nil {
		panic("Failed to send `initializeRequest")
	}

	client := internal.InternalHttpClient()
	resp, err := client.Do(req)
	if err != nil {
		panic("Failed to send `initializeRequest")
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		panic("Failed to send `initializeRequest")
	}

	var respBody initializeResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		panic("Failed to retrieve the configuration")
	}

	config.Config = respBody.config

	MetricsInit()
	
	server.ServerSetUp()
}

