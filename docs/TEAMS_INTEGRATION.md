# Microsoft Teams Bridge Integration

## Overview

The incident manager includes a Microsoft Teams bridge plugin that automatically creates Teams meetings when incidents are created. This guide explains the architecture, setup, and testing procedures.

## Architecture

### Authentication Flow

The Teams bridge uses **delegated permissions** (on-behalf-of flow) with Azure Graph API:

```
┌─────────────────────────────────────────────────────────┐
│  Azure App Registration                                 │
│                                                         │
│  - Tenant ID: identifies your Azure AD tenant           │
│  - Client ID: identifies the app registration           │
│  - Client Secret: authenticates the app                 │
│                                                         │
│  Permission: OnlineMeetings.ReadWrite (Graph API)       │
│  Flow: Application credentials → OAuth2 token           │
└─────────────────────────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────┐
│  Incident Manager (im-core)                             │
│                                                         │
│  POST /api/incident {bridge: {mode: "create"}}          │
│  → creates Teams meeting via /me/onlineMeetings         │
│  → stores meeting ID and join URL in database           │
│                                                         │
│  POST /api/incidents/:id/bridge/participants            │
│  → resolves participant email to Azure AD user ID       │
│  → adds participant to existing Teams meeting           │
└─────────────────────────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────┐
│  Microsoft Graph API (v1.0)                             │
│                                                         │
│  POST /me/onlineMeetings                                │
│  → creates Teams meeting                                │
│  → returns joinUrl and meeting ID                       │
│                                                         │
│  GET /users/{email}                                     │
│  → resolves user email to Azure AD user ID              │
│                                                         │
│  PATCH /me/onlineMeetings/{meetingId}                   │
│  → adds participants to existing meeting                │
└─────────────────────────────────────────────────────────┘
```

### Why No `TEAMS_ORGANIZER_UPN`?

The implementation uses delegated permissions, which means:
- Meetings are created by the signed-in user (from the OAuth token)
- The organizer is automatically inferred from the token scope
- No service account UPN is needed
- Each request is authenticated by the app credentials, not a specific user

This is different from application permissions flow (which would require a specific service account organizer).

## Environment Setup

### 1. Register Azure App

1. Go to [Azure Portal → App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)
2. Click **New registration**
3. Name: `incident-manager-bridge`
4. Leave redirect URI blank (this is a backend service, not a web app)
5. Click **Register**

### 2. Capture Credentials

From the app's **Overview** page, copy:
- **Application (client) ID** → `TEAMS_CLIENT_ID`
- **Directory (tenant) ID** → `TEAMS_TENANT_ID`

### 3. Grant API Permissions

1. In the app, go to **API Permissions**
2. Click **Add a permission**
3. Select **Microsoft Graph** → **Application permissions**
4. Search for `OnlineMeetings.ReadWrite` and check it
5. Click **Add permissions**
6. Click **Grant admin consent for [Tenant Name]** (requires admin privileges)

### 4. Create Client Secret

1. In the app, go to **Certificates & secrets**
2. Click **New client secret**
3. Add description: `incident-manager-bridge`
4. Expiry: 12 months (recommended for production)
5. Click **Add**
6. **Copy the secret value immediately** (only shown once) → `TEAMS_CLIENT_SECRET`

### 5. Configure Environment

Update `.env` in the repo root:

```bash
TEAMS_TENANT_ID=<your-tenant-id>
TEAMS_CLIENT_ID=<your-client-id>
TEAMS_CLIENT_SECRET=<your-client-secret>
```

**⚠️ Important**: Never commit `.env` to version control. Add `.env` to `.gitignore`.

## Testing Procedures

### Prerequisites

- Docker (for PostgreSQL)
- `curl` or Postman for HTTP requests
- Valid `.env` with all three Teams environment variables set
- Active Teams license on your account

### Test 1: Start Services

```bash
# From repo root
docker-compose up -d

# Start the server
go run ./im-core/cmd/server/main.go
```

Expected output:
```
Server starting port=8080 health=http://localhost:8080/healthz
```

### Test 2: Health Check

```bash
curl http://localhost:8080/healthz
```

Expected response:
```json
{"status":"healthy"}
```

