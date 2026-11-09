# CreateDbCacheMapping

This API is used to create a memory mapping.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dbcache/mapping`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**
    ID of a memory mapping task to be created
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
