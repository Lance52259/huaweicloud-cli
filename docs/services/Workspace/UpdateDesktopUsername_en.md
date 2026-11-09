# UpdateDesktopUsername

Changes the associated username of a desktop in the AD scenario.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktops/change-username`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateDesktopUsername --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateDesktopUsername --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_reboot": true,
    "new_user_domain": "string",
    "new_username": "user02",
    "old_user_domain": "string",
    "old_username": "user01"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateDesktopUsername --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
