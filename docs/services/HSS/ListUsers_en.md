# ListUsers

This API is used to query the server list of an account.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    string    query    **Definition**
    Type.
    **Constraints**
    N/A
    **Range**
    - **host**
    - **container**
    
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --login_permission
    optional    boolean    query    **Definition**
    Whether login is allowed.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --part_match
    optional    boolean    query    **Definition**
    Whether fuzzy match is used.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --root_permission
    optional    boolean    query    **Definition**
    Whether the user has root permissions.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  --user_group
    optional    string    query    **Definition**
    Whether a group is a server user group.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  --user_name
    optional    string    query    **Definition**
    Account name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "login_permission": true,
    "offset": 1,
    "part_match": true,
    "private_ip": "value",
    "root_permission": true,
    "user_group": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_ip
    string    **Definition**
    Server IP Address
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].user_name
    string    **Definition**
    Username
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].login_permission
    boolean    **Definition**
    Whether login is allowed.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  data_list.[N].root_permission
    boolean    **Definition**
    Administrator permissions
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].user_group_name
    string    **Definition**
    User group.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].user_home_dir
    string    **Definition**
    User directory.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].shell
    string    **Definition**
    User startup shell
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].recent_scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].first_scan_time
    integer    **Definition**
    First scan time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].container_name
    string    **Definition**
    Container instance name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "0bf792d910xxxxxxxxxxx52cb7e63exxx",
      "container_id": "ce794b8a6-xxxx-xxxx-xxxxx-36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "host_id": "13xxxxxxxece69",
      "host_ip": "192.168.0.1",
      "host_name": "test",
      "login_permission": false,
      "recent_scan_time": 1667039707730,
      "root_permission": false,
      "shell": "/sbin/nologin",
      "user_group_name": "bin",
      "user_home_dir": "/bin",
      "user_name": "bin"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
