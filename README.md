# Webhook Manager MCP Server

A Golang MCP (Model Context Protocol) server for managing webhooks through a third-party API.

## Features

This MCP server provides three tools for webhook management:

1. **list_webhooks** - List all webhooks from the API
2. **add_webhook** - Create a new webhook
3. **update_webhook** - Update an existing webhook

## Prerequisites

- Go 1.21 or higher
- A third-party API that supports webhook management
- Bearer token for API authentication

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

- `WEBHOOK_API_URL` - Base URL of your webhook API (default: https://api.example.com/v1)
- `WEBHOOK_BEARER_TOKEN` - Bearer token for API authentication

## Usage

### Running the Server

```bash
export WEBHOOK_BEARER_TOKEN="your-bearer-token-here"
export WEBHOOK_API_URL="https://api.example.com/v1"
go run main.go
```

### Building the Binary

```bash
go build -o webhook-manager .
./webhook-manager
```

## MCP Tools

### 1. list_webhooks

Lists all webhooks from the API.

**Parameters:** None

**Example Response:**
```
Found 2 webhooks:

1. Webhook ID: wh_123
   URL: https://example.com/webhook1
   Active: true
   Events: [order.created order.updated]
   Description: Production webhook

2. Webhook ID: wh_456
   URL: https://example.com/webhook2
   Active: false
   Events: [user.signup]
```

### 2. add_webhook

Creates a new webhook.

**Parameters:**
- `url` (required, string) - The webhook URL endpoint
- `events` (required, array of strings) - List of events to subscribe to
- `description` (optional, string) - Description for the webhook
- `metadata` (optional, object) - Additional metadata

**Example:**
```json
{
  "url": "https://example.com/my-webhook",
  "events": ["order.created", "order.updated"],
  "description": "Production webhook for orders",
  "metadata": {
    "environment": "production",
    "team": "backend"
  }
}
```

### 3. update_webhook

Updates an existing webhook.

**Parameters:**
- `webhook_id` (required, string) - The ID of the webhook to update
- `url` (optional, string) - New webhook URL endpoint
- `events` (optional, array of strings) - New list of events
- `active` (optional, boolean) - Whether the webhook is active
- `description` (optional, string) - New description
- `metadata` (optional, object) - New metadata

**Example:**
```json
{
  "webhook_id": "wh_123",
  "active": false,
  "description": "Disabled for maintenance"
}
```

## API Integration

The server expects the third-party API to have the following endpoints:

- `GET /webhooks` - List all webhooks
- `POST /webhooks` - Create a new webhook
- `PUT /webhooks/{id}` - Update a webhook

All requests include:
- `Authorization: Bearer {token}` header
- `Content-Type: application/json` header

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
