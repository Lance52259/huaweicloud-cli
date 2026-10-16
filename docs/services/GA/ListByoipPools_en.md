# ListByoipPools

This API is used to query the BYOIP pools.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/byoip-pools`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --marker
    optional    string    query    Specifies the ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud GA ListByoipPools --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "byoip_pools": [
    {
      "area": "OUTOFCM",
      "cidr": "208.188.100.0/24",
      "created_at": "2019-01-08T01:21:37Z",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "ip_type": "IPV4",
      "updated_at": "2019-01-08T01:21:37Z"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "09e86f09-03fc-440e-8132-03f3e149e979"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
