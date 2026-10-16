# ListSupportedRegion

This API is used to query all supported regions.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/region/get-all-supported-region`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud APM ListSupportedRegion --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region_list": [
    {
      "region": "xx-xxxx-xxx",
      "region_id": "xx-xxxx-xxx",
      "region_name": "xxx"
    },
    {
      "region": "mock-region",
      "region_id": "mock-region",
      "region_name": "xxxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
