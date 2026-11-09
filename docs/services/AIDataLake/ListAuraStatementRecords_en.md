# ListAuraStatementRecords

Query SQL execution records. Query SQL execution records under the specified session. Enter workspace_id，session_id，statement_id (optional), status (optional), pagination parameters limit and marker; outputs SQL execution records for this session. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-statement-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --endpoint_name
    required    string    query    **Parameter Description**: Parameters for retrieving endpoints by name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --end_time
    optional    integer    query    **Parameter Description**: Statement record list query end time, this time is statement creation time, timestamp, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
  --endpoint_id
    optional    string    query    **Parameter Description**: Parameters for retrieving endpoints by ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --marker
    optional    string    query    **Parameter Description**: Last record ID in the previous page, pass empty value when querying the first page.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --session_id
    optional    string    query    **Parameter Description**: Session ID.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --source
    optional    integer    query    **Parameter Description**: SQL execution source.
    **Constraints**: N/A.
    **Value Range**: 
      - 0：API。
      - 1：Console。
    **Default Value**: N/A.
  --start_time
    optional    integer    query    **Parameter Description**:  Statement record list query start time, this time is statement creation time, timestamp, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
  --statement_id
    optional    string    query    **Parameter Description**: statement id。
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --status
    optional    string    query    **Parameter Description**: Status filter, supports one status query, default queries all.
    **Constraints**: N/A.
    **Value Range**: 
      - CANCELED: Cancelled.
      - FAILED: Failed.
      - SUCCESSFUL: Success.
      - RUNNING: Running.
      - SUBMITTED: Submitted.
      - ERROR: Error.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListAuraStatementRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListAuraStatementRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "end_time": 1,
    "endpoint_id": "value",
    "endpoint_name": "value",
    "limit": 1,
    "marker": "value",
    "session_id": "value",
    "source": 1,
    "start_time": 1,
    "statement_id": "e74ca346-xxxx-xxxx-b602-0b64dbbb8587",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListAuraStatementRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current_count
    integer    **Parameter Description**: Total records for this query.
    **Value Range**: 1~100。
  next_marker
    string    **Parameter Description**: Marker value for the next page query. If empty, indicates the current page is the last page.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  records.[N].id
    string    **Parameter Description**: SQL execution statement ID.
    **Value Range**: N/A.
  records.[N].workspace_id
    string    **Parameter Description**: Workspace ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  records.[N].endpoint_id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  records.[N].session_id
    string    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  records.[N].database_name
    string    **Parameter Description**: Database name.
    **Value Range**: Length is 1-256 characters, supports uppercase and lowercase English letters, numbers, and underscores.
  records.[N].statement_content
    string    **Parameter Description**: SQL script content.
    **Value Range**: Length is 1-256 characters, supports uppercase and lowercase English letters, numbers, and underscores.
  records.[N].dpu_duration
    string    **Parameter Description**: DPU.
    **Value Range**: N/A.
  records.[N].duration
    string    **Parameter Description**: Execution duration.
    **Value Range**: N/A.
  records.[N].dpu_cost
    string    **Parameter Description**: Cost.
    **Value Range**: N/A.
  records.[N].status
    string    **Parameter Description**: SQL execution status.
    **Value Range**: 
      - CANCELED: Cancelled.
      - FAILED: Failed.
      - SUCCESSFUL: Success.
      - RUNNING: Running.
      - SUBMITTED: Submitted.
      - ERROR: Error.
  records.[N].user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and underscores.
  records.[N].create_time
    string    **Parameter Description**: sqlCreation time, used to record SQL statement creation time。
    **Value Range**: Unix timestamp, in milliseconds.
  records.[N].start_time
    string    **Parameter Description**: SQL execution start time, timestamp, unit: milliseconds.
    **Value Range**: N/A.
  records.[N].finish_time
    string    **Parameter Description**: SQL execution end time, timestamp, unit: milliseconds.
    **Value Range**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_count": 0,
  "next_marker": "e74ca346-xxxx-xxxx-b602-0b64dbbb8587",
  "records": [
    {
      "create_time": "2023-05-30T12:24:30.401Z",
      "database_name": "db1",
      "dpu_cost": null,
      "dpu_duration": null,
      "duration": null,
      "endpoint_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
      "finish_time": "2023-05-30T12:24:30.401Z",
      "id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e",
      "session_id": "bc8111bf-3601-4905-8ddd-b41d3e636a4f",
      "start_time": "2023-05-30T12:24:30.401Z",
      "statement_content": "schema",
      "status": null,
      "user_name": "user1",
      "workspace_id": "e935d0ef-f4eb-4b95-aff1-9d33ae9f57a6"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
