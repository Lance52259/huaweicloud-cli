# UpdateCloudUserFolderAssignment

Creates a personal folder.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/update-folder/{{cloud_assignment_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cloud_assignment_id
    required    string    path    Folder ID.
  --storage_id
    required    string    path    WKS storage ID.
  --update_user_assignment_info.action_get
    optional    boolean    body    Permission of cloud storage on local devices for download:
    **true**: allowed
    **false**: not allowed
  --update_user_assignment_info.action_put
    optional    boolean    body    Permission of cloud storage on local devices for upload:
    **true**: allowed
    **false**: not allowed
  --update_user_assignment_info.file_system_quota
    optional    integer    body    Quota.
  --update_user_assignment_info.roam_action_get
    optional    boolean    body    Permission of cloud storage on cloud desktops/cloud applications for download:
    **true**: allowed
    **false**: not allowed
  --update_user_assignment_info.roam_action_put
    optional    boolean    body    Permission of cloud storage on cloud desktops/cloud applications for upload:
    **true**: allowed
    **false**: not allowed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp UpdateCloudUserFolderAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateCloudUserFolderAssignment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "update_user_assignment_info": {
      "action_get": true,
      "action_put": true,
      "file_system_quota": 2147483647,
      "roam_action_get": true,
      "roam_action_put": true
    }
  },
  "path": {
    "cloud_assignment_id": "value",
    "project_id": "value",
    "storage_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp UpdateCloudUserFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
