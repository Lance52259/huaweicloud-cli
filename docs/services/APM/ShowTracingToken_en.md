# ShowTracingToken

This API is used to obtain the token of an application for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/tracing/business/token/{{business_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token": "demo token"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
