# CheckRecord

Provides statistics on the number of issues scanned each time.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}/checkrecord`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsCheck CheckRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck CheckRecord --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsCheck CheckRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
