# ListContentCompareDetail

This API is used to query value comparison details.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/content-detail`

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
  --target_db_name
    optional    string    query    Destination database name.
  --type
    optional    string    query    Indicates the type.
    compare: Data can be compared.
    unCompare: Data cannot be compared.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListContentCompareDetail/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListContentCompareDetail/v3 --skeleton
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
    "target_db_name": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListContentCompareDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Comparison quantity.
  content_compare_result_infos.[N].source_db
    string    Source database name.
  content_compare_result_infos.[N].target_db
    string    Destination database name.
  content_compare_result_infos.[N].source_table_name
    string    Table name of the source database.
  content_compare_result_infos.[N].target_table_name
    string    Destination database name.
  content_compare_result_infos.[N].source_row_num
    integer    Number of table rows in the source database.
  content_compare_result_infos.[N].target_row_num
    integer    Number of table rows in the destination database.
  content_compare_result_infos.[N].difference_row_num
    integer    Difference between the tables in the source and destination databases.
  content_compare_result_infos.[N].line_compare_result
    boolean    Row comparison result.
    - true: The comparison result is consistent.
    - false: The comparison result is inconsistent.
  content_compare_result_infos.[N].content_compare_result
    boolean    Value comparison result.
    - true: The comparison result is consistent.
    - false: The comparison result is inconsistent.
  content_compare_result_infos.[N].message
    string    Additional information.
  content_compare_result_infos.[N].compare_line_config_filter
    string    Row filtering condition.
  content_compare_result_infos.[N].status
    integer    Full comparison status.
    -1: Comparing
    -2: Completed
    -3: To be compared
    -4: Canceled
  content_compare_result_infos.[N].complete_shard_count
    integer    Number of compared shards.
  content_compare_result_infos.[N].total_shard_count
    integer    Total number of shards.
  content_compare_result_infos.[N].progress
    number    Comparison progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content_compare_result_infos": [
    {
      "complete_shard_count": 21,
      "content_compare_result": true,
      "difference_row_num": 0,
      "line_compare_result": true,
      "progress": 100,
      "source_db": "db2",
      "source_row_num": 2434882,
      "source_table_name": "tb2",
      "status": 2,
      "target_db": "db2",
      "target_row_num": 2434882,
      "target_table_name": "tb2",
      "total_shard_count": 21
    },
    {
      "complete_shard_count": 21,
      "content_compare_result": true,
      "difference_row_num": 0,
      "line_compare_result": true,
      "progress": 100,
      "source_db": "db1",
      "source_row_num": 1,
      "source_table_name": "tb1",
      "status": 2,
      "target_db": "db1",
      "target_row_num": 1,
      "target_table_name": "tb1",
      "total_shard_count": 21
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of jobId is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
