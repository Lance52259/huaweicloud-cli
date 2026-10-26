# ListDockerPlugins

This API is used to query the plug-in list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/plugins`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    query    **Definition**
    Plug-in
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    opa-docker-authz
  --above_version
    optional    boolean    query    Whether to return all the versions later than the current version.
  --agent_status
    optional    string    query    **Definition**
    Agent status
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    **Default Value**
    None
  --charging_mode
    optional    string    query    Billing mode.
  --detect_result
    optional    string    query    **Definition**
    Check result.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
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
  --group_id
    optional    string    query    Unique ID of a server group.
  --group_name
    optional    string    query    Server group name.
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
  --host_status
    optional    string    query    **Definition**
    Server status
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --ip_addr
    optional    string    query    EIP or private IP address.
  --label
    optional    string    query    Asset tag
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --os_type
    optional    string    query    **Definition**
    OS type.
    **Constraints**
    N/A
    **Range**
    
    - **Linux**: Linux OS.
    - **Windows**: Windows OS.
    **Default Value**
    N/A
  --outside_host
    optional    boolean    query    **Definition**
    Whether a server is a non-Huawei Cloud server.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    **Default Value**
    false
  --plugin
    optional    string    query    **Definition**
    Plug-in type.
    **Constraints**
    N/A
    **Range**
    
    - **opa-docker-authz**: Docker plug-in.
    **Default Value**
    opa-docker-authz
  --policy_group_id
    optional    string    query    Policy group ID.
  --policy_group_name
    optional    string    query    Policy group name.
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --protect_status
    optional    string    query    Protection status.
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
  --refresh
    optional    boolean    query    **Definition**
    Whether to forcibly synchronize servers from ECS.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    **Default Value**
    false
  --version
    optional    string    query    **Definition**
    Enabled HSS edition.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListDockerPlugins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListDockerPlugins --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "above_version": true,
    "agent_status": "value",
    "asset_value": "value",
    "charging_mode": "value",
    "detect_result": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "host_id": "value",
    "host_name": "value",
    "host_status": "value",
    "ip_addr": "value",
    "label": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "os_type": "value",
    "outside_host": true,
    "plugin": "value",
    "policy_group_id": "value",
    "policy_group_name": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "refresh": true,
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListDockerPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].host_name
    string    Server name
  data_list.[N].host_id
    string    Server ID
  data_list.[N].private_ip
    string    Private IP address
  data_list.[N].public_ip
    string    Public IP Address
  data_list.[N].os_type
    string    OS type.
  data_list.[N].plugin_name
    string    Plugin
  data_list.[N].plugin_version
    string    Plug-in version
  data_list.[N].plugin_status
    string    Plug-in status
  data_list.[N].upgrade_status
    string    Plug-in upgrade status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "host_id": "08cfa327-b01b-39fa-989c-9842d4e5a4d3",
      "host_name": "Z00840245-TNISN",
      "os_type": "Linux",
      "plugin_name": "xxx",
      "plugin_status": "xx",
      "plugin_version": "xxx",
      "private_ip": "10.112.30.223",
      "public_ip": "192.168.0.135",
      "upgrade_status": "xx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
