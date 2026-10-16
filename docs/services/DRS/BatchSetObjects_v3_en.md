# BatchSetObjects

This API is used to select the databases or tables to be migrated.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/jobs/batch-select-objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].job.[N].id
    optional    string    body    If object_type is set to database, set this parameter to the database name. If object_type is set to table or view, set this parameter to the example value.
  --jobs.[N].job.[N].object_alias_name
    optional    string    body    Alias, which is the new mapped name.
  --jobs.[N].job.[N].object_name
    optional    string    body    Database object name, database name, table name, and view name.
  --jobs.[N].job.[N].object_type
    optional    string    body    Type.
  --jobs.[N].job.[N].parent_id
    optional    string    body    Database name. This parameter is mandatory when object_type is set to table or view.
  --jobs.[N].job.[N].select
    optional    string    body    Whether to migrate the database objects. true indicates that the database objects will be migrated. false indicates that the database objects will not be migrated. partial indicates some tables in the database will be migrated. If this parameter is not specified, the default value is false.
  --jobs.[N].selected
    optional    boolean    body    Whether to select objects. The value can be true or false. true indicates that user-defined objects will be migrated, and false indicates that all objects will be migrated. If this parameter is not specified, the default value is false.
  --jobs.[N].sync_database
    optional    boolean    body    Whether to perform database-level synchronization.
```

## Examples

1. Run `hcloud DRS BatchSetObjects/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchSetObjects/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "jobs": [
      {
        "job": [
          {
            "id": "value",
            "object_alias_name": "value",
            "object_name": "value",
            "object_type": "value",
            "parent_id": "value",
            "select": "value"
          }
        ],
        "job_id": "value",
        "selected": true,
        "sync_database": true
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchSetObjects/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  all_counts
    integer    Total number.
  results.[N].job_id
    string    Task ID.
  results.[N].status
    boolean    The status that indicates whether objects are selected. The value can be **true** or **false**.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "all_counts": 1,
  "results": [
    {
      "job_id": "4d700f6f-9a17-47e0-a7d6-1bc2155jb101",
      "status": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
