# ChangeUserPrivilegeGroup

Modifies user permission groups in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/change-user-privilege-group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ChangeUserPrivilegeGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ChangeUserPrivilegeGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktops": [
      {
        "attach_user_infos": [
          {
            "domain": "string",
            "type": "USER",
            "user_name": "string",
            "user_privilege_group": "string"
          }
        ],
        "desktop_id": "string"
      }
    ],
    "user_privilege_group": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ChangeUserPrivilegeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
