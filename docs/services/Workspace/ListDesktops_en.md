# ListDesktops

Queries desktop VMs.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --computer_name
    optional    string    query    Desktop name.
  --desktop_id
    optional    array<string>    query    Desktop ID. Up to 100 desktop IDs can be queried.
  --desktop_ip
    optional    string    query    Desktop IP address.
  --desktop_type
    optional    string    query    Desktop type. If this parameter is left empty, all desktops are queried. Use commas (,) to separate multiple types.
    - DEDICATED: common desktop, including dedicated desktop and dedicated desktop.
    - SHARED: Multiple users share the desktop.
  --domain_status
    optional    integer    query    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --is_share_desktop
    optional    boolean    query    Whether the desktop is a collaborative desktop.
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 1000 and defaults to 1000.
  --offset
    optional    integer    query    Start position for pagination query. The value starts from 0.
  --pool_id
    optional    string    query    Desktop pool ID. Use commas (,) to separate multiple desktop pool IDs.
  --status
    optional    string    query    Desktop running status.
  --subnet_id
    optional    string    query    Subnet ID of the desktop.
  --tag
    optional    string    query    Desktop tag. Examples:
    - key1=value1
    - key1=value1, key2=value2
  --user_name
    optional    array<string>    query    Desktop owner (fuzzy user name search supported).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktops --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "desktop_id": [
      "value1"
    ],
    "desktop_ip": "value",
    "desktop_type": "value",
    "domain_status": 1,
    "enterprise_project_id": "value",
    "is_share_desktop": true,
    "limit": 1,
    "offset": 1,
    "pool_id": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_name": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of desktops.
  desktops.[N].domain_id
    string    Domain ID.
  desktops.[N].project_id
    string    Project ID.
  desktops.[N].desktop_id
    string    Desktop ID.
  desktops.[N].computer_name
    string    Computer name.
  desktops.[N].os_host_name
    string    Computer name in the OS.
  desktops.[N].created
    string    Creation time.
  desktops.[N].ip_address
    string    Desktop IP address.
  desktops.[N].user_name
    string    Username.
  desktops.[N].attach_user_infos.[N].user_id
    string    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  desktops.[N].attach_user_infos.[N].user_name
    string    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  desktops.[N].attach_user_infos.[N].domain
    string    Domain to which the user belongs.
  desktops.[N].attach_user_infos.[N].user_group
    string    Specifies the user group to which the desktop user belongs.
    - sudo: Linux administrator group.
    - default: default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktops.[N].attach_user_infos.[N].type
    string    Object type. The default value is **USER**. The options are:
    - **USER**: user
    - **GROUP**: user group
  desktops.[N].user_group
    string    Permission group.
  desktops.[N].sid
    string    SID of the desktop.
  desktops.[N].ou_name
    string    OU name.
  desktops.[N].enterprise_project_id
    string    Enterprise project ID.
  desktops.[N].tags.[N].key
    string    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  desktops.[N].tags.[N].value
    string    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  desktops.[N].in_maintenance_mode
    boolean    In administrator maintenance mode or not.
  desktops.[N].share_resource_sku
    string    Desktop collaboration resource SKU code.
  desktops.[N].desktop_type
    string    Desktop type.
  desktops.[N].desktop_detail_type
    string    Details of the desktop type.
  desktops.[N].subnet_id
    string    Subnet ID of the desktop.
  desktops.[N].bill_resource_id
    string    Billing resource ID of the desktop.
  desktops.[N].status
    string    Desktop running status.
  desktops.[N].task_status
    string    Task status of the desktop.
  desktops.[N].availability_zone
    string    AZ.
  desktops.[N].connect_status
    string    Desktop connection status.
  desktops.[N].pool_id
    string    Desktop pool ID.
  desktops.[N].domain_status
    integer    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktops": [
    {
      "computer_name": "ZRYUAN107",
      "created": "2022-02-23 04:02:07",
      "desktop_id": "a6f6e2d1-cc62-46f3-865b-9ae6ae0afde0",
      "in_maintenance_mode": false,
      "ip_address": "10.0.9.25",
      "share_resource_sku": "workspace.collaborativedesktop.6party.standard",
      "sid": "3db90102-d11d-4d13-9a96-104696d3c6a3",
      "user_group": "administrators",
      "user_name": "zryuan1"
    },
    {
      "computer_name": "CHENYC01",
      "created": "2022-02-22 12:14:59",
      "desktop_id": "248077ea-bb64-4e58-b5e8-6b686600920e",
      "in_maintenance_mode": true,
      "ip_address": "10.0.9.103",
      "share_resource_sku": "workspace.collaborativedesktop.6party.standard",
      "sid": "352cf09d-ee15-4ef1-aa49-8d673972b4e6",
      "user_group": "administrators",
      "user_name": "chenyc"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
