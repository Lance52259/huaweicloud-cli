# UpdateSearchCondition

This API is used to modify search criteria.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/conditions/{{condition_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster UpdateSearchCondition/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateSearchCondition/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "condition_name": "value",
    "query": "value"
  },
  "path": {
    "condition_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateSearchCondition/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
