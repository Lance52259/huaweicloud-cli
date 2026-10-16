# ShowSubBusinessDetail

This API is used to query the details about a sub-application.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/cmdb/sub-business/get-sub-business-detail/{{sub_business_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --sub_business_id
    required    integer    path    Sub-application ID.
```

## Examples

```bash
hcloud APM ShowSubBusinessDetail --cli-profile=profileName --x-business-id=1 --sub_business_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "business_id": 6,
  "create_time": "2021-07-14 22:33:33",
  "create_time_timestamp": 1626273213000,
  "creator_id": null,
  "creator_name": "API",
  "descp": null,
  "display_name": "App",
  "gmt_create": null,
  "gmt_modify": null,
  "id": 8,
  "inner_domain_id": 3,
  "modify_time": "2021-07-14 22:33:33",
  "modify_time_timestamp": 1626273213000,
  "name": "App",
  "parent_id": null,
  "uuid": "6e59**************36072"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
