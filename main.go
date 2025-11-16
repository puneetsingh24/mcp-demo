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
	// API configuration - LoginRadius webhook management API
	defaultAPIBaseURL = "https://api.loginradius.com/v2/manage"
)

type WebhookServer struct {
	apiBaseURL  string
	bearerToken string
	httpClient  *http.Client
}

// LoginRadius API data structures

// BasicAuthWebhook represents basic authentication credentials
type BasicAuthWebhook struct {
	Username string  `json:"Username"`
	Password *string `json:"Password,omitempty"`
}

// BearerToken represents bearer token authentication
type BearerToken struct {
	Token *string `json:"Token,omitempty"`
}

// WebhookAuthentication represents authentication configuration
type WebhookAuthentication struct {
	AuthType    string            `json:"AuthType"` // "Basic" or "Bearer"
	BasicAuth   *BasicAuthWebhook `json:"BasicAuth,omitempty"`
	BearerToken *BearerToken      `json:"BearerToken,omitempty"`
}

// WebhookSubscription represents a webhook configuration
type WebhookSubscription struct {
	ID                   string                  `json:"Id,omitempty"`
	TargetURL            string                  `json:"TargetUrl"`
	Event                string                  `json:"Event"`
	CreatedDate          string                  `json:"CreatedDate,omitempty"`
	LastModifiedDate     string                  `json:"LastModifiedDate,omitempty"`
	SecretName           string                  `json:"SecretName,omitempty"`
	Name                 string                  `json:"Name,omitempty"`
	IsIntegrationWebhook bool                    `json:"IsIntegrationWebhook,omitempty"`
	Headers              map[string]string       `json:"Headers,omitempty"`
	QueryParams          map[string]string       `json:"QueryParams,omitempty"`
	Authentication       *WebhookAuthentication  `json:"Authentication,omitempty"`
}

// WebhookSubscriptionResponse wraps the list of webhooks
type WebhookSubscriptionResponse struct {
	Data []WebhookSubscription `json:"Data"`
}

// WebhookSubscriptionCreateModel represents the request body for creating a webhook
type WebhookSubscriptionCreateModel struct {
	Event          string                 `json:"Event"`
	TargetURL      string                 `json:"TargetUrl"`
	Name           string                 `json:"Name,omitempty"`
	SecretName     string                 `json:"SecretName,omitempty"`
	CustomObjects  string                 `json:"CustomObjects,omitempty"`
	Headers        map[string]string      `json:"Headers,omitempty"`
	QueryParams    map[string]string      `json:"QueryParams,omitempty"`
	Authentication *WebhookAuthentication `json:"Authentication,omitempty"`
}

// WebhookSubscriptionUpdateModel represents the request body for updating a webhook
type WebhookSubscriptionUpdateModel struct {
	TargetURL      string                 `json:"TargetUrl"`
	Name           *string                `json:"Name,omitempty"`
	SecretName     string                 `json:"SecretName,omitempty"`
	CustomObjects  string                 `json:"CustomObjects,omitempty"`
	Headers        map[string]string      `json:"Headers,omitempty"`
	QueryParams    map[string]string      `json:"QueryParams,omitempty"`
	Authentication *WebhookAuthentication `json:"Authentication,omitempty"`
}

