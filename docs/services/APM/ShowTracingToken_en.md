# ShowTracingToken

This API is used to obtain the token of an application for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/tracing/business/token/{{business_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    string    path    Application ID.
```

## Examples

```bash
hcloud APM ShowTracingToken --cli-profile=profileName --x-business-id=1 --business_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token": "demo token"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
