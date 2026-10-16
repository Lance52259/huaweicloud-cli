# ListProjectRolePermissions

View role permissions of a project.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/project-role/permissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    query    **Definition**:
    Project ID, which uniquely identifies a CodeArts Req project. The value is the same as that of **project_id** in the URL **https://{host}/cloudartifact/project/{project_id}/repository** on the list page of self-hosted repos.
    **Constraints**:
    String length: 32 characters.
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsArtifact ListProjectRolePermissions --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N].id
    string    **Definition**
    **id**.
    **Range**
    N/A.
  result.[N].role_id
    integer    **Definition**
    Role ID.
    **Range**
    N/A.
  result.[N].devuc_role_id
    string    **Definition**
    ID of the DevUC role.
    **Range**
    N/A.
  result.[N].project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.[N].is_permission_config
    boolean    **Definition**
    Whether the user has the permission configuration permission.
    **Range**
    N/A.
  result.[N].is_change_pkg_status
    boolean    **Definition**
    Whether the package status can be changed.
    **Range**
    N/A.
  result.[N].is_upload
    boolean    **Definition**
    Whether the package can be uploaded.
    **Range**
    N/A.
  result.[N].is_delete_restore_test_pkg
    boolean    **Definition**
    Whether the test package can be deleted and restored.
    **Range**
    N/A.
  result.[N].is_delete_restore_prod_pkg
    boolean    **Definition**
    Whether the production package can be deleted and restored.
    **Range**
    N/A.
  result.[N].is_edit_test_pkg
    boolean    **Definition**
    Whether the test package can be edited.
    **Range**
    N/A.
  result.[N].is_mkdir
    boolean    **Definition**
    Whether a folder can be created.
    **Range**
    N/A.
  result.[N].is_download
    boolean    **Definition**
    Whether the download can be performed.
    **Range**
    N/A.
  result.[N].is_restore_all
    boolean    **Definition**
    Whether items in the recycle bin can be restored.
    **Range**
    N/A.
  result.[N].is_empty
    boolean    **Definition**
    Empty or not.
    **Range**
    N/A.
  result.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A.
  result.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    N/A.
  result.[N].migrated_630
    integer    **Definition**
    **migrated_630**.
    **Range**
    N/A.
  result.[N].region
    string    **Definition**
    Area.
    **Range**
    N/A.
  result.[N].user_id
    string    **Definition**
    User ID.
    **Range**
    N/A.
  result.[N].roles
    string    **Definition**
    Role.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "create_time": 0,
      "devuc_role_id": "string",
      "id": "string",
      "is_change_pkg_status": true,
      "is_delete_restore_prod_pkg": true,
      "is_delete_restore_test_pkg": true,
      "is_download": true,
      "is_edit_test_pkg": true,
      "is_empty": true,
      "is_mkdir": true,
      "is_permission_config": true,
      "is_restore_all": true,
      "is_upload": true,
      "migrated_630": 0,
      "project_id": "string",
      "region": "string",
      "role_id": 0,
      "roles": "string",
      "update_time": 0,
      "user_id": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
