# AttachInstances

Assigns a desktop to a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/attach`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify a policy for generating desktop names. If a desktop name is specified, the specified desktop name is used preferentially.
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
  --encrypt_type
    optional    string    body    Encryption type.
    - **KEEP**: original encryption state retained
    - **UNENCRYPTED**: not encrypted
    - **ENCRYPTED**: encrypted (**kms_id** needs to be uploaded at the same time)
  --image_id
    optional    string    body    Template ID: This parameter is mandatory only when the image needs to be changed.
  --image_type
    optional    string    body    Image type. This parameter is mandatory only when the image needs to be changed.
  --kms_id
    optional    string    body    Key ID. This parameter is mandatory when **encrypt_type** is set to **ENCRYPTED**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace AttachInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AttachInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_name_policy_id": "string",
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
    "encrypt_type": "KEEP",
    "image_id": "string",
    "image_type": "string",
    "kms_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace AttachInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the cloud desktop assignment task.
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
