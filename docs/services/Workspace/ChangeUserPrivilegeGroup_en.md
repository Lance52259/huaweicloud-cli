# ChangeUserPrivilegeGroup

Modifies user permission groups in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/change-user-privilege-group`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktops.[N].desktop_id
    required    string    body    ID of the desktop to be modified.
  --desktops.[N].attach_user_infos.[N].domain
    optional    string    body    Domain to which the user belongs.
  --desktops.[N].attach_user_infos.[N].type
    optional    string    body    Object type. Options:
    - **USER**: user
    - **GROUP**: user group
  --desktops.[N].attach_user_infos.[N].user_name
    optional    string    body    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
  --desktops.[N].attach_user_infos.[N].user_privilege_group
    optional    string    body    User group to which the desktop user belongs.
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --user_privilege_group
    optional    string    body    User permission group to which the desktop user belongs. Desktop users who are not contained in the parameter **desktops** will belong to this permission group.
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
```

## Examples

1. Run `hcloud Workspace ChangeUserPrivilegeGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ChangeUserPrivilegeGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktops": [
      {
        "attach_user_infos": [
          {
            "domain": "value",
            "type": "value",
            "user_name": "value",
            "user_privilege_group": "value"
          }
        ],
        "desktop_id": "value"
      }
    ],
    "user_privilege_group": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ChangeUserPrivilegeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
