# ExecuteAuraSqlStatement

Execute SQL statements in a specified session.
Users can execute SQL statements through this API, input is SQL statement, SQL Session ID, binding parameters, etc., returns statement execution results or statement id.
This API supports both asynchronous and synchronous execution modes, determined by the input parameter is_sync parameter. If asynchronous execution, used with[View SQL execution results] (ShowAuraV2SqlStatementResult.xml) API to query statement results.
If synchronous execution, the API waits for a period to receive results. If execution is complete, it returns the execution result; if not complete, it returns a running status, and subsequently[View SQL execution results] (ShowAuraV2SqlStatementResult.xml) API to query statement results.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/aura-sessions/statements`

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
  --session_id
    required    string    body    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  --statement
    required    string    body    **Parameter Description**: SQL Statement information.
    **Constraints**: N/A.
    **Value Range**: 0~10000000.
    **Default Value**: N/A.
  --bindings.[N].[N]
    optional    array<array<string>>    body    **Parameter Description**: Parameter binding list.
    **Constraints**: N/A.
    **Value Range**: 0~10000.
    **Default Value**: N/A.
  --is_maintain_statement
    optional    boolean    body    **Parameter Description**: Whether from ops channel.
    **Constraints**: N/A.
    **Value Range**:
     - true: Ops channel statement.
     - false: Not ops channel statement.
    **Default Value**: N/A.
  --is_sync
    optional    boolean    body    **Parameter Description**: Synchronous or asynchronous execution.
    **Constraints**: N/A.
    **Value Range**:
      - true: Synchronous.
      - false: Asynchronous.
    **Default Value**: N/A.
  --limit
    optional    integer    body    **Parameter Description**: Limit.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647.
    **Default Value**: N/A.
  --resultset_fetch_mode
    optional    string    body    **Parameter Description**: Method to get result set.
    **Constraints**: N/A.
    **Value Range**:
      - DEFAULT: Return result set directly.
      - READ_OBS: Return the path of the result set in the bucket, instead of returning the result set directly.
    **Default Value**: DEFAULT.
```

## Examples

1. Run `hcloud AIDataLake ExecuteAuraSqlStatement --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bindings": [
      {}
    ],
    "is_maintain_statement": true,
    "is_sync": true,
    "limit": 1,
    "resultset_fetch_mode": "value",
    "session_id": "value",
    "statement": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
