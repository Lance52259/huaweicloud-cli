# ShowProjectConfig

Queries project configuration information.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-storages/actions/project-config/{{cloud_storage_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cloud_storage_id
    required    string    path    Cloud storage ID.
```

## Examples

```bash
hcloud WorkspaceApp ShowProjectConfig --cli-profile=profileName --project_id=value --cloud_storage_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_config.project_config_id
    string    Project configuration name.
  project_config.project_config_name
    string    Project name.
  project_config.storage_quota
    integer    Storage quota.
  project_config.is_relevance
    boolean    Whether the association has been performed.
  project_config.cluster_group_id
    string    SFS cluster ID.
  project_config.create_time
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project_config": {
    "cluster_group_id": "lz01",
    "create_time": "2025-11-10T09:19:53Z",
    "is_relevance": false,
    "project_config_id": "6f080cd7-58d3-4a8e-9835-a2872144d2c4",
    "project_config_name": "aaaa",
    "storage_quota": 1073741824000
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
