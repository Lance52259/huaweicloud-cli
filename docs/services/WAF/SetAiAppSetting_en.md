# SetAiAppSetting

Update global settings of AI application

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/aiapps/setting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_sign.status
    optional    integer    body    API signature status (0: disabled, 1: enabled)
```

## Examples

```bash
hcloud WAF SetAiAppSetting --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_sign.status
    integer    API signature status (0: disabled, 1: enabled)
  api_sign.source_id
    string    Access key ID
  api_sign.source_secret
    string    Secret access key
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_sign": {
    "source_id": "string",
    "source_secret": "string",
    "status": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
