# ShowMasterAddress

This API is used to obtain the PodLB address of the master service based on the region name.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/systemmng/get-master-address`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region_name
    required    string    query    Region name.
```

## Examples

```bash
hcloud APM ShowMasterAddress --cli-profile=profileName --region_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "master_address": "https://*.*.*.*:31333",
  "region_name": "cn-north-4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
