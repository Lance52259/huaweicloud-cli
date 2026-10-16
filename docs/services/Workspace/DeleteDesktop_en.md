# DeleteDesktop

Deletes one desktop. The deleted desktop cannot be restored.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/desktops/{{desktop_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --delete_users
    optional    boolean    query    After a desktop is deleted, if the current user does not have other desktops, the desktop user can be deleted. The options are true (yes) and false (no). The default value is **false**.
  --email_notification
    optional    boolean    query    Whether to send an email notification to the desktop user after a desktop is deleted. The options are true (yes) and false (no). The default value is **true**.
  --is_force_delete
    optional    boolean    query    Whether force deletion is performed.
```

## Examples

1. Run `hcloud Workspace DeleteDesktop --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteDesktop --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  },
  "query": {
    "delete_users": true,
    "email_notification": true,
    "is_force_delete": true
  }
}
```

```bash
hcloud Workspace DeleteDesktop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
