# DeleteAiApp

Delete specified AI application

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/aiguard/aiapps/{{app_id}}`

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
  --keep_policy
    required    boolean    query    **Parameter Description:**
    Whether to retain associated policies
    **Constraints:**
    N/A
    **Value Range:**
    true, false
    **Default Value:**
    N/A
```

## Examples

```bash
hcloud WAF DeleteAiApp --cli-profile=profileName --project_id=value --app_id=value --keep_policy=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
