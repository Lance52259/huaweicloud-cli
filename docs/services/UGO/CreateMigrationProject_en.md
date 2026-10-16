# CreateMigrationProject

This API is used to create a migration project. To create a migration project, there must be an evaluation project in the Completed state. A migration project includes the following phases: target database permission check, syntax conversion, verification, migration failure report download, and migration project deletion.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration-projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_id
    required    integer    body    Evaluation project ID.
  --migration_project_name
    required    string    body    Migration project name. The name can contain 5 to 50 characters, starts with a letter, and ends with a letter or digit. Underscores (_) and hyphens (-) are allowed. The name must be unique. Minimum length: 5 characters. Maximum length: 50 characters
  --target_db_info.instance_id
    required    string    body    RDS instance ID.
  --target_db_info.password
    required    string    body    User password.
  --target_db_info.service_name
    required    string    body    Service name.
  --target_db_info.user_name
    required    string    body    Username.
  --open_gauss_config.permission_check_type
    optional    string    body    Permission check type.
```

## Examples

1. Run `hcloud UGO CreateMigrationProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UGO CreateMigrationProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "evaluation_project_id": 1,
    "migration_project_name": "value",
    "open_gauss_config": {
      "permission_check_type": "value"
    },
    "target_db_info": {
      "instance_id": "value",
      "password": "value",
      "service_name": "value",
      "user_name": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud UGO CreateMigrationProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
