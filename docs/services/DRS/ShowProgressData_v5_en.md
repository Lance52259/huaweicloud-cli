# ShowProgressData

This API is used to query the migration progress of different migration tasks.
Notes:
- Currently, you can view migration details only for real-time migration tasks from MySQL to MySQL, from MySQL to GaussDB(for MySQL), from MongoDB to DDS, and from DDS to MongoDB and all real-time synchronization tasks.
- Before the task is completed, do not modify the information about all source and destination database users, passwords, and permissions.
- If the status indicates a full or incremental migration is complete, there may still be triggers or events to be migrated before the entire task is finished.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/progress-data/{{type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --type
    required    string    path    Migration object type.
    - table
    - event
    - table_structure
    - procedure
    - view
    - function
    - database
    - trigger
    - table_indexs
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
  --search_name
    optional    string    query    Name of the source database object to be filtered.
```

## Examples

1. Run `hcloud DRS ShowProgressData/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowProgressData/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value",
    "type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search_name": "value"
  }
}
```

```bash
hcloud DRS ShowProgressData/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  create_time
    string    Data generation time (UTC), for example, 2020-09-01T18:50:20.200Z.
  flow_compare_data.[N].src_db
    string    Name of the source database.
  flow_compare_data.[N].src_tb
    string    Source object name.
  flow_compare_data.[N].dst_db
    string    Name of the destination database.
  flow_compare_data.[N].dst_tb
    string    Destination object name.
  flow_compare_data.[N].progress
    integer    Progress. The value ranges from 1 to 100.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "create_time": "2020-09-01T18:50:20.200Z",
  "flow_compare_data": [
    {
      "dst_db": "c",
      "dst_tb": "d",
      "progress": 10,
      "src_db": "a",
      "src_tb": "b"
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
