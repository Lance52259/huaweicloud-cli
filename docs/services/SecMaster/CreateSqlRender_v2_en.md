# CreateSqlRender

This API is used create ad hoc SQL parameter rendering.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries/sql-render`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --from
    optional    integer    body    Start.
  --inter_active_params.[N].key
    optional    string    body    Key.
  --inter_active_params.[N].operator
    optional    string    body    Query operation.
  --inter_active_params.[N].value
    optional    string    body    Value.
  --query
    optional    string    body    Query statement.
  --script_params.[N].key
    optional    string    body    Key.
  --script_params.[N].value
    optional    string    body    Value.
  --session_id
    optional    string    body    Console session ID.
  --time_zone
    optional    string    body    Time zone.
  --to
    optional    integer    body    End.
  --transform_query
    optional    string    body    Query statement.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateSqlRender/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateSqlRender/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "from": 0,
    "inter_active_params": [
      {
        "key": "string",
        "operator": "string",
        "value": "string"
      }
    ],
    "query": "string",
    "script_params": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "session_id": "string",
    "time_zone": "string",
    "to": 0,
    "transform_query": "string"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateSqlRender/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operate_id
    string    Flink SQL gateway operation ID, which is used to query data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate_id": "ae4f9fb0-efcb-41cf-9be3-e99c825d6e60"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
