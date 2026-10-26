# UpdateAppDisableStatus

This API is used to disable or enable an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/applications/{{app_id}}/disable`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --app_id
    required    string    path    Application ID
  --is_disable
    required    boolean    body    true: Disable. false: Enable.
```

## Examples

```bash
hcloud CodeArtsDeploy UpdateAppDisableStatus --cli-profile=profileName --app_id=value --is_disable=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
