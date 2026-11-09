# CreateAdhocQuery

This API is used to create an ad hoc query.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/ad-hoc-queries`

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
    optional    integer    body    Start point.
  --query
    optional    string    body    Query details.
  --query_type
    optional    string    body    Query type.
  --script_params.[N].key
    optional    string    body    Key.
  --script_params.[N].value
    optional    string    body    Value.
  --session_id
    optional    string    body    UUID
  --source_page
    optional    string    body    Source page.
  --sql_render_from
    optional    integer    body    Start point.
  --sql_render_to
    optional    integer    body    End point.
  --time_zone
    optional    string    body    Time zone.
  --to
    optional    integer    body    End point.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateAdhocQuery/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateAdhocQuery/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "from": 0,
    "query": "string",
    "query_type": "string",
    "script_params": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "session_id": "00000000-0000-0000-0000-000000000000",
    "source_page": "string",
    "sql_render_from": 0,
    "sql_render_to": 0,
    "time_zone": "string",
    "to": 0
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
hcloud SecMaster CreateAdhocQuery/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operate_id
    string    Operation ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate_id": "208915df-7150-47d9-a6f9-4aa575efd142"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
