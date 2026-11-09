# ExecuteAuraSqlStatement

Execute SQL statements in a specified session.
Users can execute SQL statements through this API, input is SQL statement, SQL Session ID, binding parameters, etc., returns statement execution results or statement id。
This API supports both asynchronous and synchronous execution modes, determined by the input parameter is_sync parameter. If asynchronous execution, used with[View SQL execution results](ShowAuraV2SqlStatementResult.xml) API to query statement results.
If synchronous execution, the API waits for a period to receive results. If execution is complete, it returns the execution result; if not complete, it returns a running status, and subsequently[View SQL execution results](ShowAuraV2SqlStatementResult.xml) API to query statement results.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/aura-sessions/statements`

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
  --session_id
    required    string    body    **Parameter Description**: Session ID.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
  --statement
    required    string    body    **Parameter Description**: SQL Statement information.
    **Constraints**: N/A.
    **Value Range**: 0~10000000。
    **Default Value**: N/A.
  --bindings.[N].[N]
    optional    array<string>    body    -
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
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
  --resultset_fetch_mode
    optional    string    body    **Parameter Description**: Method to get result set.
    **Constraints**: N/A.
    **Value Range**: 
      - DEFAULT: Return result set directly.
      - READ_OBS: Return the path of the result set in the bucket, instead of returning the result set directly.
    **Default Value**: DEFAULT。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ExecuteAuraSqlStatement --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bindings": [
      {}
    ],
    "is_maintain_statement": true,
    "is_sync": true,
    "limit": 100,
    "resultset_fetch_mode": "DEFAULT",
    "session_id": "bc8111bf-3601-4905-8ddd-b41d3e636a4f",
    "statement": "select * from aaa"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Parameter Description**: Response information for SQL execution.
    **Value Range**: 
    Asynchronous or synchronous execution timeout result:
    ## StatementResponse
    - **status**(Integer): Overall request execution status.
      - 0: Success.
      - -1: Failure.
      - 1： Executing.
      - 2: Execution completed but no result set.
      - 3: Queued and waiting.
      - 4: Statement not executed normally.
    - **session_id**(String, UUID): Unique identifier of the current execution session.
    - **statement_id**(String, UUID): Unique identifier of this statement execution.
    Synchronous execution normal return result:
    ## StatementResponse
    - **status**(Integer): Overall request execution status
      - 0: Success.
      - -1: Failure.
      - 1： Executing.
      - 2: Execution completed but no result set.
      - 3: Queued and waiting.
      - 4: Statement not executed normally.
    - **session_id**(String, UUID): Unique identifier of the current execution session.
    - **statement_id**(String, UUID): Unique identifier of this statement execution.
    - **results**（Array of StatementResult objects): Each SQL execution result.
    ---
    ## StatementResult
    - **status**(String): SQL execution status.
      - PGRES_TUPLES_OK: Query succeeded with result set.
      - PGRES_COMMAND_OK: Execution succeeded with no results.
      - PGRES_FATAL_ERROR: Execution failed.
    - **statement_id**（String）：Statement ID.
    - **num_rows**(Integer): Total number of rows in query results.
    - **row_count**(Integer): Actual number of rows returned on the current page.
    - **page_no**(Integer): Current page number.
    - **page_count**（Integer）： Total pages.
    - **err_code**(String): Error code, 0 means no error, see Error for other values message.
    - **sql_state**(String): SQL status code.
    - **message**(String): Execution information or error details.
    - **result_set**（Object，type: StatementResultSet): Contains valid data only when query succeeds, otherwise empty structure.
    ---
    ## StatementResultSet
    - **columns**（Array of RowType objects): Column metadata list.
    - **rows**（Array of String arrays): Actual data rows, each row corresponds to columns in order.
    ---
    ## RowType
    - **name**(String): Column name.
    - **table_id**(Integer): Table ID.
    - **column_id**(Integer): Column ID.
    - **format**(Integer): Format.
    - **type**(Integer): PG type OID.
    - **size**(Integer): Size.
    - **type_mod**（Integer）：typemod。
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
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
