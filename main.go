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

	"github.com/puneetsingh24/mcp-go/mcp"
)

const (
	// API configuration - these should be set via environment variables
	defaultAPIBaseURL = "https://api.loginradius.com/v2/manage"
)

type WebhookServer struct {
	apiBaseURL  string
	bearerToken string
	httpClient  *http.Client
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Message     string `json:"Message"`
	Description string `json:"Description"`
	ErrorCode   int    `json:"ErrorCode"`
	Code        *int   `json:"Code,omitempty"`
}

// DeleteResponse represents a delete operation response
type DeleteResponse struct {
	IsDeleted bool `json:"IsDeleted"`
}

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
	TargetUrl            string                  `json:"TargetUrl"`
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

// WebhookSubscriptionResponse represents the list webhooks response
type WebhookSubscriptionResponse struct {
	Data []WebhookSubscription `json:"Data"`
}

// WebhookSubscriptionCreateModel represents the create webhook request
type WebhookSubscriptionCreateModel struct {
	Event          string                 `json:"Event"`
	TargetUrl      string                 `json:"TargetUrl"`
	Name           string                 `json:"Name,omitempty"`
	SecretName     string                 `json:"SecretName,omitempty"`
	CustomObjects  string                 `json:"CustomObjects,omitempty"`
	Headers        map[string]string      `json:"Headers,omitempty"`
	QueryParams    map[string]string      `json:"QueryParams,omitempty"`
	Authentication *WebhookAuthentication `json:"Authentication,omitempty"`
}

// WebhookSubscriptionUpdateModel represents the update webhook request
type WebhookSubscriptionUpdateModel struct {
	TargetUrl      string                 `json:"TargetUrl"`
	Name           *string                `json:"Name,omitempty"`
	SecretName     string                 `json:"SecretName,omitempty"`
	CustomObjects  string                 `json:"CustomObjects,omitempty"`
	Headers        map[string]string      `json:"Headers,omitempty"`
	QueryParams    map[string]string      `json:"QueryParams,omitempty"`
	Authentication *WebhookAuthentication `json:"Authentication,omitempty"`
}

func NewWebhookServer() *WebhookServer {
	apiURL := os.Getenv("WEBHOOK_API_URL")
	if apiURL == "" {
		apiURL = defaultAPIBaseURL
	}

	bearerToken := os.Getenv("WEBHOOK_BEARER_TOKEN")
	if bearerToken == "" {
		log.Println("Warning: WEBHOOK_BEARER_TOKEN not set. Please set this environment variable.")
	}

	return &WebhookServer{
		apiBaseURL:  apiURL,
		bearerToken: bearerToken,
		httpClient:  &http.Client{},
	}
}

