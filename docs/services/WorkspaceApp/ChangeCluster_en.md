# ChangeCluster

Switches the cluster to which a folder belongs.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/change-cluster`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --storage_id
    required    string    path    WKS storage ID.
  --cloud_storage_assignment_ids.[N]
    required    array<string>    body    File system ID.
  --target_cluster_group_id
    required    string    body    Target cluster ID.
  --target_project_config_id
    required    string    body    Target project configuration ID.
```

## Examples

1. Run `hcloud WorkspaceApp ChangeCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ChangeCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_storage_assignment_ids": [
      {}
    ],
    "target_cluster_group_id": "value",
    "target_project_config_id": "value"
  },
  "path": {
    "project_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ChangeCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    string    Unique identifier of storage.
  items.[N].attach_id
    string    Target user ID.
  items.[N].attach
    string    Target user.
  items.[N].quota
    integer    Quota.
  items.[N].action_put
    boolean    Permission of cloud storage on local devices for upload:
    **true**: allowed
    **false**: not allowed
  items.[N].action_get
    boolean    Permission of cloud storage on local devices for download:
    **true**: allowed
    **false**: not allowed
  items.[N].roam_action_put
    boolean    Permission of cloud storage on cloud desktops/cloud applications for upload.
    **true**: allowed
    **false**: not allowed
  items.[N].roam_action_get
    boolean    Permission of cloud storage on cloud desktops/cloud applications for download.
    **true**: allowed
    **false**: not allowed
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
