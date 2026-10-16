# UpdateCloudUserFolderAssignment

Creates a personal folder.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/update-folder/{{cloud_assignment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud WorkspaceApp UpdateCloudUserFolderAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateCloudUserFolderAssignment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "update_user_assignment_info": {
      "action_get": true,
      "action_put": true,
      "file_system_quota": 1,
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

```bash
hcloud WorkspaceApp UpdateCloudUserFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
