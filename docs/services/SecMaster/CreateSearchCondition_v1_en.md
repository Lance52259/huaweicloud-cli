# CreateSearchCondition

This API is used to create search criteria.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/conditions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --condition_name
    required    string    body    Search criterion name.
  --dataspace_id
    required    string    body    Data space ID.
  --pipe_id
    required    string    body    Data pipeline ID.
  --query
    required    string    body    Query statement.
```

## Examples

1. Run `hcloud SecMaster CreateSearchCondition/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateSearchCondition/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "condition_name": "value",
    "dataspace_id": "value",
    "pipe_id": "value",
    "query": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateSearchCondition/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  condition_id
    string    Search criterion ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "condition_id": "a00106ba-bede-453c-8488-b60c70bd6aed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
