# ListMigrationProjects

This API is used to query migration projects. After migration projects were created, you can call this API to obtain the project IDs based on project names.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration-projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of items displayed per page.
  --offset
    optional    integer    query    Offset of the pagination query.
```

## Examples

```bash
hcloud UGO ListMigrationProjects --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  migration_projects.[N].migration_project_id
    integer    Migration project ID.
  migration_projects.[N].migration_project_name
    string    Migration project name.
  migration_projects.[N].evaluation_project_id
    integer    Evaluation project ID.
  migration_projects.[N].evaluation_project_name
    string    Evaluation project name.
  migration_projects.[N].migration_project_status
    string    Migration project status.
  migration_projects.[N].permission_check_status
    string    Target database permission check status.
  migration_projects.[N].resource_id
    string    Resource ID.
  migration_projects.[N].created_time
    string    Creation time.
  migration_projects.[N].updated_time
    string    Update time.
  total_count
    integer    Total number of migration projects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "migration_projects": [
    {
      "created_time": "2022-06-20T06:38:52Z",
      "evaluation_project_id": 191,
      "evaluation_project_name": "OPEN_API_EVALUATION",
      "migration_project_id": 243,
      "migration_project_name": "OPEN_API_MIGRATION",
      "migration_project_status": "READY",
      "permission_check_status": "SUCCESS",
      "resource_id": "28c045f5-7941-4a2c-85d2-8587334bcacc",
      "updated_time": "2022-06-20T06:38:52Z"
    },
    {
      "created_time": "2022-06-20T04:11:13Z",
      "evaluation_project_id": 191,
      "evaluation_project_name": "OPEN_API_EVALUATION",
      "migration_project_id": 242,
      "migration_project_name": "ugo_test",
      "migration_project_status": "READY",
      "permission_check_status": "SUCCESS",
      "resource_id": "19596ba7-8680-47dd-a67a-d567d7535601",
      "updated_time": "2022-06-20T04:11:13Z"
    }
  ],
  "total_count": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
