# ListWtpProtectHost

This API is used to query the servers protected by web tamper protection (WTP).

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --agent_status
    optional    string    query    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
    - **not_installed**: The agent is not installed.
    - **online**: The agent is online.
    - **offline**: The agent is offline.
    
    **Default Value**
    None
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
  --group_name
    optional    string    query    **Definition**
    Server group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    None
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
    - **Linux**
    - **Windows**
    
    **Default Value**
    None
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
    optional    string    query    **Definition**
    Web tamper protection status.
    **Constraints**
    N/A
    **Range**
    - **opened**: Web tamper protection is enabled.
    
    **Default Value**
    None
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
  --rasp_status
    optional    string    query    **Definition**
    Dynamic WTP status.
    **Constraints**
    N/A
    **Range**
    - **opened**: Dynamic WTP is enabled.
    - **closed**: Dynamic WTP is not enabled.
    
    **Default Value**
    None
  --wtp_status
    optional    string    query    **Definition**
    Specific web tamper protection status.
    **Constraints**
    N/A
    **Range**
    - **opened**: The protection is in progress.
    - **opening**: The function is being enabled.
    - **open_failed**: Protection failed.
    - **partial_protection**: Partially protected.
    - **protection_interruption**: Protection interrupted.
    
    **Default Value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWtpProtectHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWtpProtectHost --skeleton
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
    "asset_value": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "rasp_status": "value",
    "wtp_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWtpProtectHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].group_id
    string    **Definition**
    Policy group ID.
    **Range**
    Length: 36 to 64 characters
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].os_bit
    string    **Definition**
    OS bit version.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].protect_status
    string    **Definition**
    WTP status.
    **Range**
    - **opening**: The function is being enabled.
    - **opened**: The protection is in progress.
    - **closed**: not protected
    - **open_failed**: Protection failed.
    - **partial_protection**: Partially protected.
    - **protection_interruption**: Protection interrupted.
    - **protection_pause**: Protection paused.
  data_list.[N].charging_mode
    string    **Definition**
    Billing mode.
    **Range**
    - **packet_cycle**: yearly/monthly
    - **on_demand**: pay-per-use
  data_list.[N].resource_id
    string    **Definition**
    Resource ID.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].rasp_protect_status
    string    **Definition**
    Dynamic WTP status.
    **Range**
    - **opened**: Dynamic WTP is enabled.
    - **closed**: Dynamic WTP is not enabled.
  data_list.[N].anti_tampering_times
    integer    **Definition**
    Number of attacks blocked by static WTP in the last seven days.
    **Range**
    Minimum value: 0; maximum value: 2000000000
  data_list.[N].detect_tampering_times
    integer    **Definition**
    Number of attacks blocked by dynamic WTP in the last seven days.
    **Range**
    Minimum value: 0; maximum value: 2000000000
  data_list.[N].os_name
    string    **Definition**
    OS name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].os_version
    string    **Definition**
    OS version.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Constraints**
    N/A
    **Range**
      - **ACTIVE**
      - **SHUTOFF**
      - **BUILDING**
      - **ERROR**
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
      - **not_installed**
      - **online**
      - **offline**
  data_list.[N].protect_dir_num
    integer    **Definition**
    Number of protected directories.
    **Range**
    Minimum value: 0; maximum value: 50
  data_list.[N].abnormal_dir_list.[N]
    array<string>    **Definition**
    Protected directory.
    **Range**
    Length: 0 to 512 characters
  data_list.[N].abnormal_reason
    integer    **Definition**
    Protection failure cause. This parameter is returned only when there are protected directories whose protection status is "Protection failed".
    **Range**
    - **1**: The path of a protected directory does not exist.
    - **2**: The paths of multiple protected directories do not exist.
    - **7**: A protected directory is not protected.
    - **8**: Multiple protected directories are not protected.
    - **10**: A protected directory is a network file system.
    - **11**: Multiple protected directories are network file systems.
  data_list.[N].backup_host_id
    string    **Definition**
    ID of the remote backup server. This parameter is returned only if the remote backup function is enabled on a Linux server.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].interrupt_reason
    string    **Definition**
    Protection interruption cause. This parameter is returned only if the protection status is "Protection interrupted".
    **Range**
    Length: 0 to 256 characters
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "anti_tampering_times": 0,
      "asset_value": "important",
      "detect_tampering_times": 0,
      "group_name": "testGroup",
      "host_id": "000411f9-42a7-4acd-80e6-f7b9d3db895f",
      "host_name": "test",
      "host_status": "ACTIVE",
      "os_bit": "64",
      "os_name": "EulerOS",
      "os_type": "Linux",
      "os_version": "2.3",
      "private_ip": "192.168.0.70,fe80::f816:3eff:fed4:c4d7",
      "protect_dir_num": 10,
      "protect_status": "opened",
      "public_ip": "192.168.0.71",
      "rasp_protect_status": "opened"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
