# BatchDeleteDesktops

Deletes desktops in batches. The deleted desktops cannot be restored.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    IDs of the desktops to be deleted.
  --delete_users
    optional    boolean    body    After a desktop is deleted, if the current user does not have other desktops, the desktop user can be deleted. The options are true (yes) and false (no). The default value is **false**.
  --email_notification
    optional    boolean    body    Whether to send an email notification. The options are true (yes) and false (no). The default value is **true**.
  --is_force_delete
    optional    boolean    body    Whether to perform force deletion or not. **true**: yes; **false**: no
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchDeleteDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteDesktops --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delete_users": true,
    "desktop_ids": [
      {}
    ],
    "email_notification": true,
    "is_force_delete": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchDeleteDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "abc85365-0b2e-4b4f-a091-f7db72072d4b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
