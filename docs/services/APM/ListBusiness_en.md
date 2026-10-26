# ListBusiness

This API is used to query the application list.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/cmdb/business/get-business-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud APM ListBusiness --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "business_nodes": [
    {
      "default": true,
      "display_name": "apm2",
      "eps_id": "**********",
      "gmt_create": null,
      "gmt_modify": null,
      "id": 2,
      "inner_domain_id": 1,
      "is_default": true,
      "name": "apm2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
