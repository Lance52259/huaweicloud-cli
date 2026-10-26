# ShowDirtyData

This API is used to query the abnormal data list.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/dirty-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --anonymize_mode
    optional    boolean    query    Whether to mask data.
  --begin_time
    optional    string    query    Start time (UTC), for example, 2020-09-01T18:50:20Z.
  --end_time
    optional    string    query    End time (UTC), for example, 2020-09-01T19:50:20Z.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
  --task_mode
    optional    string    query    This API is used to query task phase information. If this parameter is not transferred, incremental phase information is queried by default.
    - **FULL_TRANSFER**: full phase
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowDirtyData/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowDirtyData/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "anonymize_mode": true,
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "task_mode": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowDirtyData/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  dirty_data_list.[N].db_name
    string    Database name.
  dirty_data_list.[N].schema_name
    string    Schema name.
  dirty_data_list.[N].table_name
    string    Table name.
  dirty_data_list.[N].error_sql
    string    Abnormal SQL.
  dirty_data_list.[N].error_time
    string    UTC time when an exception occurs, for example, 2023-06-10T03:01:52Z.
  dirty_data_list.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "dirty_data": [
    {
      "db_name": "gltest01",
      "error_msg": "ERROR: null value in column \"c2\" violates not-null constraint",
      "error_sql": "INSERT INTO \"gltest\".\"decimal_01\" (\"c1\",\"c2\",\"c3\") VALUES (2,NULL,'2.000000000000000000000000000'::numeric)",
      "error_time": "2020-09-01T18:50:20.200Z",
      "schema_name": "gltest",
      "table_name": "decimal_01"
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