// DeleteResponse represents the response from a delete operation
type DeleteResponse struct {
	IsDeleted bool `json:"IsDeleted"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Message     string  `json:"Message"`
	Description string  `json:"Description"`
	ErrorCode   int     `json:"ErrorCode"`
	Code        *int    `json:"Code,omitempty"`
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

	var response WebhookSubscriptionResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	// Format the response as a readable text
	resultText := fmt.Sprintf("Found %d webhooks:\n\n", len(response.Data))
	for i, webhook := range response.Data {
		resultText += fmt.Sprintf("%d. Webhook ID: %s\n", i+1, webhook.ID)
		resultText += fmt.Sprintf("   Name: %s\n", webhook.Name)
		resultText += fmt.Sprintf("   Target URL: %s\n", webhook.TargetURL)
		resultText += fmt.Sprintf("   Event: %s\n", webhook.Event)
		if webhook.SecretName != "" {
			resultText += fmt.Sprintf("   Secret Name: %s\n", webhook.SecretName)
		}
		if webhook.CreatedDate != "" {
			resultText += fmt.Sprintf("   Created: %s\n", webhook.CreatedDate)
		}
		if webhook.LastModifiedDate != "" {
			resultText += fmt.Sprintf("   Last Modified: %s\n", webhook.LastModifiedDate)
		}
		if len(webhook.Headers) > 0 {
			resultText += fmt.Sprintf("   Headers: %v\n", webhook.Headers)
		}
		if len(webhook.QueryParams) > 0 {
			resultText += fmt.Sprintf("   Query Params: %v\n", webhook.QueryParams)
		}
		if webhook.Authentication != nil {
			resultText += fmt.Sprintf("   Auth Type: %s\n", webhook.Authentication.AuthType)
		}
		resultText += "\n"
	}

	return mcp.NewToolResultText(resultText), nil
}

// addWebhook handles the add_webhook tool
func (ws *WebhookServer) addWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Adding webhook...")

	// Extract and validate required parameters
	targetURL, ok := args["target_url"].(string)
	if !ok || targetURL == "" {
		return mcp.NewToolResultError("Missing required parameter: target_url"), nil
	}

	event, ok := args["event"].(string)
	if !ok || event == "" {
		return mcp.NewToolResultError("Missing required parameter: event"), nil
	}

	createModel := WebhookSubscriptionCreateModel{
		TargetURL: targetURL,
		Event:     event,
	}

	// Optional parameters
	if name, ok := args["name"].(string); ok {
		createModel.Name = name
	}

	if secretName, ok := args["secret_name"].(string); ok {
		createModel.SecretName = secretName
	}

	if customObjects, ok := args["custom_objects"].(string); ok {
		createModel.CustomObjects = customObjects
	}

	// Handle headers
	if headersInterface, ok := args["headers"].(map[string]interface{}); ok {
		headers := make(map[string]string)
		for k, v := range headersInterface {
			if strVal, ok := v.(string); ok {
				headers[k] = strVal
			}
		}
		createModel.Headers = headers
	}

	// Handle query params
	if queryParamsInterface, ok := args["query_params"].(map[string]interface{}); ok {
		queryParams := make(map[string]string)
		for k, v := range queryParamsInterface {
			if strVal, ok := v.(string); ok {
				queryParams[k] = strVal
			}
		}
		createModel.QueryParams = queryParams
	}

	// Handle authentication
	if authInterface, ok := args["authentication"].(map[string]interface{}); ok {
		auth := &WebhookAuthentication{}
		if authType, ok := authInterface["auth_type"].(string); ok {
			auth.AuthType = authType

			if authType == "Basic" {
				if basicAuthInterface, ok := authInterface["basic_auth"].(map[string]interface{}); ok {
					basicAuth := &BasicAuthWebhook{}
					if username, ok := basicAuthInterface["username"].(string); ok {
						basicAuth.Username = username
					}
					if password, ok := basicAuthInterface["password"].(string); ok {
						basicAuth.Password = &password
					}
					auth.BasicAuth = basicAuth
				}
			} else if authType == "Bearer" {
				if bearerTokenInterface, ok := authInterface["bearer_token"].(map[string]interface{}); ok {
					bearerToken := &BearerToken{}
					if token, ok := bearerTokenInterface["token"].(string); ok {
						bearerToken.Token = &token
					}
					auth.BearerToken = bearerToken
				}
			}
		}
		createModel.Authentication = auth
	}

	respBody, err := ws.makeAPIRequest(ctx, "POST", "/webhooks", createModel)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to add webhook: %v", err)), nil
	}

	var createdWebhook WebhookSubscription
	if err := json.Unmarshal(respBody, &createdWebhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook created successfully!\n\n")
	resultText += fmt.Sprintf("ID: %s\n", createdWebhook.ID)
	resultText += fmt.Sprintf("Name: %s\n", createdWebhook.Name)
	resultText += fmt.Sprintf("Target URL: %s\n", createdWebhook.TargetURL)
	resultText += fmt.Sprintf("Event: %s\n", createdWebhook.Event)
	if createdWebhook.SecretName != "" {
		resultText += fmt.Sprintf("Secret Name: %s\n", createdWebhook.SecretName)
	}
	if createdWebhook.CreatedDate != "" {
		resultText += fmt.Sprintf("Created: %s\n", createdWebhook.CreatedDate)
	}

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

	targetURL, ok := args["target_url"].(string)
	if !ok || targetURL == "" {
		return mcp.NewToolResultError("Missing required parameter: target_url"), nil
	}

	updateModel := WebhookSubscriptionUpdateModel{
		TargetURL: targetURL,
	}

	// Optional parameters
	if name, ok := args["name"].(string); ok {
		updateModel.Name = &name
	}

	if secretName, ok := args["secret_name"].(string); ok {
		updateModel.SecretName = secretName
	}

	if customObjects, ok := args["custom_objects"].(string); ok {
		updateModel.CustomObjects = customObjects
	}

	// Handle headers
	if headersInterface, ok := args["headers"].(map[string]interface{}); ok {
		headers := make(map[string]string)
		for k, v := range headersInterface {
			if strVal, ok := v.(string); ok {
				headers[k] = strVal
			}
		}
		updateModel.Headers = headers
	}

	// Handle query params
	if queryParamsInterface, ok := args["query_params"].(map[string]interface{}); ok {
		queryParams := make(map[string]string)
		for k, v := range queryParamsInterface {
			if strVal, ok := v.(string); ok {
				queryParams[k] = strVal
			}
		}
		updateModel.QueryParams = queryParams
	}

	// Handle authentication
	if authInterface, ok := args["authentication"].(map[string]interface{}); ok {
		auth := &WebhookAuthentication{}
		if authType, ok := authInterface["auth_type"].(string); ok {
			auth.AuthType = authType

			if authType == "Basic" {
				if basicAuthInterface, ok := authInterface["basic_auth"].(map[string]interface{}); ok {
					basicAuth := &BasicAuthWebhook{}
					if username, ok := basicAuthInterface["username"].(string); ok {
						basicAuth.Username = username
					}
					if password, ok := basicAuthInterface["password"].(string); ok {
						basicAuth.Password = &password
					}
					auth.BasicAuth = basicAuth
				}
			} else if authType == "Bearer" {
				if bearerTokenInterface, ok := authInterface["bearer_token"].(map[string]interface{}); ok {
					bearerToken := &BearerToken{}
					if token, ok := bearerTokenInterface["token"].(string); ok {
						bearerToken.Token = &token
					}
					auth.BearerToken = bearerToken
				}
			}
		}
		updateModel.Authentication = auth
	}

	endpoint := fmt.Sprintf("/webhooks/%s", webhookID)
	respBody, err := ws.makeAPIRequest(ctx, "PUT", endpoint, updateModel)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update webhook: %v", err)), nil
	}

	var updatedWebhook WebhookSubscription
	if err := json.Unmarshal(respBody, &updatedWebhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook updated successfully!\n\n")
	resultText += fmt.Sprintf("ID: %s\n", updatedWebhook.ID)
	resultText += fmt.Sprintf("Name: %s\n", updatedWebhook.Name)
	resultText += fmt.Sprintf("Target URL: %s\n", updatedWebhook.TargetURL)
	resultText += fmt.Sprintf("Event: %s\n", updatedWebhook.Event)
	if updatedWebhook.LastModifiedDate != "" {
		resultText += fmt.Sprintf("Last Modified: %s\n", updatedWebhook.LastModifiedDate)
	}

	return mcp.NewToolResultText(resultText), nil
}

// getWebhookByID handles the get_webhook_by_id tool
func (ws *WebhookServer) getWebhookByID(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Getting webhook by ID...")

	// Extract and validate required parameters
	webhookID, ok := args["webhook_id"].(string)
	if !ok || webhookID == "" {
		return mcp.NewToolResultError("Missing required parameter: webhook_id"), nil
	}

	endpoint := fmt.Sprintf("/webhooks/%s", webhookID)
	respBody, err := ws.makeAPIRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get webhook: %v", err)), nil
	}

	var webhook WebhookSubscription
	if err := json.Unmarshal(respBody, &webhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook Details:\n\n")
	resultText += fmt.Sprintf("ID: %s\n", webhook.ID)
	resultText += fmt.Sprintf("Name: %s\n", webhook.Name)
	resultText += fmt.Sprintf("Target URL: %s\n", webhook.TargetURL)
	resultText += fmt.Sprintf("Event: %s\n", webhook.Event)
	if webhook.SecretName != "" {
		resultText += fmt.Sprintf("Secret Name: %s\n", webhook.SecretName)
	}
	if webhook.CreatedDate != "" {
		resultText += fmt.Sprintf("Created: %s\n", webhook.CreatedDate)
	}
	if webhook.LastModifiedDate != "" {
		resultText += fmt.Sprintf("Last Modified: %s\n", webhook.LastModifiedDate)
	}
	if len(webhook.Headers) > 0 {
		resultText += fmt.Sprintf("Headers: %v\n", webhook.Headers)
	}
	if len(webhook.QueryParams) > 0 {
		resultText += fmt.Sprintf("Query Params: %v\n", webhook.QueryParams)
	}
	if webhook.Authentication != nil {
		resultText += fmt.Sprintf("Auth Type: %s\n", webhook.Authentication.AuthType)
	}

	return mcp.NewToolResultText(resultText), nil
}

// deleteWebhook handles the delete_webhook tool
func (ws *WebhookServer) deleteWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Deleting webhook...")

	// Extract and validate required parameters
	webhookID, ok := args["webhook_id"].(string)
	if !ok || webhookID == "" {
		return mcp.NewToolResultError("Missing required parameter: webhook_id"), nil
	}

	endpoint := fmt.Sprintf("/webhooks/%s", webhookID)
	respBody, err := ws.makeAPIRequest(ctx, "DELETE", endpoint, nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to delete webhook: %v", err)), nil
	}

	var response DeleteResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	if response.IsDeleted {
		return mcp.NewToolResultText(fmt.Sprintf("Webhook %s deleted successfully!", webhookID)), nil
	}

	return mcp.NewToolResultError("Failed to delete webhook"), nil
}

// listWebhookEvents handles the list_webhook_events tool
func (ws *WebhookServer) listWebhookEvents(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Listing webhook events...")

	respBody, err := ws.makeAPIRequest(ctx, "GET", "/webhooks/events", nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list webhook events: %v", err)), nil
	}

	// The response is a simple string array
	var events []string
	if err := json.Unmarshal(respBody, &events); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Available Webhook Events (%d):\n\n", len(events))
	for i, event := range events {
		resultText += fmt.Sprintf("%d. %s\n", i+1, event)
	}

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
		Description: "List all webhook configurations from LoginRadius API",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, webhookServer.listWebhooks)

	// Register add_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "add_webhook",
		Description: "Create a new webhook configuration in LoginRadius",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"target_url": map[string]interface{}{
					"type":        "string",
					"description": "The webhook target URL endpoint",
				},
				"event": map[string]interface{}{
					"type":        "string",
					"description": "The event that triggers the webhook (e.g., Login, Register, UpdateProfile)",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Optional name for the webhook",
				},
				"secret_name": map[string]interface{}{
					"type":        "string",
					"description": "Optional secret name for the webhook",
				},
				"custom_objects": map[string]interface{}{
					"type":        "string",
					"description": "Optional custom objects associated with the webhook",
				},
				"headers": map[string]interface{}{
					"type":        "object",
					"description": "Optional headers to include in webhook requests",
				},
				"query_params": map[string]interface{}{
					"type":        "object",
					"description": "Optional query parameters to include in webhook requests",
				},
				"authentication": map[string]interface{}{
					"type":        "object",
					"description": "Optional authentication configuration (auth_type: Basic or Bearer)",
				},
			},
			Required: []string{"target_url", "event"},
		},
	}, webhookServer.addWebhook)

	// Register update_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "update_webhook",
		Description: "Update an existing webhook configuration in LoginRadius",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"webhook_id": map[string]interface{}{
					"type":        "string",
					"description": "The ID of the webhook to update",
				},
				"target_url": map[string]interface{}{
					"type":        "string",
					"description": "The new webhook target URL endpoint",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Optional new name for the webhook",
				},
				"secret_name": map[string]interface{}{
					"type":        "string",
					"description": "Optional new secret name",
				},
				"custom_objects": map[string]interface{}{
					"type":        "string",
					"description": "Optional custom objects",
				},
				"headers": map[string]interface{}{
					"type":        "object",
					"description": "Optional headers to include in webhook requests",
				},
				"query_params": map[string]interface{}{
					"type":        "object",
					"description": "Optional query parameters",
				},
				"authentication": map[string]interface{}{
					"type":        "object",
					"description": "Optional authentication configuration",
				},
			},
			Required: []string{"webhook_id", "target_url"},
		},
	}, webhookServer.updateWebhook)

	// Register get_webhook_by_id tool
	server.AddTool(mcp.Tool{
		Name:        "get_webhook_by_id",
		Description: "Retrieve details of a specific webhook by its ID",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"webhook_id": map[string]interface{}{
					"type":        "string",
					"description": "The ID of the webhook to retrieve",
				},
			},
			Required: []string{"webhook_id"},
		},
	}, webhookServer.getWebhookByID)

	// Register delete_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "delete_webhook",
		Description: "Delete a webhook configuration by its ID",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"webhook_id": map[string]interface{}{
					"type":        "string",
					"description": "The ID of the webhook to delete",
				},
			},
			Required: []string{"webhook_id"},
		},
	}, webhookServer.deleteWebhook)

	// Register list_webhook_events tool
	server.AddTool(mcp.Tool{
		Name:        "list_webhook_events",
		Description: "List all available webhook events that can be subscribed to",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, webhookServer.listWebhookEvents)

	log.Println("Starting webhook manager MCP server...")

	// Start the server using stdio transport
	if err := server.Serve(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
