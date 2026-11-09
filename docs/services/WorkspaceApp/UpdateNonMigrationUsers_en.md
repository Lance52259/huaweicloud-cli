# UpdateNonMigrationUsers

Updates the users who are not migrated from hotspot sessions. When adding users, existing entries are overwritten. When deleting users, missing entries are skipped.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/hotspot-session-config/{{config_id}}/non-migration-users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateNonMigrationUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateNonMigrationUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "non_migrate_users": [
      {
        "user_id": "xxx-xxx",
        "user_name": "user001"
      }
    ],
    "update_type": "ADD"
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdateNonMigrationUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
