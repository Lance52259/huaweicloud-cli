# ListDataCompareDetail

This API is used to query row comparison details.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/line-detail`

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
  --query_tb_name
    optional    string    query    Keyword for filtering table names.
  --status
    optional    integer    query    Comparison status.
    - 0: The comparison result is inconsistent.
    - 2: The comparison result is consistent.
    - 3: The destination database table was not found.
    - 4: The comparison failed.
    - 5: The comparison task is in progress.
    - 6: The comparison task is waiting to be started.
    - 7: The comparison task is canceled.
    - 8: The source database is empty.
    - 9: The destination database is empty.
    - 10: Both the source and destination databases are empty.
    - 11: The source table was not found.
    - 12: The destination table was not found.
    - 13: Neither the source table nor the destination table was found.
    - 14: Failed to connect to the source database.
    - 15: Failed to connect to the destination database.
    - 16: SQL execution timed out on the source database.
    - 17: SQL execution timed out on the destination database.
    - 18: A source database SQL execution error occurred.
    - 19: A destination database SQL execution error occurred.
    - 20: Neither the source database nor the destination database was found.
    - 21: The source database was not found.
    - 22: The destination database was not found.
    - 23: The number of rows exceeds 100 million, and the comparison cannot be performed.
    - 27: The comparison task timed out.
  --target_db_name
    optional    string    query    Name of the destination database.
  --type
    optional    string    query    Indicates the type.
    - compare: Queries items that can be compared.
    - unCompare: Queries items that cannot be compared.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListDataCompareDetail/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListDataCompareDetail/v3 --skeleton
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
    "query_tb_name": "value",
    "status": 1,
    "target_db_name": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListDataCompareDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Comparison quantity.
  table_line_compare_result_infos.[N].source_table_name
    string    Table name of the source database.
  table_line_compare_result_infos.[N].source_row_num
    integer    Number of table rows in the source database.
  table_line_compare_result_infos.[N].target_table_name
    string    Table name of the destination database.
  table_line_compare_result_infos.[N].target_row_num
    integer    Number of table rows in the destination database.
  table_line_compare_result_infos.[N].difference_row_num
    integer    Row differences.
  table_line_compare_result_infos.[N].status
    integer    Comparison status.
    - 0: The comparison result is inconsistent.
    - 2: The comparison result is consistent.
    - 3: The destination database table was not found.
    - 4: The comparison failed.
    - 5: The comparison task is in progress.
    - 6: The comparison task is waiting to be started.
    - 7: The comparison task is canceled.
    - 8: The source database is empty.
    - 9: The destination database is empty.
    - 10: Both the source and destination databases are empty.
    - 11: The source table was not found.
    - 12: The destination table was not found.
    - 13: Neither the source table nor the destination table was found.
    - 14: Failed to connect to the source database.
    - 15: Failed to connect to the destination database.
    - 16: SQL execution timed out on the source database.
    - 17: SQL execution timed out on the destination database.
    - 18: A source database SQL execution error occurred.
    - 19: A destination database SQL execution error occurred.
    - 20: Neither the source database nor the destination database was found.
    - 21: The source database was not found.
    - 22: The destination database was not found.
    - 23: The number of rows exceeds 100 million, and the comparison cannot be performed.
    - 27: The comparison task timed out.
  table_line_compare_result_infos.[N].compare_line_config_filter
    string    Row filtering condition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "table_line_compare_result_infos": [
    {
      "difference_row_num": 0,
      "source_row_num": 2434882,
      "source_table_name": "tb2",
      "status": 2,
      "target_row_num": 2434882,
      "target_table_name": "tb2"
    },
    {
      "difference_row_num": 0,
      "source_row_num": 1,
      "source_table_name": "tb1",
      "status": 2,
      "target_row_num": 1,
      "target_table_name": "tb1"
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
