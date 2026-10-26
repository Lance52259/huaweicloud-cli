# CheckRecord

Provides statistics on the number of issues scanned each time.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}/checkrecord`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID
  --end_time
    optional    string    query    End time of the filtering. The filtering is performed based on the start time of the task check.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 1000 records can be displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
  --start_time
    optional    string    query    Start time for filtering tasks. Tasks are filtered based on the start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck CheckRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck CheckRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck CheckRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].check_time
    string    Check time when the task execution starts
  data.[N].check_end_time
    string    Check time when the task execution ends
  data.[N].issue_counts.critical
    integer    Critical Issues
  data.[N].issue_counts.serious
    integer    Major
  data.[N].issue_counts.normal
    integer    Common Problems
  data.[N].issue_counts.prompt
    integer    Suggestion
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
