# ShowSubnetBandwidthControlList

Queries Workspace bandwidth control.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/control-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Workspace bandwidth ID.
  --control_mode
    optional    string    query    Control method. Options:
    - **BLACK**: blacklist
    - **WHITE**: whitelist
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_name
    optional    string    query    Desktop name.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. If this parameter is not specified, all records that meet the search criteria are returned.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --user_name
    optional    string    query    Users to whom desktops are assigned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ShowSubnetBandwidthControlList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ShowSubnetBandwidthControlList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  },
  "query": {
    "control_mode": "value",
    "desktop_id": "value",
    "desktop_name": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ShowSubnetBandwidthControlList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  control_mode
    string    Control method.
    - **BLACK**: blacklist control
    - **WHITE**: whitelist control
  control_list.[N].desktop_id
    string    Desktop ID.
  control_list.[N].desktop_name
    string    Desktop name.
  control_list.[N].desktop_status
    string    Desktop status.
  control_list.[N].pool_id
    string    Pool ID.
  control_list.[N].attach_user_infos.[N].user_id
    string    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  control_list.[N].attach_user_infos.[N].user_name
    string    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  control_list.[N].attach_user_infos.[N].domain
    string    Domain to which the user belongs.
  control_list.[N].attach_user_infos.[N].user_group
    string    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  control_list.[N].attach_user_infos.[N].type
    string    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control_list": [
    {
      "attach_user_infos": [
        {
          "type": "USER",
          "user_group": "string",
          "user_id": "string",
          "user_name": "string"
        }
      ],
      "desktop_id": "string",
      "desktop_name": "string",
      "desktop_status": "string",
      "pool_id": "string"
    }
  ],
  "control_mode": "string",
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
