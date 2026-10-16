# UpdateNonMigrationUsers

Updates the users who are not migrated from hotspot sessions. When adding users, existing entries are overwritten. When deleting users, missing entries are skipped.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/hotspot-session-config/{{config_id}}/non-migration-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    ID of a hotspot session migration configuration.
  --update_type
    required    string    body    Type of updating a user.
    **ADD**
    **DELETE**: Application group-based authorization
  --non_migrate_users.[N].user_id
    optional    string    body    User ID.
  --non_migrate_users.[N].user_name
    optional    string    body    Username.
```

## Examples

1. Run `hcloud WorkspaceApp UpdateNonMigrationUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateNonMigrationUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "non_migrate_users": [
      {
        "user_id": "value",
        "user_name": "value"
      }
    ],
    "update_type": "value"
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateNonMigrationUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
