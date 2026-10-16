# UnpublishApp

Unpublishes applications in batches.
> - This operation also removes the authorization on these applications. If the operation is repeated, the operation is successful (response code 200 is returned).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups/{{app_group_id}}/apps/batch-unpublish`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
  --ids.[N]
    required    array<string>    body    Application IDs. Max. 50 to be operated at a time.
```

## Examples

1. Run `hcloud WorkspaceApp UnpublishApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UnpublishApp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "app_group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UnpublishApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
