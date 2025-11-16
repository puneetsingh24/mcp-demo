# LoginRadius Webhook Manager MCP Server

A Golang MCP (Model Context Protocol) server for managing webhooks through the LoginRadius API.

## Features

This MCP server provides six tools for webhook management:

1. **list_webhooks** - List all webhook configurations
2. **add_webhook** - Create a new webhook configuration
3. **update_webhook** - Update an existing webhook configuration
4. **get_webhook_by_id** - Retrieve details of a specific webhook
5. **delete_webhook** - Delete a webhook configuration
6. **list_webhook_events** - List all available webhook events

## Prerequisites

- Go 1.21 or higher
- LoginRadius account with webhook management enabled
- M2M Bearer token for API authentication

## Installation

1. Clone the repository:
```bash
git clone https://github.com/puneetsingh24/mcp-demo.git
cd mcp-demo
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your API credentials
```

## Configuration

Set the following environment variables:

- `WEBHOOK_API_URL` - Base URL of LoginRadius webhook API (default: https://api.loginradius.com/v2/manage)
- `WEBHOOK_BEARER_TOKEN` - M2M Bearer token for API authentication

## Usage

### Running the Server

```bash
export WEBHOOK_BEARER_TOKEN="your-m2m-bearer-token-here"
export WEBHOOK_API_URL="https://api.loginradius.com/v2/manage"
go run main.go
```

### Building the Binary

```bash
go build -o webhook-manager .
./webhook-manager
```

## MCP Tools

### 1. list_webhooks

Lists all webhook configurations from the LoginRadius API.

**Parameters:** None

**Example Response:**
```
Found 2 webhooks:

1. Webhook ID: wh_001
   Name: Login Webhook
   Target URL: https://example.com/webhook/login
   Event: Login
   Created: 2025-04-08T12:00:00Z
   Last Modified: 2025-04-08T12:30:00Z

2. Webhook ID: wh_002
   Name: Registration Webhook
   Target URL: https://example.com/webhook/register
   Event: Register
   Created: 2025-04-08T13:00:00Z
```

### 2. add_webhook

Creates a new webhook configuration.

**Parameters:**
- `target_url` (required, string) - The webhook target URL endpoint
- `event` (required, string) - The event that triggers the webhook (e.g., Login, Register, UpdateProfile)
- `name` (optional, string) - Name for the webhook
- `secret_name` (optional, string) - Secret name for the webhook
- `custom_objects` (optional, string) - Custom objects associated with the webhook
- `headers` (optional, object) - Headers to include in webhook requests
- `query_params` (optional, object) - Query parameters to include in webhook requests
- `authentication` (optional, object) - Authentication configuration (Basic or Bearer)

**Example:**
```json
{
  "target_url": "https://example.com/webhook/login",
  "event": "Login",
  "name": "Production Login Webhook",
  "secret_name": "my-secret",
  "headers": {
    "x-custom-header": "value"
  },
  "query_params": {
    "apikey": "12345"
  },
  "authentication": {
    "auth_type": "Basic",
    "basic_auth": {
      "username": "admin",
      "password": "password123"
    }
  }
}
```

### 3. update_webhook

Updates an existing webhook configuration.

**Parameters:**
- `webhook_id` (required, string) - The ID of the webhook to update
- `target_url` (required, string) - The new webhook target URL endpoint
- `name` (optional, string) - New name for the webhook
- `secret_name` (optional, string) - New secret name
- `custom_objects` (optional, string) - Custom objects
- `headers` (optional, object) - Headers to include in webhook requests
- `query_params` (optional, object) - Query parameters
- `authentication` (optional, object) - Authentication configuration

**Example:**
```json
{
  "webhook_id": "wh_001",
  "target_url": "https://example.com/webhook/login-v2",
  "name": "Updated Login Webhook",
  "headers": {
    "x-updated-header": "new-value"
  }
}
```

### 4. get_webhook_by_id

Retrieves details of a specific webhook by its ID.

**Parameters:**
- `webhook_id` (required, string) - The ID of the webhook to retrieve

**Example:**
```json
{
  "webhook_id": "wh_001"
}
```

### 5. delete_webhook

Deletes a webhook configuration by its ID.

**Parameters:**
- `webhook_id` (required, string) - The ID of the webhook to delete

**Example:**
```json
{
  "webhook_id": "wh_001"
}
```

### 6. list_webhook_events

Lists all available webhook events that can be subscribed to.

**Parameters:** None

**Example Response:**
```
Available Webhook Events (40):

1. Login
2. Register
3. UpdateProfile
4. ResetPassword
5. ChangePassword
6. EmailVerification
...
```

## API Integration

This server integrates with the LoginRadius Webhook Management API:

**Base URL:** `https://api.loginradius.com/v2/manage`

**Endpoints:**
- `GET /webhooks` - List all webhook configurations
- `POST /webhooks` - Create a new webhook configuration
- `GET /webhooks/{hookId}` - Retrieve a specific webhook by ID
- `PUT /webhooks/{hookId}` - Update an existing webhook
- `DELETE /webhooks/{hookId}` - Delete a webhook configuration
- `GET /webhooks/events` - List all available webhook events

**Authentication:**
All requests include:
- `Authorization: Bearer {M2M-token}` header
- `Content-Type: application/json` header
- `Accept: application/json` header

**Supported Events:**
Login, Register, UpdateProfile, ResetPassword, ChangePassword, EmailVerification, AddEmail, RemoveEmail, BlockAccount, DeleteAccount, SetUsername, AssignRoles, UnassignRoles, SetPassword, LinkAccount, UnlinkAccount, UpdatePhoneId, VerifyPhoneNumber, and many more.

## Development

### Project Structure

```
mcp-demo/
├── main.go           # Main server implementation
├── go.mod            # Go module dependencies
├── go.sum            # Dependency checksums
├── .env.example      # Example environment variables
└── README.md         # This file
```

### Testing

You can test the server using an MCP client or by sending JSON-RPC messages via stdin/stdout.

## Troubleshooting

- **"Warning: WEBHOOK_BEARER_TOKEN not set"** - Make sure to set the `WEBHOOK_BEARER_TOKEN` environment variable
- **API request failed** - Check that your API URL and bearer token are correct
- **Connection errors** - Verify network connectivity to the API endpoint

## License

MIT
