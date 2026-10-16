# CreateDesktopPoolAuthorizedObjects

Query users and user groups authorized by a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --action
    required    string    body    Action. Options: **ADD** (adding an authorized user or user group), **REMOVE** (removing an authorized user or user group), and **CHANGE_PRIVILEGE** (modifying the permission group of an authorized user or user group).
  --objects.[N].created_at
    optional    string    body    Creation time.
  --objects.[N].domain
    optional    string    body    Domain name of the user/user group.
  --objects.[N].object_id
    optional    string    body    User ID or user group ID.
  --objects.[N].object_name
    optional    string    body    Username or user group name.
  --objects.[N].object_type
    optional    string    body    Enumeration of bound object types.
    
    - USER: user
    - USER_GROUP: user group
  --objects.[N].user_group
    optional    string    body    Specifies the user permission group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: Standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
```

## Examples

1. Run `hcloud Workspace CreateDesktopPoolAuthorizedObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktopPoolAuthorizedObjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "objects": [
      {
        "created_at": "value",
        "domain": "value",
        "object_id": "value",
        "object_name": "value",
        "object_type": "value",
        "user_group": "value"
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateDesktopPoolAuthorizedObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
