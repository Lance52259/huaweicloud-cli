# BatchDetachInstances

Unbinds desktops from users in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/batch-detach`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktops.[N].desktop_id
    optional    string    body    ID of the assigned desktop.
  --desktops.[N].detach_user_infos.[N].domain
    optional    string    body    Domain to which the user belongs.
  --desktops.[N].detach_user_infos.[N].type
    optional    string    body    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  --desktops.[N].detach_user_infos.[N].user_group
    optional    string    body    User group to which the desktop user belongs.
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --desktops.[N].detach_user_infos.[N].user_id
    optional    string    body    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  --desktops.[N].detach_user_infos.[N].user_name
    optional    string    body    Name of the object whose assigned desktop was removed. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  --desktops.[N].is_detach_all_users
    optional    boolean    body    Whether to disassociate all users. The value **true** will invalidate **detach_user_infos** and all users will be disassociated. If the value is **false**, **detach_user_infos** will be used to specify the users to disassociate.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchDetachInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDetachInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktops": [
      {
        "desktop_id": "string",
        "detach_user_infos": [
          {
            "domain": "string",
            "type": "USER",
            "user_group": "string",
            "user_id": "string",
            "user_name": "string"
          }
        ],
        "is_detach_all_users": true
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchDetachInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_operation_list.[N].desktop_id
    string    Desktop ID.
  failed_operation_list.[N].desktop_name
    string    Desktop name.
  failed_operation_list.[N].error_code
    string    Error code.
  failed_operation_list.[N].error_msg
    string    Cause of the operation failure.
  job_id
    string    Task ID. For desktops in a desktop pool, the specific value of **job_id** is returned. For common desktops, the value of this parameter is empty.
  success_job_ids.[N]
    array<string>    Job IDs of successful internal service operations.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_operation_list": [],
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
