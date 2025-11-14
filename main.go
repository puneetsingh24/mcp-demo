package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// API configuration - these should be set via environment variables
	defaultAPIBaseURL = "https://api.example.com/v1"
)

type WebhookServer struct {
	apiBaseURL  string
	bearerToken string
	httpClient  *http.Client
}

// Webhook represents a webhook structure
type Webhook struct {
	ID          string                 `json:"id,omitempty"`
	URL         string                 `json:"url"`
	Events      []string               `json:"events"`
	Active      bool                   `json:"active"`
	Description string                 `json:"description,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type ListWebhooksResponse struct {
	Webhooks []Webhook `json:"webhooks"`
	Total    int       `json:"total"`
}

func NewWebhookServer() *WebhookServer {
	apiURL := os.Getenv("WEBHOOK_API_URL")
	if apiURL == "" {
		apiURL = defaultAPIBaseURL
	}

	bearerToken := os.Getenv("WEBHOOK_BEARER_TOKEN")
	if bearerToken == "" {
		log.Println("Warning: WEBHOOK_BEARER_TOKEN not set")
	}

	return &WebhookServer{
		apiBaseURL:  apiURL,
		bearerToken: bearerToken,
		httpClient:  &http.Client{},
	}
}

// makeAPIRequest makes an HTTP request to the third-party API
func (ws *WebhookServer) makeAPIRequest(ctx context.Context, method, endpoint string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	url := ws.apiBaseURL + endpoint
	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+ws.bearerToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := ws.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// listWebhooks handles the list_webhooks tool
func (ws *WebhookServer) listWebhooks(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Listing webhooks...")

	respBody, err := ws.makeAPIRequest(ctx, "GET", "/webhooks", nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list webhooks: %v", err)), nil
	}

	var response ListWebhooksResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	// Format the response as a readable text
	resultText := fmt.Sprintf("Found %d webhooks:\n\n", response.Total)
	for i, webhook := range response.Webhooks {
		resultText += fmt.Sprintf("%d. Webhook ID: %s\n", i+1, webhook.ID)
		resultText += fmt.Sprintf("   URL: %s\n", webhook.URL)
		resultText += fmt.Sprintf("   Active: %t\n", webhook.Active)
		resultText += fmt.Sprintf("   Events: %v\n", webhook.Events)
		if webhook.Description != "" {
			resultText += fmt.Sprintf("   Description: %s\n", webhook.Description)
		}
		resultText += "\n"
	}

	return mcp.NewToolResultText(resultText), nil
}

// addWebhook handles the add_webhook tool
func (ws *WebhookServer) addWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Adding webhook...")

	// Extract and validate required parameters
	url, ok := args["url"].(string)
	if !ok || url == "" {
		return mcp.NewToolResultError("Missing required parameter: url"), nil
	}

	eventsInterface, ok := args["events"].([]interface{})
	if !ok {
		return mcp.NewToolResultError("Missing required parameter: events (must be an array)"), nil
	}

	events := make([]string, len(eventsInterface))
	for i, e := range eventsInterface {
		if eventStr, ok := e.(string); ok {
			events[i] = eventStr
		} else {
			return mcp.NewToolResultError("Invalid events array: all items must be strings"), nil
		}
	}

	webhook := Webhook{
		URL:    url,
		Events: events,
		Active: true,
	}

	// Optional parameters
	if desc, ok := args["description"].(string); ok {
		webhook.Description = desc
	}

	if metadata, ok := args["metadata"].(map[string]interface{}); ok {
		webhook.Metadata = metadata
	}

	respBody, err := ws.makeAPIRequest(ctx, "POST", "/webhooks", webhook)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to add webhook: %v", err)), nil
	}

	var createdWebhook Webhook
	if err := json.Unmarshal(respBody, &createdWebhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook created successfully!\n\n")
	resultText += fmt.Sprintf("ID: %s\n", createdWebhook.ID)
	resultText += fmt.Sprintf("URL: %s\n", createdWebhook.URL)
	resultText += fmt.Sprintf("Active: %t\n", createdWebhook.Active)
	resultText += fmt.Sprintf("Events: %v\n", createdWebhook.Events)

	return mcp.NewToolResultText(resultText), nil
}

// updateWebhook handles the update_webhook tool
func (ws *WebhookServer) updateWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Updating webhook...")

	// Extract and validate required parameters
	webhookID, ok := args["webhook_id"].(string)
	if !ok || webhookID == "" {
		return mcp.NewToolResultError("Missing required parameter: webhook_id"), nil
	}

	// Build update payload with provided fields
	updateData := make(map[string]interface{})

	if url, ok := args["url"].(string); ok && url != "" {
		updateData["url"] = url
	}

	if eventsInterface, ok := args["events"].([]interface{}); ok {
		events := make([]string, len(eventsInterface))
		for i, e := range eventsInterface {
			if eventStr, ok := e.(string); ok {
				events[i] = eventStr
			} else {
				return mcp.NewToolResultError("Invalid events array: all items must be strings"), nil
			}
		}
		updateData["events"] = events
	}

	if active, ok := args["active"].(bool); ok {
		updateData["active"] = active
	}

	if desc, ok := args["description"].(string); ok {
		updateData["description"] = desc
	}

	if metadata, ok := args["metadata"].(map[string]interface{}); ok {
		updateData["metadata"] = metadata
	}

	if len(updateData) == 0 {
		return mcp.NewToolResultError("No fields provided to update"), nil
	}

	endpoint := fmt.Sprintf("/webhooks/%s", webhookID)
	respBody, err := ws.makeAPIRequest(ctx, "PUT", endpoint, updateData)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update webhook: %v", err)), nil
	}

	var updatedWebhook Webhook
	if err := json.Unmarshal(respBody, &updatedWebhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook updated successfully!\n\n")
	resultText += fmt.Sprintf("ID: %s\n", updatedWebhook.ID)
	resultText += fmt.Sprintf("URL: %s\n", updatedWebhook.URL)
	resultText += fmt.Sprintf("Active: %t\n", updatedWebhook.Active)
	resultText += fmt.Sprintf("Events: %v\n", updatedWebhook.Events)

	return mcp.NewToolResultText(resultText), nil
}

func main() {
	// Initialize webhook server
	webhookServer := NewWebhookServer()

	// Create MCP server
	server := mcp.NewServer(mcp.ServerOptions{
		Name:    "webhook-manager",
		Version: "1.0.0",
	})

	// Register list_webhooks tool
	server.AddTool(mcp.Tool{
		Name:        "list_webhooks",
		Description: "List all webhooks from the third-party API",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, webhookServer.listWebhooks)

	// Register add_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "add_webhook",
		Description: "Add a new webhook to the third-party API",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"url": map[string]interface{}{
					"type":        "string",
					"description": "The webhook URL endpoint",
				},
				"events": map[string]interface{}{
					"type":        "array",
					"description": "List of events to subscribe to",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "Optional description for the webhook",
				},
				"metadata": map[string]interface{}{
					"type":        "object",
					"description": "Optional metadata for the webhook",
				},
			},
			Required: []string{"url", "events"},
		},
	}, webhookServer.addWebhook)

	// Register update_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "update_webhook",
		Description: "Update an existing webhook in the third-party API",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"webhook_id": map[string]interface{}{
					"type":        "string",
					"description": "The ID of the webhook to update",
				},
				"url": map[string]interface{}{
					"type":        "string",
					"description": "The new webhook URL endpoint",
				},
				"events": map[string]interface{}{
					"type":        "array",
					"description": "New list of events to subscribe to",
					"items": map[string]interface{}{
						"type": "string",
					},
				},
				"active": map[string]interface{}{
					"type":        "boolean",
					"description": "Whether the webhook is active",
				},
				"description": map[string]interface{}{
					"type":        "string",
					"description": "New description for the webhook",
				},
				"metadata": map[string]interface{}{
					"type":        "object",
					"description": "New metadata for the webhook",
				},
			},
			Required: []string{"webhook_id"},
		},
	}, webhookServer.updateWebhook)

	log.Println("Starting webhook manager MCP server...")

	// Start the server using stdio transport
	if err := server.Serve(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
