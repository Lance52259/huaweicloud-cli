# BatchDeleteWorkspaces

This API is used to delete workspaces.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/workspaces/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DataArts Studio instance ID. For details about how to obtain it, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --workspace_ids.[N]
    required    array<string>    body    List of workspace IDs to be deleted. For details about how to obtain them, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
```

## Examples

1. Run `hcloud DataArtsStudio BatchDeleteWorkspaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchDeleteWorkspaces --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "workspace_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchDeleteWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    Response message.
  is_success
    boolean    Whether the operation is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
