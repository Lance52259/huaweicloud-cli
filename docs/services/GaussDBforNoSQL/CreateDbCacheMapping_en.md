# CreateDbCacheMapping

This API is used to create a memory mapping.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dbcache/mapping`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_instance_id
    required    string    body    **Definition**
    ID of a source instance for which a memory mapping is created. Currently, RDS for MySQL and TaurusDB instances are supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --target_instance_id
    required    string    body    **Definition**
    ID of a destination instance for which a memory mapping is created. Currently, only primary/standby GeminiDB Redis instances are supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL CreateDbCacheMapping --cli-profile=profileName --project_id=value --source_instance_id=value --target_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
