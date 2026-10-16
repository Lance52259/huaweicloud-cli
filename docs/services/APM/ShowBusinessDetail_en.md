# ShowBusinessDetail

This API is used to query the details about an application.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/cmdb/business/get-business-detail/{{business_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    path    Application ID.
```

## Examples

```bash
hcloud APM ShowBusinessDetail --cli-profile=profileName --x-business-id=1 --business_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2021-07-14 21:40:32",
  "create_time_timestamp": 1626270032000,
  "creator_id": null,
  "creator_name": "test",
  "default": false,
  "descp": "",
  "display_name": "LubanApm",
  "eps_id": "",
  "gmt_create": null,
  "gmt_modify": null,
  "id": 1,
  "inner_domain_id": 3,
  "is_default": false,
  "modify_time": "2021-07-14 21:40:47",
  "modify_time_timestamp": 1626270047000,
  "name": "LubanApm",
  "uuid": "9496a43*************7f4da0c1926"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
