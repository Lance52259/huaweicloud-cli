# DeleteApp

This API is used to delete a specified component.

- Service: APM (APM)
- API Version: v1
- Request: `DELETE /v1/apm2/openapi/cmdb/apps/delete-app/{{application_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{'ok'=\"ok\"}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
