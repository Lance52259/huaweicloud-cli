# ListDesktopPoolAuthorizedObjects

Query users and user groups authorized by a specified desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/{{pool_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. The value ranges from 0 to 100. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
```

## Examples

```bash
hcloud Workspace ListDesktopPoolAuthorizedObjects --cli-profile=profileName --project_id=value --pool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  objects.[N].object_type
    string    Enumeration of bound object types.
    
    - USER: user
    - USER_GROUP: user group
  objects.[N].object_id
    string    User ID or user group ID.
  objects.[N].object_name
    string    Username or user group name.
  objects.[N].domain
    string    Domain name of the user/user group.
  objects.[N].user_group
    string    Specifies the user permission group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: Standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  objects.[N].created_at
    string    Creation time.
  total_count
    integer    Total number of users and user groups that meet the conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objects": [
    {
      "created_at": "2022-05-11T11:45:42.000Z",
      "object_id": "object_id",
      "object_name": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "object_type": "USER",
      "user_group": "administrators"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
