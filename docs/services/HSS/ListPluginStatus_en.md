# ListPluginStatus

This API is used to fetch the applied plugin list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/plugins/attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --plugin_code
    required    string    query    **Definition**
    Plug-in ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    - **not_installed**
    - **online**
    - **offline**
    - **install_failed**
    - **installing**
    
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
  --host_ids
    optional    array<string>    query    **Definition**
    Server ID list.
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
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_status
    optional    array<string>    query    **Definition**
    Server status.
    **Constraints**
    N/A
    **Range**
    - **ACTIVE**: running
    - **BUILDING**: creating
    - **ERROR**: faulty
    - **SHUTOFF**: shut down
    
    **Default Value**
    N/A
  --host_type
    optional    string    query    **Definition**
    Server type.
    **Constraints**
    N/A
    **Range**
    - **host**: non-container host
    - **container**: container host
    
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
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --os_arch
    optional    string    query    **Definition**
    System architecture.
    **Constraints**
    N/A
    **Range**
    - **x86_64**: x86 architecture
    - **arm**: Arm architecture
    
    **Default Value**
    N/A
  --os_type
    optional    string    query    **Definition**
    Server OS.
    **Constraints**
    N/A
    **Range**
    - **linux**: Linux OS
    - **Windows**: Windows OS
    
    **Default Value**
    N/A
  --plugin_status
    optional    string    query    **Definition**
    Plug-in status.
    **Constraints**
    N/A
    **Range**
    - **not_installed**
    - **installing**
    - **install_fail**
    - **starting**
    - **running**
    - **start_fail**
    - **offline**
    - **stopping**
    - **stopped**
    - **updating**
    - **update_failed**
    - **uninstalling**
    - **uninstall_failed**
    
    **Default Value**
    N/A
  --plugin_version
    optional    string    query    **Definition**
    Plug-in version.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPluginStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPluginStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "enterprise_project_id": "value",
    "host_ids": [
      "value1"
    ],
    "host_name": "value",
    "host_status": [
      "value1"
    ],
    "host_type": "value",
    "limit": 1,
    "offset": 1,
    "os_arch": "value",
    "os_type": "value",
    "plugin_code": "value",
    "plugin_status": "value",
    "plugin_version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPluginStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    N/A
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_type
    string    **Definition**
    Server type.
    **Range**
    - **host**: non-container host
    - **container**: container host
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    - **ACTIVE**: running
    - **BUILDING**: creating
    - **ERROR**: faulty
    - **SHUTOFF**: shut down
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    - **not_installed**
     - **online**
    - **offline**
    - **install_failed**
    - **installing**
  data_list.[N].agent_version
    string    **Definition**
    Agent version.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].os_type
    string    **Definition**
    OS type.
    **Range**
    - **linux**: Linux OS
    - **windows**: Windows OS
  data_list.[N].os_arch
    string    **Definition**
    System architecture.
    **Range**
    - **x86_64**: x86 architecture
    - **arm**: Arm architecture
  data_list.[N].os_name
    string    **Definition**
    System name.
    **Range**
    N/A
  data_list.[N].os_version
    string    **Definition**
    OS type.
    **Range**
    - **linux**: Linux OS
    - **windows**: Windows OS
  data_list.[N].plugin_status
    string    **Definition**
    Plug-in status.
    **Range**
    - **not_installed**
    - **installing**
    - **install_fail**
    - **starting**
    - **running**
    - **start_fail**
    - **offline**
    - **stopping**
    - **stopped**
    - **updating**
    - **update_failed**
    - **uninstalling**
    - **uninstall_failed**
  data_list.[N].plugin_version
    string    **Definition**
    Plug-in version.
    **Range**
    N/A
  data_list.[N].status_detail
    string    **Definition**
    Cause of the plug-in operation failure, for example, a plug-in fails to be installed, started, stopped, updated, uninstalled, or a plug-in is offline.
    **Range**
    N/A
  data_list.[N].install_progress
    string    **Definition**
    Plug-in installation progress, in percentage.
    **Range**
    0-99
  data_list.[N].remaining_time
    string    **Definition**
    Remaining time for installing the plug-in, in minutes.
    **Range**
    N/A
  data_list.[N].protect_status
    string    **Definition**
    Server protection status.
    **Range**
    - **closed**: disabled
    - **opened**: protected
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "agent_version": "1.0.0",
      "asset_value": "common",
      "host_id": "5f69af31-bfdc-40b3-8c64-xxx",
      "host_name": "test",
      "host_status": "ACTIVE",
      "host_type": "host",
      "os_arch": "x86_64",
      "os_name": "CentOS",
      "os_type": "Linux",
      "os_version": "7",
      "plugin_status": "not_installed",
      "private_ip": "1.1.1.1",
      "protect_status": "opened",
      "public_ip": ""
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
