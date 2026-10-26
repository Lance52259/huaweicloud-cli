# ListContentCompareDifference

This API is used to query value comparison differences.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/content-difference`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --compare_job_id
    required    string    path    ID of a comparison task.
  --job_id
    required    string    path    Task ID.
  --db_name
    optional    string    query    Source database name.
  --limit
    optional    integer    query    Number of records displayed on each page. The maximum value is **1000**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0.
  --table_name
    optional    string    query    Table name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListContentCompareDifference/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListContentCompareDifference/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "compare_job_id": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListContentCompareDifference/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records.
  target_meta_is_null
    integer    Inconsistency details: The objects were found only in the source database.
  source_meta_is_null
    integer    Inconsistency details: The objects were found only in the destination database.
  source_target_meta_not_null
    integer    Inconsistency details: The objects were found in the source and destination databases.
  contents_infos.[N].source_key_value.[N]
    array<string>    Key value list of the source database.
  contents_infos.[N].target_key_value.[N]
    array<string>    Key value list of the destination database.
  contents_infos.[N].select_sql
    string    This API is used to query the SQL statements of the source database.
  contents_infos.[N].target_select_sql
    string    This API is used to query the SQL statements of the destination database.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "contents_infos": [
    {
      "select_sql": "select * from db1.tb1 where id=5",
      "source_key_value": [
        "id=5"
      ],
      "target_key_value": [
        "id=5"
      ],
      "target_select_sql": "select * from db1.tb1 where id=5"
    }
  ],
  "count": 1,
  "source_meta_is_null": 0,
  "source_target_meta_not_null": 1,
  "target_meta_is_null": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