### Test 3: Create Incident with Teams Bridge

```bash
INCIDENT_ID=$(curl -s -X POST http://localhost:8080/api/incident \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Production Database Down",
    "description": "Main database cluster is offline",
    "severity": "critical",
    "service": "database",
    "workflow": {"name": "default"},
    "assignment": {
      "team_id": "platform-team",
      "incident_commander": "commander@yourtenant.onmicrosoft.com"
    },
    "customer": {"customer_id": null},
    "bridge": {
      "mode": "create",
      "name": "War Room - DB Incident"
    }
  }' | jq -r '.id')

echo "Created incident: $INCIDENT_ID"
```

Expected response:
```json
{
  "id": "inc_abc123...",
  "title": "Production Database Down",
  "severity": "critical",
  "bridge": {
    "id": "br_xyz789...",
    "provider": "teams",
    "external_id": "meetingId_...",
    "url": "https://teams.microsoft.com/l/meetup-join/...",
    "metadata": {
      "meeting_subject": "Production Database Down",
      "online_meeting_id": "meetingId_..."
    }
  }
  ...
}
```

- **Verification**:
- Response includes a Teams meeting URL
- URL is clickable and opens Teams meeting directly
- Meeting appears in Teams calendar with subject "Production Database Down"

### Test 4: Retrieve Bridge Details

```bash
curl http://localhost:8080/api/incidents/$INCIDENT_ID/bridge | jq .
```

Expected response:
```json
{
  "id": "br_xyz789...",
  "provider": "teams",
  "external_id": "meetingId_...",
  "url": "https://teams.microsoft.com/l/meetup-join/...",
  "metadata": {
    "meeting_subject": "Production Database Down",
    "online_meeting_id": "meetingId_..."
  }
}
```

### Test 5: Add Single Participant

```bash
curl -s -X POST http://localhost:8080/api/incidents/$INCIDENT_ID/bridge/participants \
  -H "Content-Type: application/json" \
  -d '{
    "email": "oncall-engineer@yourtenant.onmicrosoft.com",
    "name": "On-Call Engineer"
  }' | jq .
```

Expected response:
```json
{
  "success": true,
  "message": "Participant added",
  "participant": {
    "email": "oncall-engineer@yourtenant.onmicrosoft.com",
    "name": "On-Call Engineer"
  }
}
```

- **Verification**:
- User receives Teams notification with meeting invite
- User appears in Teams meeting roster
- Bridge metadata now includes participant email

### Test 6: Add Multiple Participants

```bash
for email in "team-lead@yourtenant.onmicrosoft.com" \
             "sre-1@yourtenant.onmicrosoft.com" \
             "sre-2@yourtenant.onmicrosoft.com"; do
  curl -s -X POST http://localhost:8080/api/incidents/$INCIDENT_ID/bridge/participants \
    -H "Content-Type: application/json" \
    -d "{\"email\": \"$email\", \"name\": \"Team Member\"}" | jq .
done
```

- **Verification**:
- All users are added to the meeting
- Each user gets a Teams notification
- Meeting now has 4+ participants (organizer + 3 added)

### Test 7: Database Persistence

```bash
# Connect to PostgreSQL
psql -h localhost -U postgres -d mydb

# Query bridges table
SELECT id, provider, external_id, url
FROM bridges
WHERE incident_id = 'inc_abc123...';
```

Expected output:
```
                    id                    | provider |     external_id      |                                  url
------------------------------------------|----------|----------------------|---------|
 br_xyz789...                             | teams    | meetingId_...        | https://teams.microsoft.com/l/meetup-join/...
```

- **Verification**: Bridge record persisted with correct Teams meeting ID and URL.

## Troubleshooting

### Error: `401 Unauthorized` or `invalid credentials`

**Cause**: Tenant ID, Client ID, or Client Secret is incorrect

**Solution**:
1. Go to Azure Portal and re-check all three values
2. Ensure Client Secret hasn't expired (check **Certificates & secrets**)
3. If expired, create a new secret and update `.env`

### Error: `TEAMS_CLIENT_SECRET must be set`

**Cause**: `.env` file missing the secret or file not loaded

**Solution**:
1. Verify `.env` exists in repo root
2. Check `.env` has all three variables:
   ```bash
   cat .env | grep TEAMS_
   ```
