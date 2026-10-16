# ListReplicationJobs

This API is used to obtain the list of backup migration tasks except deleted tasks.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/backup-migration-jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
    **en-us**: English
    **zh-cn**: Chinese
  --completed_at
    optional    string    query    Completion time.
  --create_at
    optional    string    query    Creation time.
  --dbs_instance_ids
    optional    array<string>    query    Database instance ID. A maximum of 10 database instance IDs are supported.
  --description
    optional    string    query    Description.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Maximum number of records that can be returned. The default value is 10.
  --name
    optional    string    query    Specifies the task name. Fuzzy matching is supported.
  --offset
    optional    integer    query    Offset. The default value is 0, indicating that the records after this offset will be queried.
  --sort_dir
    optional    string    query    Sorting method.
  --sort_key
    optional    string    query    Sorting field.
    Values: **name**, **db_type**, **inst_id**, **ip**, **created_at**, **description**, and **tag_value**
  --status
    optional    string    query    Status of a backup migration task.
    TRANSFERRING: Data is being restored.
    SUCCESS: Data restoration is successful.
    FAILED: Data restoration fails.
    PRECHECK FAILED: The precheck fails.
  --tags
    optional    string    query    Tag.
```

## Examples

1. Run `hcloud DRS ListReplicationJobs/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListReplicationJobs/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "completed_at": "value",
    "create_at": "value",
    "dbs_instance_ids": [
      "value1"
    ],
    "description": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DRS ListReplicationJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of backup migration tasks.
  jobs.[N].id
    string    Task ID.
  jobs.[N].name
    string    Task name.
  jobs.[N].status
    string    Task status.
    - TRANSFERRING: Data is being restored.
    - SUCCESS: Data restoration is successful.
    - FAILED: Data restoration fails.
    - PRECHECK FAILED: The precheck fails.
  jobs.[N].engine_type
    string    DB engine.
    - sqlserver: RDS for SQL Server
  jobs.[N].error_log
    string    Error logs.
  jobs.[N].description
    string    Description.
  jobs.[N].create_time
    string    Time when a task is created.
  jobs.[N].finish_time
    string    Time when a task is complete.
  jobs.[N].enterprise_project_id
    string    Enterprise project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 35,
  "jobs": [
    {
      "create_time": "2024-08-19T02:27:15Z",
      "description": "Destination RDS instance name: rds-sqlserver2022-stand",
      "engine_type": "sqlserver",
      "enterprise_project_id": "0",
      "finish_time": "2024-08-19T02:29:03Z",
      "id": "0667845a-6291-4e2a-95b0-190c0abjb703",
      "name": "DRS-6813",
      "status": "SUCCESS"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
