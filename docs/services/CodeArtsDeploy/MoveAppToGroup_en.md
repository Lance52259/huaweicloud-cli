# MoveAppToGroup

This API is used to move applications to a specified group (batch operations are supported).

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/projects/{{project_id}}/applications/groups/move`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_ids.[N]
    required    array<string>    body    Application ID
  --group_id
    required    string    body    Group ID
```

## Examples

1. Run `hcloud CodeArtsDeploy MoveAppToGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy MoveAppToGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "group_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy MoveAppToGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].code
    string    Failed or not
  result.[N].application_id
    string    Application ID
  result.[N].application_name
    string    Application name
  result.[N].error_code
    string    Error code
  result.[N].error_msg
    string    Error message
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
