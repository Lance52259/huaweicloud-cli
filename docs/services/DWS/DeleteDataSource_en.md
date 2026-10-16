# DeleteDataSource

This API is used to delete a data source.

- Service: DWS (DWS)
- API Version: v2
- Request: `DELETE /v1.0/{{project_id}}/clusters/{{cluster_id}}/ext-data-sources/{{ext_data_source_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --ext_data_source_id
    required    string    path    Data source ID
```

## Examples

```bash
hcloud DWS DeleteDataSource --cli-profile=profileName --project_id=value --cluster_id=value --ext_data_source_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID for deleting the data source.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9081c88418ed420184197c8bc80001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
