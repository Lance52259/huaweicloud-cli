# ListNonMigrationUsers

Queries users who are not migrated from hotspot sessions.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/hotspot-session-config/{{config_id}}/non-migration-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    ID of a hotspot session migration configuration.
  --limit
    optional    integer    query    Number of records to be queried. Range: 1 to 100.
  --offset
    optional    integer    query    Query offset
  --user_name
    optional    string    query    Username.
```

## Examples

1. Run `hcloud WorkspaceApp ListNonMigrationUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListNonMigrationUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListNonMigrationUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of user IDs that are not migrated during hotspot data migration.
  non_migrate_users.[N].user_id
    string    User ID.
  non_migrate_users.[N].user_name
    string    Username.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "non_migrate_users": [
    {
      "user_id": "da16f9b8bc9444029cc171a4f7286353",
      "user_name": "test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
