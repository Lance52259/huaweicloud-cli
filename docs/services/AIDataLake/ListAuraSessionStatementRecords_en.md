# ListAuraSessionStatementRecords

Query SQL execution records under the specified session.
Enter workspace_id，session_id，statement_id (optional), status (optional), pagination parameters limit and marker; outputs SQL execution records for this session.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --session_id
    required    string    path    **Parameter Description**: Session ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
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

Run `hcloud AIDataLake ListAuraSessionStatementRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListAuraSessionStatementRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "session_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "statement_id": "e74ca346-xxxx-xxxx-b602-0b64dbbb8587",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListAuraSessionStatementRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].statement_id
    string    **Parameter Description**: statement id。
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers, hyphens and underscores.
  records.[N].statement_content
    string    **Parameter Description**: Query statement.
    **Value Range**: N/A.
  records.[N].create_time
    string    **Parameter Description**: Creation time, timestamp, unit: milliseconds.
    **Value Range**: N/A.
  records.[N].status
    string    **Parameter Description**: status。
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
  current_count
    integer    **Parameter Description**: Total records for this query.
    **Value Range**: 1~2147483647。
  next_marker
    string    **Parameter Description**: Marker value for the next page query. If empty, indicates the current page is the last page.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "create_time": "2025-07-22T08:44:00.000+00:00",
      "statement_content": "select 1",
      "statement_id": "4272****02409",
      "status": "FAILED",
      "user_name": "example"
    },
    {
      "create_time": "2025-07-22T08:43:58.000+00:00",
      "statement_content": "select 1",
      "statement_id": "ba5e****78fd",
      "status": "SUCCESSFUL",
      "user_name": "example"
    }
  ],
  "total": 2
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
