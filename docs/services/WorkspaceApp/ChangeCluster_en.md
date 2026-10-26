# ChangeCluster

Switches the cluster to which a folder belongs.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/change-cluster`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ChangeCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ChangeCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ChangeCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
{
  "items": [
    {
      "action_get": false,
      "action_put": false,
      "attach": "USER001***@local.com",
      "attach_id": "xxx-xxx-x-xxx",
      "id": "xxxxawsd1124901lalp1209",
      "quota": 2147483647,
      "roam_action_get": false,
      "roam_action_put": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