// makeAPIRequest makes an HTTP request to the LoginRadius API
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
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err == nil {
			return nil, fmt.Errorf("API error (status %d, code %d): %s - %s", resp.StatusCode, errResp.ErrorCode, errResp.Message, errResp.Description)
		}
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
	resultText := fmt.Sprintf("Found %d webhook(s):\n\n", len(response.Data))
	for i, webhook := range response.Data {
		resultText += fmt.Sprintf("%d. Webhook ID: %s\n", i+1, webhook.ID)
		resultText += fmt.Sprintf("   Name: %s\n", webhook.Name)
		resultText += fmt.Sprintf("   Target URL: %s\n", webhook.TargetUrl)
		resultText += fmt.Sprintf("   Event: %s\n", webhook.Event)
		resultText += fmt.Sprintf("   Created: %s\n", webhook.CreatedDate)
		resultText += fmt.Sprintf("   Last Modified: %s\n", webhook.LastModifiedDate)
		if webhook.SecretName != "" {
			resultText += fmt.Sprintf("   Secret Name: %s\n", webhook.SecretName)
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

// getWebhook handles the get_webhook tool
func (ws *WebhookServer) getWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Getting webhook...")

	hookID, ok := args["hookId"].(string)
	if !ok || hookID == "" {
		return mcp.NewToolResultError("Missing required parameter: hookId"), nil
	}

	endpoint := fmt.Sprintf("/webhooks/%s", hookID)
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
	resultText += fmt.Sprintf("Target URL: %s\n", webhook.TargetUrl)
	resultText += fmt.Sprintf("Event: %s\n", webhook.Event)
	resultText += fmt.Sprintf("Created: %s\n", webhook.CreatedDate)
	resultText += fmt.Sprintf("Last Modified: %s\n", webhook.LastModifiedDate)
	if webhook.SecretName != "" {
		resultText += fmt.Sprintf("Secret Name: %s\n", webhook.SecretName)
	}
	if len(webhook.Headers) > 0 {
		resultText += fmt.Sprintf("Headers: %v\n", webhook.Headers)
	}
	if len(webhook.QueryParams) > 0 {
		resultText += fmt.Sprintf("Query Params: %v\n", webhook.QueryParams)
	}
	if webhook.Authentication != nil {
		resultText += fmt.Sprintf("Auth Type: %s\n", webhook.Authentication.AuthType)
		if webhook.Authentication.BasicAuth != nil {
			resultText += fmt.Sprintf("  Username: %s\n", webhook.Authentication.BasicAuth.Username)
		}
	}

	return mcp.NewToolResultText(resultText), nil
}

// createWebhook handles the create_webhook tool
func (ws *WebhookServer) createWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Creating webhook...")

	// Extract and validate required parameters
	event, ok := args["event"].(string)
	if !ok || event == "" {
		return mcp.NewToolResultError("Missing required parameter: event"), nil
	}

	targetUrl, ok := args["targetUrl"].(string)
	if !ok || targetUrl == "" {
		return mcp.NewToolResultError("Missing required parameter: targetUrl"), nil
	}

	createModel := WebhookSubscriptionCreateModel{
		Event:     event,
		TargetUrl: targetUrl,
	}

	// Optional parameters
	if name, ok := args["name"].(string); ok {
		createModel.Name = name
	}

	if secretName, ok := args["secretName"].(string); ok {
		createModel.SecretName = secretName
	}

	if customObjects, ok := args["customObjects"].(string); ok {
		createModel.CustomObjects = customObjects
	}

	if headers, ok := args["headers"].(map[string]interface{}); ok {
		createModel.Headers = make(map[string]string)
		for k, v := range headers {
			if strVal, ok := v.(string); ok {
				createModel.Headers[k] = strVal
			}
		}
	}

	if queryParams, ok := args["queryParams"].(map[string]interface{}); ok {
		createModel.QueryParams = make(map[string]string)
		for k, v := range queryParams {
			if strVal, ok := v.(string); ok {
				createModel.QueryParams[k] = strVal
			}
		}
	}

	// Handle authentication
	if auth, ok := args["authentication"].(map[string]interface{}); ok {
		authType, _ := auth["authType"].(string)
		if authType != "" {
			createModel.Authentication = &WebhookAuthentication{
				AuthType: authType,
			}

			if authType == "Basic" {
				if basicAuth, ok := auth["basicAuth"].(map[string]interface{}); ok {
					username, _ := basicAuth["username"].(string)
					password, _ := basicAuth["password"].(string)
					createModel.Authentication.BasicAuth = &BasicAuthWebhook{
						Username: username,
						Password: &password,
					}
				}
			} else if authType == "Bearer" {
				if bearerToken, ok := auth["bearerToken"].(map[string]interface{}); ok {
					token, _ := bearerToken["token"].(string)
					createModel.Authentication.BearerToken = &BearerToken{
						Token: &token,
					}
				}
			}
		}
	}

	respBody, err := ws.makeAPIRequest(ctx, "POST", "/webhooks", createModel)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to create webhook: %v", err)), nil
	}

	var webhook WebhookSubscription
	if err := json.Unmarshal(respBody, &webhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook created successfully!\n\n")
	resultText += fmt.Sprintf("ID: %s\n", webhook.ID)
	resultText += fmt.Sprintf("Name: %s\n", webhook.Name)
	resultText += fmt.Sprintf("Target URL: %s\n", webhook.TargetUrl)
	resultText += fmt.Sprintf("Event: %s\n", webhook.Event)

	return mcp.NewToolResultText(resultText), nil
}

