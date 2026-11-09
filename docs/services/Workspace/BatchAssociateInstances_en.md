# BatchAssociateInstances

Pre-assigns desktops to users in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/pre-batch-attach`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --assign_model.assign_dimension
    optional    string    body    Dimension for assignment. Options:
    
    - **USER**: by user
    - **DESKTOP**: by desktop
  --assign_model.desktop_assigin_user_num
    optional    integer    body    Number of users to whom each desktop is automatically assigned. This parameter is mandatory when the sub-policy is **DESKTOP_ASSIGN_FIXED_USER**.
  --assign_model.desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify a policy for generating desktop names. If a desktop name is specified, the specified desktop name is used preferentially.
  --assign_model.priority_strategy
    optional    string    body    Policy indicating assignment priority. The policy name is in the format of *{Dimension}*_*{Sub-policy}*.
    
    - **USER_NO_DESKTOP**: by user - no desktop
    - **USER_FIXED_DESKTOP_NUM**: by user - fixed number of desktops
    - **DESKTOP_ASSIGN_USER_PRIORITY**: by desktop - user first
    - **DESKTOP_ASSIGN_FIXED_USER**: by desktop - fixed user
    - **DESKTOP_ASSIGN_USERS_OR_GROUPS**: by desktop - Each desktop is assigned to all selected users or user groups.
    - **FIXED_RELATION**: fixed assignment relationship in the parameter
  --assign_model.user_assigin_desktop_num
    optional    integer    body    Number of desktops automatically assigned to each user. **USER_FIXED_DESKTOP_NUM** is mandatory when the sub-policy is **USER_NO_DESKTOP**.
  --desktops.[N].attach_user_infos.[N].domain
    optional    string    body    Domain to which the user belongs.
  --desktops.[N].attach_user_infos.[N].type
    optional    string    body    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  --desktops.[N].attach_user_infos.[N].user_group
    optional    string    body    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --desktops.[N].attach_user_infos.[N].user_id
    optional    string    body    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  --desktops.[N].attach_user_infos.[N].user_name
    optional    string    body    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  --desktops.[N].computer_name
    optional    string    body    Desktop name, which must be unique. Enter 1 to 15 characters of only letters, digits, hyphens (-), and underscores (_). It must start with a letter and cannot end with a hyphen (-).
  --desktops.[N].desktop_id
    optional    string    body    ID of the desktop to be assigned.
  --desktops.[N].is_clear_data
    optional    boolean    body    This parameter is valid only when unbinding and binding are performed on the same user. Whether to clear desktop data during binding. The options are **true** (yes) and **false** (no). The default value is **true**.
  --desktops.[N].user_email
    optional    string    body    Valid user email. After a desktop is assigned, a notification will be emailed to the user.
  --desktops.[N].user_group
    optional    string    body    User group to which the desktop user belongs. This parameter is mandatory when **attach_user_infos** is left blank. **attach_user_infos** has a higher priority.
    
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --desktops.[N].user_id
    optional    string    body    User ID.
  --desktops.[N].user_name
    optional    string    body    User to whom a desktop belongs. After a desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 32 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 32 characters. The username cannot be the same as the name of the assigned desktop. This parameter is mandatory when **attach_user_infos** is left blank. **attach_user_infos** has a higher priority.
  --users.[N].domain
    optional    string    body    Domain to which the user belongs.
  --users.[N].type
    optional    string    body    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  --users.[N].user_group
    optional    string    body    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --users.[N].user_id
    optional    string    body    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  --users.[N].user_name
    optional    string    body    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchAssociateInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchAssociateInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assign_model": {
      "assign_dimension": "USER",
      "desktop_assigin_user_num": 0,
      "desktop_name_policy_id": "string",
      "priority_strategy": "USER_NO_DESKTOP",
      "user_assigin_desktop_num": 0
    },
    "desktops": [
      {
        "attach_user_infos": [
          {
            "domain": "string",
            "type": "USER",
            "user_group": "string",
            "user_id": "string",
            "user_name": "string"
          }
        ],
        "computer_name": "string",
        "desktop_id": "string",
        "is_clear_data": true,
        "user_email": "string",
        "user_group": "string",
        "user_id": "string",
        "user_name": "string"
      }
    ],
    "users": [
      {
        "domain": "string",
        "type": "USER",
        "user_group": "string",
        "user_id": "string",
        "user_name": "string"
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
hcloud Workspace BatchAssociateInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  assign_dimension
    string    Dimension for assignment (by user or by desktop).
  desktop.[N].desktop_name
    string    Desktop name.
  desktop.[N].desktop_id
    string    Desktop ID.
  desktop.[N].user_num
    integer    Number of users to whom desktops are to be assigned.
  desktop.[N].user_name
    string    Usernames to which desktops are to be assigned. Use commas (,) to separate multiple usernames.
  user.[N].user_name
    string    Username.
  user.[N].user_id
    string    Desktop ID.
  user.[N].desktop_num
    integer    Number of desktops to be assigned.
  user.[N].desktop_name
    string    Names of desktops to be assigned. Use commas (,) to separate multiple names.
  desktops_attach_infos.[N].desktop_id
    string    ID of the desktop to be assigned.
  desktops_attach_infos.[N].user_name
    string    User to whom a desktop belongs. After a desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 32 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 32 characters. The username cannot be the same as the name of the assigned desktop. This parameter is mandatory when **attach_user_infos** is left blank. **attach_user_infos** has a higher priority.
  desktops_attach_infos.[N].user_id
    string    User ID.
  desktops_attach_infos.[N].user_email
    string    Valid user email. After a desktop is assigned, a notification will be emailed to the user.
  desktops_attach_infos.[N].user_group
    string    User group to which the desktop user belongs. This parameter is mandatory when **attach_user_infos** is left blank. **attach_user_infos** has a higher priority.
    
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktops_attach_infos.[N].computer_name
    string    Desktop name, which must be unique. Enter 1 to 15 characters of only letters, digits, hyphens (-), and underscores (_). It must start with a letter and cannot end with a hyphen (-).
  desktops_attach_infos.[N].is_clear_data
    boolean    This parameter is valid only when unbinding and binding are performed on the same user. Whether to clear desktop data during binding. The options are **true** (yes) and **false** (no). The default value is **true**.
  desktops_attach_infos.[N].attach_user_infos.[N].user_id
    string    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  desktops_attach_infos.[N].attach_user_infos.[N].user_name
    string    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  desktops_attach_infos.[N].attach_user_infos.[N].domain
    string    Domain to which the user belongs.
  desktops_attach_infos.[N].attach_user_infos.[N].user_group
    string    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktops_attach_infos.[N].attach_user_infos.[N].type
    string    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assign_dimension": "USER",
  "desktop": [],
  "user": [
    {
      "desktop_name": "MARKETNOUSER17",
      "desktop_num": 1,
      "user_id": "21bb9f13e6ff42fb96cd62489c446935",
      "user_name": "user1"
    },
    {
      "desktop_name": "MARKETNOUSER18",
      "desktop_num": 1,
      "user_id": "3f6cc4c5d1ff4a79ab826b7964e9ff5d",
      "user_name": "user2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
