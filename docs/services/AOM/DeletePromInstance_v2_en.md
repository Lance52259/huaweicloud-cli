# DeletePromInstance

This API is used to uninstall a hosted Prometheus instance.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/aom/prometheus`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    required    string    header    Enterprise project ID.
    - To delete instances in an enterprise project, enter the enterprise project ID.
  --prom_id
    required    string    query    Prometheus instance ID.
```

## Examples

```bash
hcloud AOM DeletePromInstance/v2 --cli-profile=profileName --project_id=value --Enterprise-Project-Id=value --prom_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    boolean    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "08****2a-8**b-4**5-b**1-d1********79": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.11017014",
  "error_msg": "prom instance not found",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