// updateWebhook handles the update_webhook tool
func (ws *WebhookServer) updateWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Updating webhook...")

	// Extract and validate required parameters
	hookID, ok := args["hookId"].(string)
	if !ok || hookID == "" {
		return mcp.NewToolResultError("Missing required parameter: hookId"), nil
	}

	targetUrl, ok := args["targetUrl"].(string)
	if !ok || targetUrl == "" {
		return mcp.NewToolResultError("Missing required parameter: targetUrl"), nil
	}

	updateModel := WebhookSubscriptionUpdateModel{
		TargetUrl: targetUrl,
	}

	// Optional parameters
	if name, ok := args["name"].(string); ok {
		updateModel.Name = &name
	}

	if secretName, ok := args["secretName"].(string); ok {
		updateModel.SecretName = secretName
	}

	if customObjects, ok := args["customObjects"].(string); ok {
		updateModel.CustomObjects = customObjects
	}

	if headers, ok := args["headers"].(map[string]interface{}); ok {
		updateModel.Headers = make(map[string]string)
		for k, v := range headers {
			if strVal, ok := v.(string); ok {
				updateModel.Headers[k] = strVal
			}
		}
	}

	if queryParams, ok := args["queryParams"].(map[string]interface{}); ok {
		updateModel.QueryParams = make(map[string]string)
		for k, v := range queryParams {
			if strVal, ok := v.(string); ok {
				updateModel.QueryParams[k] = strVal
			}
		}
	}

	// Handle authentication
	if auth, ok := args["authentication"].(map[string]interface{}); ok {
		authType, _ := auth["authType"].(string)
		if authType != "" {
			updateModel.Authentication = &WebhookAuthentication{
				AuthType: authType,
			}

			if authType == "Basic" {
				if basicAuth, ok := auth["basicAuth"].(map[string]interface{}); ok {
					username, _ := basicAuth["username"].(string)
					password, _ := basicAuth["password"].(string)
					updateModel.Authentication.BasicAuth = &BasicAuthWebhook{
						Username: username,
						Password: &password,
					}
				}
			} else if authType == "Bearer" {
				if bearerToken, ok := auth["bearerToken"].(map[string]interface{}); ok {
					token, _ := bearerToken["token"].(string)
					updateModel.Authentication.BearerToken = &BearerToken{
						Token: &token,
					}
				}
			}
		}
	}

	endpoint := fmt.Sprintf("/webhooks/%s", hookID)
	respBody, err := ws.makeAPIRequest(ctx, "PUT", endpoint, updateModel)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to update webhook: %v", err)), nil
	}

	var webhook WebhookSubscription
	if err := json.Unmarshal(respBody, &webhook); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Webhook updated successfully!\n\n")
	resultText += fmt.Sprintf("ID: %s\n", webhook.ID)
	resultText += fmt.Sprintf("Name: %s\n", webhook.Name)
	resultText += fmt.Sprintf("Target URL: %s\n", webhook.TargetUrl)
	resultText += fmt.Sprintf("Event: %s\n", webhook.Event)
	resultText += fmt.Sprintf("Last Modified: %s\n", webhook.LastModifiedDate)

	return mcp.NewToolResultText(resultText), nil
}

