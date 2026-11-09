# ListImpersonationTokens

This API is used to obtain the personal access token of a user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/users/impersonation-tokens`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**
    Search content.
  --state
    optional    string    query    **Definition**:
    Status. all: all; active: active; inactive: inactive.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value",
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**:
    Unique ID
  [N].name
    string    **Definition:**
    Name.
    **Value range:**
    1 to 1,000 characters.
  [N].revoked
    boolean    **Definition:**
    Cancel or not.
  [N].created_at
    string    **Definition:**
    Creation time.
    **Value range:**
    1 to 1,000 characters.
  [N].scopes.[N]
    array<string>    **Definition:**
    Scope permission.
    **Value range:**
    0 to 1,000 characters.
  [N].active
    boolean    **Definition:**
    Whether it is available.
  [N].expires_at
    string    **Definition:**
    Expiration time.
    **Value range:**
    1 to 1,000 characters.
  [N].impersonation
    boolean    **Definition:**
    Whether the token is a personal token.
  [N].description
    string    **Definition:**
    Description.
    **Value range:**
    1 to 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "active": false,
    "created_at": "2025-02-28T17:04:03+08:00",
    "description": null,
    "expires_at": "2025-03-30T00:00:00+08:00",
    "id": 27169,
    "impersonation": true,
    "name": "ss",
    "revoked": false,
    "scopes": [
      "download\rpush"
    ]
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
