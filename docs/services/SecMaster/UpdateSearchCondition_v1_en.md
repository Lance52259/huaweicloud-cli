# UpdateSearchCondition

This API is used to modify search criteria.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/conditions/{{condition_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --condition_id
    required    string    path    Condition ID.
  --workspace_id
    required    string    path    Workspace ID.
  --condition_name
    required    string    body    Search criterion name.
  --query
    required    string    body    Query statement.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateSearchCondition/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateSearchCondition/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition_name": "string",
    "query": "string"
  },
  "path": {
    "condition_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateSearchCondition/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  condition_id
    string    Search criterion ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "condition_id": "a00106ba-bede-453c-8488-b60c70bd6aed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
