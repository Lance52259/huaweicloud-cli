# ListAppEnvs

This API is used to obtain the environment list of a component.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/cmdb/envs/get-app-envs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --app_id
    required    integer    query    Component ID.
```

## Examples

```bash
hcloud APM ListAppEnvs --cli-profile=profileName --x-business-id=1 --app_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"envs\": [\n    {\n      \"default\": false,\n      \"id\": 11,\n      \"gmt_create\": null,\n      \"gmt_modify\": null,\n      \"app_id\": 11,\n      \"business_name\": null,\n      \"inner_domain_id\": null,\n      \"name\": \"suzhou-roma-2\",\n      \"is_default\": false,\n      \"app_name\": null,\n      \"business_id\": 162,\n      \"region\": \"suzhou-roma-2\",\n\t  \"data_source\": \"APM\",\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
