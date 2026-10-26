# SetMaintenanceMode

Sets the desktop administrator maintenance mode in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktops/maintenance-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace SetMaintenanceMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace SetMaintenanceMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace SetMaintenanceMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
