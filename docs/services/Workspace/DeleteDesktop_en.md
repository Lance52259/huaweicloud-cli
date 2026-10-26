# DeleteDesktop

Deletes one desktop. The deleted desktop cannot be restored.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/desktops/{{desktop_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace DeleteDesktop --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteDesktop --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace DeleteDesktop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
