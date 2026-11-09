# ListRegions

This API is used to query regions.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/regions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud GA ListRegions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  regions.[N].region_id
    string    Specifies the region ID.
  regions.[N].area
    string    Specifies the acceleration area. The value can be one of the following:
    - **OUTOFCM**: Outside the Chinese mainland
    - **CM**: Chinese mainland
  regions.[N].supported_endpoint_types.[N]
    array<string>    Specifies the endpoint type.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "regions": [
    {
      "area": "OUTOFCM",
      "region_id": "ap-southeast-1",
      "supported_endpoint_types": [
        "EIP"
      ]
    }
  ],
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