3. Restart the server to reload `.env`

### Error: `Insufficient permissions`

**Cause**: App doesn't have `OnlineMeetings.ReadWrite` permission or admin consent missing

**Solution**:
1. Go to Azure app → **API Permissions**
2. Verify `OnlineMeetings.ReadWrite` is listed
3. Check status: should say "Granted for [Tenant]"
4. If not granted, click **Grant admin consent**

### Error: `Azure AD user not found`

**Cause**: Participant email doesn't exist in your Azure AD

**Solution**:
1. Verify the email is a valid Azure AD user
2. Ensure the user has a Teams license
3. Try with your own email first to test

### Meeting created but URL doesn't open

**Cause**: Browser/Teams not authenticated or URL format issue

**Solution**:
1. Copy the full URL from the API response
2. Paste into Teams search bar directly
3. Or use Teams desktop app and search for the meeting by name

## Code Structure

### File Organization

```
sprinklr-im/plugins/teams/
├── config.go              # Configuration loading from environment
├── graph_client.go        # Microsoft Graph API interactions
└── plugin.go              # BridgePlugin interface implementation

im-core/internal/handler/
├── incident.go            # HTTP handler for incident operations
├── router.go              # Route setup
└── incident_test.go       # Unit tests

im-core/cmd/server/
└── main.go                # Server startup and plugin registration
```

### Key Functions

**`config.go`**:
- `LoadConfigFromEnv()` - Reads Teams config from `.env`

**`graph_client.go`**:
- `acquireAppToken()` - Gets OAuth2 access token from Azure
- `CreateMeeting()` - Creates Teams meeting via `/me/onlineMeetings`
- `ResolveAADUser()` - Resolves email to Azure AD user ID
- `AddParticipantToMeeting()` - Adds user to existing meeting

**`plugin.go`**:
- `CreateBridge()` - Implements BridgePlugin.CreateBridge
- `AddParticipant()` - Implements BridgePlugin.AddParticipant

**`main.go`**:
- Registers Teams plugin on startup

## Monitoring & Debugging

### Enable Verbose Logging

The server uses structured JSON logging. Modify `main.go` to add request logging:

```go
router.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
    return fmt.Sprintf("[%s] %s %s %d\n",
        param.TimeStamp.Format(time.RFC3339),
        param.Request.Method,
        param.Request.RequestURI,
        param.StatusCode,
    )
}))
```

### Check Bridge Status in Database

```sql
SELECT 
  b.id,
  b.provider,
  b.external_id,
  b.url,
  b.metadata,
  i.title
FROM bridges b
JOIN incidents i ON b.incident_id = i.id
ORDER BY b.created_at DESC
LIMIT 10;
```

### Monitor Graph API Calls

Set `DEBUG=1` environment variable (if implemented):

```bash
DEBUG=1 go run ./im-core/cmd/server/main.go
```

## Next Steps

### Future Enhancements

1. **Webhook Integration**: Listen to Teams meeting events (participant joined, left)
2. **Recording Management**: Automatically record and archive incident meetings
3. **Meeting Templates**: Support custom meeting agendas and backgrounds
4. **Participant Roles**: Assign organizer/presenter roles during addition
5. **Calendar Integration**: Sync to outlook/calendar with incident metadata
6. **Meeting Cleanup**: Auto-archive meetings after incident resolution

### Production Checklist

- [ ] Client Secret stored securely (not in version control)
- [ ] Environment variables validated at startup
- [ ] Logging configured for audit trail
- [ ] Database backups scheduled
- [ ] API rate limiting configured for Graph API
- [ ] Error handling and retries tested
- [ ] Monitoring alerts set up for failed meetings
- [ ] Teams license verified for organizer account

## References

- [Microsoft Graph API: OnlineMeetings](https://learn.microsoft.com/en-us/graph/api/resources/onlinemeeting)
- [Azure App Registration Guide](https://learn.microsoft.com/en-us/graph/auth-register-app-v2)
- [OAuth 2.0 Client Credentials Flow](https://learn.microsoft.com/en-us/azure/active-directory/develop/v2-oauth2-client-creds-grant-flow)
