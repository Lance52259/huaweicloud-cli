# ListProjectConfigs

Queries project configurations.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-storages/actions/list-project-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Size of a single query. The value ranges from 1 to 100.
  --name
    optional    string    query    Queries the name (fuzzy match).
  --offset
    optional    integer    query    Query offset.
```

## Examples

```bash
hcloud WorkspaceApp ListProjectConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].project_config_id
    string    Project configuration name.
  items.[N].project_config_name
    string    Project name.
  items.[N].storage_quota
    integer    Storage quota.
  items.[N].is_relevance
    boolean    Whether the association has been performed.
  items.[N].cluster_group_id
    string    SFS cluster ID.
  items.[N].create_time
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {}
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
