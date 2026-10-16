# ListImpersonationTokens

This API is used to obtain the personal access token of a user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/users/impersonation-tokens`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsRepo ListImpersonationTokens/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
