# ConfirmTargetDbType

This API is used to confirm the target database type.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/evaluation-projects/target-confirmation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_id
    required    string    body    Evaluation project ID.
  --target_db_type
    required    string    body    Target database type.
  --target_db_version
    required    string    body    CAUTION: This parameter must be used with target_db_type to form a valid target database type and version. Currently, the following target database types and versions are supported: RDS for PostgreSQL-11, RDS for PostgreSQL-Enhanced Edition, RDS for MySQL-5.7, and GaussDB(for MySQL)-8.0.
```

## Examples

```bash
hcloud UGO ConfirmTargetDbType --cli-profile=profileName --project_id=value --evaluation_project_id=value --target_db_type=value --target_db_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  evaluation_project_id
    integer    Evaluation project ID.
  evaluation_project_name
    string    Evaluation project name.
  evaluation_project_status
    string    Evaluation project status.
  project_status_detail.object_collection_status
    string    Collection status.
  project_status_detail.object_collection_progress
    string    Collection progress.
  project_status_detail.pre_migration_status
    string    Evaluation status.
  project_status_detail.pre_migration_progress
    string    Evaluation progress.
  source_db_type
    string    Source database type.
  source_db_version
    string    Source database version.
  target_db_type
    string    Target database type.
  target_db_version
    string    Target database version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "evaluation_project_id": 230,
  "evaluation_project_name": "best_UGO",
  "evaluation_project_status": "PENDING",
  "project_status_detail": {
    "object_collection_status": "COMPLETED",
    "pre_migration_status": "COMPLETED"
  },
  "source_db_type": "ORACLE",
  "target_db_type": "RDS for MySQL",
  "target_db_version": "5.7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
