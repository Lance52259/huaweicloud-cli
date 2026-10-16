# DeleteDesktopSubResources

Deletes depended resources of a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop/delete-sub-resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    Desktop IDs.
  --sub_resource_type
    required    string    body    Type of the depended resource to be deleted. **DESKTOP_SHARER**: desktop collaboration resources
  --order_id
    optional    string    body    Order ID.
```

## Examples

1. Run `hcloud Workspace DeleteDesktopSubResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteDesktopSubResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "order_id": "value",
    "sub_resource_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace DeleteDesktopSubResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the cloud desktop creation task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3979904c-7beb-4f34-835f-2fa989a5550a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
