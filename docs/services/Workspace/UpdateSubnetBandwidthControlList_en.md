# UpdateSubnetBandwidthControlList

Modifies Workspace bandwidth control.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/control-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Workspace bandwidth ID.
  --add_control_list.[N]
    optional    array<string>    body    Desktops to be added.
  --control_mode
    optional    string    body    Control method.
    - **BLACK**: blacklist control
    - **WHITE**: whitelist control
  --remove_control_list.[N]
    optional    array<string>    body    Desktops to be deleted.
```

## Examples

1. Run `hcloud Workspace UpdateSubnetBandwidthControlList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSubnetBandwidthControlList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "add_control_list": [
      {}
    ],
    "control_mode": "value",
    "remove_control_list": [
      {}
    ]
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateSubnetBandwidthControlList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
