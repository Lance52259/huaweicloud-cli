# CreateEvaluationProject

This API is used to create an evaluation project. An evaluation project consists of two phases, data collection and database evaluation.

- Service: UGO (UGO)
- API Version: v1
- Request: `POST /v1/{{project_id}}/evaluation-projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_name
    required    string    body    Evaluation project name. The name can contain 5 to 50 characters, starts with a letter, and ends with a letter or digit. Underscores (_) and hyphens (-) are allowed. The name must be unique. Minimum length: 5 characters. Maximum length: 50 characters
  --objects_type_info.is_select_all_objects_type
    required    boolean    body    Whether to select all object types. If the value is set to true, USER is not included.
  --schemas_info.is_select_all_schemas
    required    boolean    body    Whether to select all schemas.
  --source_db_info.connection_string
    required    string    body    Connection string.
  --source_db_info.password
    required    string    body    User password.
  --source_db_info.source_db_type
    required    string    body    Database type.
  --source_db_info.source_db_version
    required    string    body    Database version.
    CAUTION:
    This parameter must be used with source_db_type to form a source database type and version. Currently, the following source database types and versions are supported: ORACLE-11g, ORACLE-12c, ORACLE-18c, and ORACLE-19c.
  --source_db_info.user_name
    required    string    body    Username.
  --objects_type_info.objects_type_list.[N]
    optional    array<string>    body    Object types to be evaluated. This parameter is mandatory when is_select_all_objects_type is set to false.
  --schemas_info.schemas_list.[N]
    optional    array<string>    body    Source database schemas to be evaluated. This parameter is mandatory when is_select_all_schemas is set to false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UGO CreateEvaluationProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UGO CreateEvaluationProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "evaluation_project_name": "string",
    "objects_type_info": {
      "is_select_all_objects_type": true,
      "objects_type_list": [
        {}
      ]
    },
    "schemas_info": {
      "is_select_all_schemas": true,
      "schemas_list": [
        {}
      ]
    },
    "source_db_info": {
      "connection_string": "string",
      "password": "string",
      "source_db_type": "ORACLE",
      "source_db_version": "11g",
      "user_name": "string"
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
hcloud UGO CreateEvaluationProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
