# LoginRadius Webhook Manager MCP Server

An MCP (Model Context Protocol) server for managing LoginRadius webhook configurations using the mcp-go SDK.

## Overview

This MCP server provides tools to interact with the LoginRadius Webhook Management API, allowing you to:
- List all webhook configurations
- Get details of a specific webhook
- Create new webhook configurations
- Update existing webhooks
- Delete webhooks
- List available webhook events

## Prerequisites

- Go 1.21 or higher
- LoginRadius M2M Bearer Token (for authentication)
- MCP client that supports the Model Context Protocol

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

3. Build the server:
```bash
go build -o loginradius-webhook-mcp main.go
```

## Configuration

The server requires the following environment variables:

- `WEBHOOK_BEARER_TOKEN` (required): Your LoginRadius M2M Bearer Token for API authentication
- `WEBHOOK_API_URL` (optional): Custom API base URL. Defaults to `https://api.loginradius.com/v2/manage`

### Setting Environment Variables

**Linux/macOS:**
```bash
export WEBHOOK_BEARER_TOKEN="your-bearer-token-here"
```

**Windows (Command Prompt):**
```cmd
set WEBHOOK_BEARER_TOKEN=your-bearer-token-here
```

**Windows (PowerShell):**
```powershell
$env:WEBHOOK_BEARER_TOKEN="your-bearer-token-here"
```

## Usage

### Running the Server

```bash
./loginradius-webhook-mcp
```

The server communicates using stdio transport, so it should be run by an MCP client.

### Available Tools

#### 1. list_webhooks
Lists all webhook configurations for the tenant.

**Parameters:** None

**Example Response:**
```
Found 2 webhook(s):

1. Webhook ID: wh_001
   Name: User Login Webhook
   Target URL: https://example.com/webhook/login
   Event: Login
   Created: 2025-04-08T12:00:00Z
   Last Modified: 2025-04-08T12:30:00Z
```

#### 2. get_webhook
Retrieves details of a specific webhook configuration.

**Parameters:**
- `hookId` (string, required): The unique ID of the webhook

**Example:**
```json
{
  "hookId": "wh_001"
}
```

#### 3. create_webhook
Creates a new webhook configuration.

**Parameters:**
- `event` (string, required): The event type (e.g., "Login", "Register", "UpdateProfile")
- `targetUrl` (string, required): The webhook endpoint URL
- `name` (string, optional): Name for the webhook
- `secretName` (string, optional): Secret name for webhook security
- `customObjects` (string, optional): Custom objects associated with the webhook
- `headers` (object, optional): Custom headers to include in webhook requests
- `queryParams` (object, optional): Query parameters to include in webhook requests
- `authentication` (object, optional): Authentication configuration

**Available Events:**
- Login, Register, UpdateProfile, ResetPassword, ChangePassword
- EmailVerification, AddEmail, RemoveEmail
- BlockAccount, DeleteAccount, SetUsername
- AssignRoles, UnassignRoles, SetPassword
- LinkAccount, UnlinkAccount
- UpdatePhoneId, VerifyPhoneNumber
- CreateCustomObject, UpdateCustomObject, DeleteCustomObject
- OrgCreated, OrgUpdated, OrgDeleted
- OrgRoleCreated, OrgRoleUpdated, OrgRoleDeleted
- OrgConnectionCreated, OrgConnectionUpdated, OrgConnectionDeleted
- OrgMembershipCreated, OrgMembershipUpdated, OrgMembershipDeleted
- OrgInvitationCreated
- And more...

**Example (Basic):**
```json
{
  "event": "Login",
  "targetUrl": "https://example.com/webhook/login",
  "name": "User Login Webhook"
}
```

**Example (With Authentication):**
```json
{
  "event": "Register",
  "targetUrl": "https://example.com/webhook/register",
  "name": "User Registration Webhook",
  "headers": {
    "X-Custom-Header": "custom-value"
  },
  "authentication": {
    "authType": "Basic",
    "basicAuth": {
      "username": "admin",
      "password": "secret123"
    }
  }
}
```

#### 4. update_webhook
Updates an existing webhook configuration.

**Parameters:**
- `hookId` (string, required): The unique ID of the webhook to update
- `targetUrl` (string, required): The new target URL
- `name` (string, optional): New name for the webhook
- `secretName` (string, optional): New secret name
- `customObjects` (string, optional): New custom objects
- `headers` (object, optional): New headers (use `{}` to reset)
- `queryParams` (object, optional): New query parameters (use `{}` to reset)
- `authentication` (object, optional): New authentication configuration

**Example:**
```json
{
  "hookId": "wh_001",
  "targetUrl": "https://example.com/webhook/login-v2",
  "name": "Updated Login Webhook",
  "headers": {
    "X-API-Version": "2.0"
  }
}
```

#### 5. delete_webhook
Deletes a webhook configuration.

**Parameters:**
- `hookId` (string, required): The unique ID of the webhook to delete

**Example:**
```json
{
  "hookId": "wh_001"
}
```

#### 6. list_webhook_events
Lists all available webhook events that can be subscribed to.

**Parameters:** None

**Example Response:**
```
Available webhook events (43):

1. Login
2. Register
3. UpdateProfile
4. ResetPassword
...
```

## Authentication Types

The server supports two authentication types for webhooks:

### Basic Authentication
```json
{
  "authentication": {
    "authType": "Basic",
    "basicAuth": {
      "username": "your-username",
      "password": "your-password"
    }
  }
}
```

### Bearer Token Authentication
```json
{
  "authentication": {
    "authType": "Bearer",
    "bearerToken": {
      "token": "your-bearer-token"
    }
  }
}
```

## Error Handling

The server provides detailed error messages for common scenarios:
- Invalid webhook ID
- Webhook not found
- Target URL not reachable
- Duplicate webhook URL
- Maximum webhook limit exceeded
- Invalid event type
- Authentication failures

Error responses include:
- Error message
- Detailed description
- Error code
- HTTP status code

## API Reference

For complete API documentation, refer to the [LoginRadius Webhook API Documentation](https://www.loginradius.com/docs/).

## Development

### Project Structure
```
mcp-demo/
├── main.go           # MCP server implementation
├── go.mod           # Go module dependencies
└── README.md        # This file
```

### Dependencies
- `github.com/modelcontextprotocol/go-sdk` - MCP SDK for Go

## License

This project is licensed under the MIT License.

## Support

For issues or questions:
- LoginRadius Support: support@loginradius.com
- LoginRadius Website: https://www.loginradius.com

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
