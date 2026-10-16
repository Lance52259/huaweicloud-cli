# ListDataCompareOverview

This API is used to query the row comparison overview.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/compare/{{compare_job_id}}/line-overview`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --compare_job_id
    required    string    path    ID of a comparison task.
  --job_id
    required    string    path    Task ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The maximum value is **1000**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0.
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
```

## Examples

1. Run `hcloud DRS ListDataCompareOverview/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListDataCompareOverview/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "compare_job_id": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": 1
  }
}
```

```bash
hcloud DRS ListDataCompareOverview/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of comparison items.
  data_compare_overview_infos.[N].source_db_name
    string    Name of the source database.
  data_compare_overview_infos.[N].target_db_name
    string    Name of the destination database.
  data_compare_overview_infos.[N].status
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
  data_compare_overview_infos.[N].compare_num
    integer    Total number of tables.
  data_compare_overview_infos.[N].compare_end_num
    integer    Number of completed tables.
  data_compare_overview_infos.[N].data_inconsistent_num
    integer    Number of inconsistent tables.
  data_compare_overview_infos.[N].uncomparable_num
    integer    Number of tables that cannot be compared.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_compare_overview_infos": [
    {
      "compare_end_num": 16,
      "compare_num": 16,
      "data_inconsistent_num": 0,
      "source_db_name": "my_db",
      "status": 2,
      "target_db_name": "my_db",
      "uncomparable_num": 0
    }
  ],
  "total_count": 1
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
