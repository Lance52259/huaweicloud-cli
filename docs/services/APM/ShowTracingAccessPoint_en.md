# ShowTracingAccessPoint

This API is used to obtain the access address of an application for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/tracing/access/get-access-point/{{business_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    string    path    Application ID.
  --region
    required    string    body    Region name.
```

## Examples

```bash
hcloud APM ShowTracingAccessPoint --cli-profile=profileName --x-business-id=1 --business_id=value --region=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accessPoint": "100.79.29.107:11800",
  "agent_download_url": "https://skywalking.apache.org/downloads/",
  "gmt_create": "2024-04-19T02:51:21.000+00:00",
  "gmt_modify": "2024-04-19T02:51:21.000+00:00",
  "hidden_token": "******",
  "id": null,
  "region": "cn-north-7-first-server1",
  "sw_business_id": 404548,
  "token": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
