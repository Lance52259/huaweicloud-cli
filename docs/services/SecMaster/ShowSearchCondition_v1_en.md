# ShowSearchCondition

Querying Search Criteria Details

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/conditions/{{condition_id}}`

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
```

## Examples

```bash
hcloud SecMaster ShowSearchCondition/v1 --cli-profile=profileName --project_id=value --condition_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  condition_id
    string    Search criterion ID.
  condition_name
    string    Search criterion name.
  dataspace_id
    string    Data space ID.
  pipe_id
    string    Data pipeline ID.
  query
    string    Query statement.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "condition_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "condition_name": "search-test",
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "query": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
