# ListAuraStatementRecords

Query SQL execution records. Query SQL execution records under the specified session. Enter workspace_id, session_id, statement_id (optional), status (optional), pagination parameters limit and marker; outputs SQL execution records for this session. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-statement-records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    **Value Range**: 1~2147483647.
    **Default Value**: N/A.
  --endpoint_id
    optional    string    query    **Parameter Description**: Parameters for retrieving endpoints by ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100.
    **Default Value**: 10.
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
      - 0: API.
      - 1: Console.
    **Default Value**: N/A.
  --start_time
    optional    integer    query    **Parameter Description**:  Statement record list query start time, this time is statement creation time, timestamp, unit: seconds.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647.
    **Default Value**: N/A.
  --statement_id
    optional    string    query    **Parameter Description**: statement id.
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

1. Run `hcloud AIDataLake ListAuraStatementRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListAuraStatementRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
    "statement_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud AIDataLake ListAuraStatementRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
