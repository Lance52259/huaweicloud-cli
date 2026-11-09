# ListAuraSqlSessions

Query SQL Session list.
Enter workspace_id，endpoint_name (optional), status (optional), session_id (optional), start_time (optional), end_time (optional),Pagination parameters limit and marker; outputs SQL session list, including session ID, session creation time, end time, session status, etc.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions`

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
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --start_time
    optional    integer    query    **Parameter Description**:  Statement record list query start time, this time is statement creation time, timestamp, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
  --status
    optional    string    query    **Parameter Description**: Status filter, supports one status query, default queries all.
    **Constraints**: N/A.
    **Value Range**: 
      - RUNNING: Running.
      - CLOSED: Closed.
      - WAITING: Waiting.
      - CREATING: Creating.
      - FAIL: Failure.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListAuraSqlSessions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListAuraSqlSessions --skeleton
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
    "start_time": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListAuraSqlSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  next_marker
    string    **Parameter Description**: Marker value for the next page query. If empty, indicates the current page is the last page.
    **Value Range**: N/A.
  total
    integer    **Parameter Description**: Total count.
    **Value Range**: 1~2147483647。
  sessions.[N].session_id
    string    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  sessions.[N].status
    string    **Parameter Description**: SQL sessionstatus。
    **Value Range**:  
      - RUNNING: Running.
      - CLOSED: Closed.
      - WAITING: Waiting.
      - CREATING: Creating.
      - FAIL: Failure.
  sessions.[N].create_time
    string    **Parameter Description**: sessionCreation time。
    **Value Range**: N/A.
  sessions.[N].endpoint_info.id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-64 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  sessions.[N].endpoint_info.name
    string    **Parameter Description**: EndpointName.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sessions": [
    {
      "create_time": "2025-07-22T08:42:39.000+00:00",
      "endpoint_info": {
        "id": "0470d220-aaaa-410e-a417-0d69a0215683",
        "name": "test2"
      },
      "session_id": "284888e2-c36f-4bec-9b24-e5bf0b386ab0",
      "status": "RUNNING"
    },
    {
      "create_time": "2025-07-22T06:13:47.000+00:00",
      "endpoint_info": {
        "id": "0470d220-aaaa-410e-a417-0d69a0215683",
        "name": "test2"
      },
      "session_id": "4e4b2770-702f-48b7-9737-db107cf63e24",
      "status": "CLOSED"
    }
  ],
  "total": 15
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
