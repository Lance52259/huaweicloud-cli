# UpdateDesktopUsername

Changes the associated username of a desktop in the AD scenario.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktops/change-username`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --new_username
    required    string    body    If the desktop is associated with a new username, only the username is transferred, without the domain information.
  --old_username
    required    string    body    If the desktop is associated with the original username, only the username is transferred, without the domain information.
  --is_reboot
    optional    boolean    body    Whether to restart the VM after a new username is associated with the desktop. By default, the VM is not restarted.
  --new_user_domain
    optional    string    body    Domain of the new user name associated with the desktop.
  --old_user_domain
    optional    string    body    Domain of the original user name associated with the desktop.
```

## Examples

1. Run `hcloud Workspace UpdateDesktopUsername --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateDesktopUsername --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_reboot": true,
    "new_user_domain": "value",
    "new_username": "value",
    "old_user_domain": "value",
    "old_username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateDesktopUsername --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
