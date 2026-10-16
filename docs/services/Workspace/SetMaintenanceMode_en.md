# SetMaintenanceMode

Sets the desktop administrator maintenance mode in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktops/maintenance-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    List of desktop IDs for which the maintenance mode needs to be set.
  --in_maintenance_mode
    required    boolean    body    Enables or disables the administrator maintenance mode.
    - **false**: disabled
    - **true**: enabled
```

## Examples

1. Run `hcloud Workspace SetMaintenanceMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SetMaintenanceMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "in_maintenance_mode": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace SetMaintenanceMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
