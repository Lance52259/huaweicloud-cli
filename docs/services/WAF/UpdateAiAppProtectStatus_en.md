# UpdateAiAppProtectStatus

Enable or disable protection function of AI application

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/aiapps/{{app_id}}/protect-status`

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
  --protect_status
    required    integer    body    Protection status (0: disabled, 1: enabled)
```

## Examples

```bash
hcloud WAF UpdateAiAppProtectStatus --cli-profile=profileName --project_id=value --app_id=value --protect_status=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  appId
    string    AI application ID
  protect_status
    integer    Protection status (0: disabled, 1: enabled)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "appId": "string",
  "protect_status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
