# CreateMigrationProject

This API is used to create a migration project. To create a migration project, there must be an evaluation project in the Completed state. A migration project includes the following phases: target database permission check, syntax conversion, verification, migration failure report download, and migration project deletion.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration-projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UGO CreateMigrationProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UGO CreateMigrationProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "evaluation_project_id": 1,
    "migration_project_name": "",
    "open_gauss_config": {
      "permission_check_type": "objectowner"
    },
    "target_db_info": {
      "instance_id": "a64228b3f0564116870e9b01b746b302in07",
      "password": "Ugo@123#",
      "service_name": "ugo",
      "user_name": "root"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UGO CreateMigrationProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
