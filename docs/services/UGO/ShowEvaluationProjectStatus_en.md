# ShowEvaluationProjectStatus

This API is used to query the status of an evaluation project.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/evaluation-projects/{{evaluation_project_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_id
    required    string    path    Evaluation project ID.
```

## Examples

```bash
hcloud UGO ShowEvaluationProjectStatus --cli-profile=profileName --project_id=value --evaluation_project_id=value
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
  "source_db_version": "11g",
  "target_db_version": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
