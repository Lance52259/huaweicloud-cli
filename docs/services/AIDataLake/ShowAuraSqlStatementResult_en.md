# ShowAuraSqlStatementResult

Query SQL statement execution result.
Users can query through this API SQL statement execution result, input is SQL Session id、statement ID, returns execution result.
This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}`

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
  --statement_id
    required    string    path    **Parameter Description**: statement id。
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, underscores.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --is_enable_obs_path
    optional    boolean    query    **Parameter Description**: Whether to return the OBS path of the result set.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Return the OBS path of the result set.
      - false: Return result set.
    **Default Value**: N/A.
  --page_num
    optional    integer    query    **Parameter Description**: Query page number.
    **Constraints**: N/A.
    **Value Range**: 1~2147483647。
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowAuraSqlStatementResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowAuraSqlStatementResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "session_id": "value",
    "statement_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "is_enable_obs_path": true,
    "page_num": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowAuraSqlStatementResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "err_code": "0",
      "message": "",
      "num_rows": 2,
      "page_count": 1,
      "page_no": 1,
      "result_set": {
        "columns": [
          {
            "column_id": 1,
            "format": 0,
            "name": "a",
            "size": 4,
            "table_id": 2147483647,
            "type": 23,
            "type_mod": -1
          },
          {
            "column_id": 2,
            "format": 0,
            "name": "b",
            "size": 4,
            "table_id": 2147483647,
            "type": 23,
            "type_mod": -1
          }
        ],
        "rows": [
          [
            "1",
            "2"
          ],
          [
            "1",
            "2"
          ]
        ]
      },
      "row_count": 2,
      "sql_state": "0",
      "statement_id": "49131d25-1824-4f29-860c-832bdd19dfd3",
      "status": "PGRES_TUPLES_OK"
    }
  ],
  "session_id": "6399466e-8908-4c9d-8399-48479c8b06f7",
  "statement_id": "49131d25-1824-4f29-860c-832bdd19dfd3",
  "status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
