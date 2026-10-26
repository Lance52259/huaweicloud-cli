# DeleteApp

This API is used to delete a specified component.

- Service: APM (APM)
- API Version: v1
- Request: `DELETE /v1/apm2/openapi/cmdb/apps/delete-app/{{application_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID, which is used for authentication.
  --application_id
    required    integer    path    Component ID.
```

## Examples

```bash
hcloud APM DeleteApp --cli-profile=profileName --x-business-id=1 --application_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{'ok'=\"ok\"}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
