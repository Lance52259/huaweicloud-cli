# UpdateAiAppPolicy

Update policies associated with AI Application

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/aiapps/{{app_id}}/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    **Parameter Description:**
    AI Application ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --policy_id
    required    string    body    Policy ID to associate with the application
```

## Examples

```bash
hcloud WAF UpdateAiAppPolicy --cli-profile=profileName --project_id=value --app_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    AI application ID
  name
    string    AI application name
  description
    string    Application description
  createTime
    integer    Creation timestamp (millisecond Unix timestamp)
  protectStatus
    integer    Protection status (0: disabled, 1: enabled)
  policy.id
    string    Policy ID
  policy.name
    string    Policy name
  policy.description
    string    Policy description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createTime": 0,
  "description": "string",
  "id": "string",
  "name": "string",
  "policy": {
    "description": "string",
    "id": "string",
    "name": "string"
  },
  "protectStatus": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
