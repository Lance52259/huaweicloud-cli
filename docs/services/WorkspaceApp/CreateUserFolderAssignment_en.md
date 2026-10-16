# CreateUserFolderAssignment

If the directory of the personal folder to create already exists, only the policy is updated and the directory is not created repeatedly.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-storages/{{storage_id}}/actions/create-folder`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --storage_id
    required    string    path    WKS storage ID.
  --items.[N].attach_id
    required    string    body    Target user ID.
  --items.[N].attach_name
    required    string    body    Target user.
  --items.[N].action_get
    optional    boolean    body    Permission of cloud storage on local devices for download:
    **true**: allowed
    **false**: not allowed
  --items.[N].action_put
    optional    boolean    body    Permission of cloud storage on local devices for upload:
    **true**: allowed
    **false**: not allowed
  --items.[N].file_system_quota
    optional    integer    body    Quota.
  --items.[N].roam_action_get
    optional    boolean    body    Permission of cloud storage on cloud desktops/cloud applications for download:
    **true**: allowed
    **false**: not allowed
  --items.[N].roam_action_put
    optional    boolean    body    Permission of cloud storage on cloud desktops/cloud applications for upload:
    **true**: allowed
    **false**: not allowed
```

## Examples

1. Run `hcloud WorkspaceApp CreateUserFolderAssignment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateUserFolderAssignment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "items": [
      {
        "action_get": true,
        "action_put": true,
        "attach_id": "value",
        "attach_name": "value",
        "file_system_quota": 1,
        "roam_action_get": true,
        "roam_action_put": true
      }
    ]
  },
  "path": {
    "project_id": "value",
    "storage_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateUserFolderAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    string    Unique identifier of the storage.
  items.[N].region_id
    string    Region ID.
  items.[N].tenant_id
    string    Tenant ID.
  items.[N].domain_id
    string    Domain ID.
  items.[N].folder_name
    string    Folder name.
  items.[N].attach
    string    Username.
  items.[N].attach_id
    string    User ID.
  items.[N].attach_type
    string    Associated object type.
    **USER**: user
    **USER_GROUP**: user group
  items.[N].error_message
    string    Error message.
  items.[N].is_success
    boolean    Whether the creation is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "attach": "psc",
      "attach_id": "e8be1ecbae8b49ac9ad30124dbe9d41e",
      "attach_type": "USER",
      "domain_id": "06efbb8c1100d47c0f20c00d54efeba0",
      "folder_name": "My Files1",
      "id": "842486659197960192",
      "is_success": true,
      "region_id": "cn-north-7",
      "tenant_id": "5be809d45f1a4bb39c6c9256efe00adf"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