// deleteWebhook handles the delete_webhook tool
func (ws *WebhookServer) deleteWebhook(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	log.Println("Deleting webhook...")

	hookID, ok := args["hookId"].(string)
	if !ok || hookID == "" {
		return mcp.NewToolResultError("Missing required parameter: hookId"), nil
	}

	endpoint := fmt.Sprintf("/webhooks/%s", hookID)
	respBody, err := ws.makeAPIRequest(ctx, "DELETE", endpoint, nil)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to delete webhook: %v", err)), nil
	}

	var response DeleteResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	if response.IsDeleted {
		return mcp.NewToolResultText(fmt.Sprintf("Webhook %s deleted successfully!", hookID)), nil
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

	// The API returns an array of event strings
	var events []string
	if err := json.Unmarshal(respBody, &events); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to parse response: %v", err)), nil
	}

	resultText := fmt.Sprintf("Available webhook events (%d):\n\n", len(events))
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
		Name:    "loginradius-webhook-manager",
		Version: "1.0.0",
	})

	// Register list_webhooks tool
	server.AddTool(mcp.Tool{
		Name:        "list_webhooks",
		Description: "List all webhook configurations for the tenant",
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: map[string]interface{}{},
		},
	}, webhookServer.listWebhooks)

	// Register get_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "get_webhook",
		Description: "Retrieve a specific webhook configuration by its ID",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"hookId": map[string]interface{}{
					"type":        "string",
					"description": "The unique ID of the webhook to retrieve",
				},
			},
			Required: []string{"hookId"},
		},
	}, webhookServer.getWebhook)

	// Register create_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "create_webhook",
		Description: "Create a new webhook configuration",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"event": map[string]interface{}{
					"type":        "string",
					"description": "The event that triggers the webhook (e.g., Login, Register, UpdateProfile, etc.)",
					"enum": []string{
						"Login", "Register", "UpdateProfile", "ResetPassword", "ChangePassword",
						"EmailVerification", "AddEmail", "RemoveEmail", "BlockAccount", "DeleteAccount",
						"SetUsername", "AssignRoles", "UnassignRoles", "SetPassword", "LinkAccount",
						"UnlinkAccount", "UpdatePhoneId", "VerifyPhoneNumber", "InvalidateEmailVerification",
						"RemoveRoleContext", "CreateCustomObject", "UpdateCustomObject", "DeleteCustomObject",
						"InvalidatePhoneVerification", "RemovePhoneId", "ConsentProfileUpdate", "SetPIN",
						"ResetPIN", "ChangePIN", "UpdateUid", "OrgCreated", "OrgUpdated", "OrgDeleted",
						"OrgRoleCreated", "OrgRoleUpdated", "OrgRoleDeleted", "OrgConnectionCreated",
						"OrgConnectionUpdated", "OrgConnectionDeleted", "OrgMembershipCreated",
						"OrgMembershipUpdated", "OrgMembershipDeleted", "OrgInvitationCreated",
					},
				},
				"targetUrl": map[string]interface{}{
					"type":        "string",
					"description": "The target URL for the webhook",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Optional name for the webhook",
				},
				"secretName": map[string]interface{}{
					"type":        "string",
					"description": "Optional secret name for the webhook",
				},
				"customObjects": map[string]interface{}{
					"type":        "string",
					"description": "Optional custom objects associated with the webhook",
				},
				"headers": map[string]interface{}{
					"type":        "object",
					"description": "Optional headers to include in webhook requests",
				},
				"queryParams": map[string]interface{}{
					"type":        "object",
					"description": "Optional query parameters to include in webhook requests",
				},
				"authentication": map[string]interface{}{
					"type":        "object",
					"description": "Optional authentication configuration",
					"properties": map[string]interface{}{
						"authType": map[string]interface{}{
							"type": "string",
							"enum": []string{"Basic", "Bearer"},
						},
						"basicAuth": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"username": map[string]interface{}{"type": "string"},
								"password": map[string]interface{}{"type": "string"},
							},
						},
						"bearerToken": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"token": map[string]interface{}{"type": "string"},
							},
						},
					},
				},
			},
			Required: []string{"event", "targetUrl"},
		},
	}, webhookServer.createWebhook)

	// Register update_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "update_webhook",
		Description: "Update an existing webhook configuration",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"hookId": map[string]interface{}{
					"type":        "string",
					"description": "The unique ID of the webhook to update",
				},
				"targetUrl": map[string]interface{}{
					"type":        "string",
					"description": "The new target URL for the webhook",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "Optional new name for the webhook",
				},
				"secretName": map[string]interface{}{
					"type":        "string",
					"description": "Optional new secret name for the webhook",
				},
				"customObjects": map[string]interface{}{
					"type":        "string",
					"description": "Optional new custom objects",
				},
				"headers": map[string]interface{}{
					"type":        "object",
					"description": "Optional new headers (use empty object {} to reset)",
				},
				"queryParams": map[string]interface{}{
					"type":        "object",
					"description": "Optional new query parameters (use empty object {} to reset)",
				},
				"authentication": map[string]interface{}{
					"type":        "object",
					"description": "Optional new authentication configuration",
					"properties": map[string]interface{}{
						"authType": map[string]interface{}{
							"type": "string",
							"enum": []string{"Basic", "Bearer"},
						},
						"basicAuth": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"username": map[string]interface{}{"type": "string"},
								"password": map[string]interface{}{"type": "string"},
							},
						},
						"bearerToken": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"token": map[string]interface{}{"type": "string"},
							},
						},
					},
				},
			},
			Required: []string{"hookId", "targetUrl"},
		},
	}, webhookServer.updateWebhook)

	// Register delete_webhook tool
	server.AddTool(mcp.Tool{
		Name:        "delete_webhook",
		Description: "Delete a webhook configuration by its ID",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"hookId": map[string]interface{}{
					"type":        "string",
					"description": "The unique ID of the webhook to delete",
				},
			},
			Required: []string{"hookId"},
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

	log.Println("Starting LoginRadius Webhook Manager MCP server...")
	log.Printf("API Base URL: %s", webhookServer.apiBaseURL)
	if webhookServer.bearerToken == "" {
		log.Println("WARNING: No bearer token configured. Set WEBHOOK_BEARER_TOKEN environment variable.")
	}

	// Start the server using stdio transport
	if err := server.Serve(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
