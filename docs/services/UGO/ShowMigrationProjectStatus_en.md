# ShowMigrationProjectStatus

This API is used to query the status of a migration project.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_project_id
    required    string    path    Migration project ID.
```

## Examples

```bash
hcloud UGO ShowMigrationProjectStatus --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  migration_project_id
    integer    Migration project ID.
  migration_project_name
    string    Migration project name.
  evaluation_project_id
    integer    Evaluation project ID.
  evaluation_project_name
    string    Evaluation project name.
  migration_project_status
    string    Migration project status.
  permission_check_status
    string    Target database permission check status.
  resource_id
    string    Resource ID.
  created_time
    string    Creation time.
  updated_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
