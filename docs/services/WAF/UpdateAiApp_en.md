# UpdateAiApp

Update name and/or description of AI application

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/aiapps/{{app_id}}`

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
  --description
    optional    string    body    Application description
  --name
    optional    string    body    AI application name
```

## Examples

```bash
hcloud WAF UpdateAiApp --cli-profile=profileName --project_id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  appId
    string    AI application ID
  name
    string    AI application name
  description
    string    Application description
  updateTime
    integer    Update timestamp (millisecond Unix timestamp)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appId": "string",
  "description": "string",
  "name": "string",
  "updateTime": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
