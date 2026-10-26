# ListAntiVirusResult

This API is used to query the virus scan result list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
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
  --file_hash
    optional    string    query    **Definition**
    File hash. The current value is **sha256**.
    **Constraints**
    The value must be a valid SHA-256 hash value.
    **Range**
    The value contains 64 characters.
    **Default Value**
    N/A
  --file_hash_list
    optional    array<string>    query    Hash list
  --file_path
    optional    string    query    File path.
  --handle_status
    optional    string    query    **Definition**
    Handling Status
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **unhandled**
      - **handled**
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
  --id_list
    optional    array<string>    query    ID list.
  --malware_name
    optional    string    query    Virus name.
  --manual_isolate
    optional    boolean    query    **Definition**
    Whether the manual isolation button is used.
    **Constraints**
    N/A
    **Range**
    **true** (manual isolation is used) or **false** (manual isolation is not used)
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
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
  --severities
    optional    string    query    Threat level. The options are as follows:
      - Low
      - Medium
      - High
      - Critical
  --severity_list
    optional    array<string>    query    **Definition**
    Risk level. It has been deprecated.
    **Constraints**
    N/A
    **Range**
    Threat level. The options are as follows:
      - **Low**
      - **Medium**
      - **High**
      - **Critical**
    **Default Value**
    N/A
  --task_name
    optional    string    query    **Definition**
    Task
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAntiVirusResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAntiVirusResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "enterprise_project_id": "value",
    "file_hash": "value",
    "file_hash_list": [
      "value1"
    ],
    "file_path": "value",
    "handle_status": "value",
    "host_name": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "malware_name": "value",
    "manual_isolate": true,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severities": "value",
    "severity_list": [
      "value1"
    ],
    "task_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAntiVirusResult --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].result_id
    string    Virus scan and removal result ID
  data_list.[N].malware_type
    string    **Definition**
    Virus Type
    **Range**
    **Trojan**, **Virus**, **Worm**, etc.
  data_list.[N].malware_name
    string    **Definition**
    Virus Name
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    Its value can be:
      - **Low**
      - **Medium**
      - **High**
      - **Critical**
  data_list.[N].task_id
    string    **Definition**
    Task ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].task_name
    string    **Definition**
    Task
    **Range**
    Each tag value can contain a maximum of 255 Unicode characters.
  data_list.[N].file_info.file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info.file_hash
    string    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info.file_size
    integer    **Definition**
    File size.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  data_list.[N].file_info.file_owner
    string    **Definition**
    File attribute
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].file_info.file_attr
    string    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info.file_ctime
    integer    File creation time.
  data_list.[N].file_info.file_mtime
    integer    **Definition**
    File update time
    **Range**
    Non-negative long integer. The time format is a digit timestamp (UTC time, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].resource_info.host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].resource_info.private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].resource_info.public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].resource_info.os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].resource_info.host_status
    string    **Definition**
    Server Status
    **Range**
    The options are as follows:
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
      - **BUILDING**: creating
      - **ERROR**: faulty
  data_list.[N].resource_info.agent_status
    string    **Definition**
    Agent status.
    **Range**
    The options are as follows:
      - **installed**
      - **not_installed**
      - **online**
      - **offline**
      - **install_failed**
      - **installing**
  data_list.[N].resource_info.protect_status
    string    **Definition**
    Protection status
    **Range**
    The options are as follows:
    - **closed**: not protected
    - **opened**: protected
  data_list.[N].resource_info.asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].resource_info.os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].resource_info.os_version
    string    **Definition**
    OS Version
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].event_type
    integer    **Definition**
    Event type ID corresponding to the virus scan and removal result.
    **Range**
    0 to 10. (**0** indicates a file virus event. **1** indicates a memory virus event. For more information, see the product error code or enumeration document.)
  data_list.[N].occur_time
    integer    **Definition**
    Occurrence time, accurate to milliseconds
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].handle_status
    string    **Definition**
    Handling status.
    **Range**
    - **unhandled**
    - **handled**
  data_list.[N].handle_method
    string    **Definition**
    Handling Method
    **Range**
    Its value can be:
      - **mark_as_handled**: Mark as handled
      - **ignore**: Ignore
      - **add_to_alarm_whitelist**: Add to alarm whitelist
      - **isolate_and_kill**: Isolate a file
      - **unhandle**: Cancel manual handling
      - **do_not_ignore**: Unignore
      - **remove_from_alarm_whitelist**: Remove from the alarm whitelist
      - **do_not_isolate_or_kill**: Cancel isolation of a file
  data_list.[N].memo
    string    **Definition**
    Remarks.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].operate_accept_list.[N]
    array<string>    **Definition**
    Handling method.
    **Range**
    - **mark_as_handled**: Mark as handled
    - **ignore**: Ignore
    - **add_to_alarm_whitelist**: Add to alarm whitelist
    - **add_to_login_whitelist**: Add to login whitelist
    - **isolate_and_kill**: Isolate and kill
    - **unhandle**: Cancel manual handling
    - **do_not_ignore**: Unignore
    - **remove_from_alarm_whitelist**: Remove from the alarm whitelist
    - **remove_from_login_whitelist**: Remove from the login whitelist
    - **do_not_isolate_or_kill**: Cancel isolation and killing
  data_list.[N].operate_detail_list.[N].keyword
    string    **Definition**
    Alarm event keyword, which is used only for the alarm whitelist.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].operate_detail_list.[N].hash
    string    **Definition**
    Alarm event hash, which is used only for the alarm whitelist.
    **Range**
    The value contains 64 characters (SHA-256 hash).
  data_list.[N].isolate_tag
    string    **Definition**
    Flag of automatic isolation and killing.
    **Range**
    The value is a string of 1 to 16 characters. The enumerated values are **auto_isolate** (automatic isolation), **manual** (manual operation), and **none** (not isolated).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "event_type": 1,
      "file_info": {
        "file_attr": "-rw-r--r--",
        "file_ctime": 1737465650731,
        "file_hash": "a87****80203c5466b66363ea4d5****5400f2d3e30448d6930ab722b5",
        "file_mtime": 1737465650731,
        "file_owner": "root",
        "file_path": "/root/Malware_Samples/IRC-Robot/a87b13391818*****5466b66363ea4d*******f2d3e30448d6930ab722b5",
        "file_size": 5028448
      },
      "handle_status": "unhandled",
      "malware_name": "Linux.Trojan.Ircbot",
      "malware_type": "Trojan",
      "occur_time": 1737465650731,
      "operate_accept_list": [
        "mark_as_handled",
        "ignore",
        "add_to_alarm_whitelist",
        "manual_isolate_and_kill"
      ],
      "operate_detail_list": [
        {
          "hash": "a87b1339181880203c5466b66363ea4d54*****d3e30448d6930ab722b5",
          "keyword": "a87b1339181880203c5******95400f2d3e30448d6930ab722b5"
        }
      ],
      "resource_info": {
        "agent_id": "50a1154572*****f934415cdd6817af90a905c5****951a2265003df8e9",
        "agent_status": "online",
        "asset_value": "common",
        "host_id": "b4****be-4c28-4bf3-8070-fde***c6689",
        "host_name": "h00657476-linux",
        "host_status": "ACTIVE",
        "os_name": "HCE OS",
        "os_type": "Linux",
        "os_version": "2.0",
        "private_ip": "192.168.0.**",
        "protect_status": "opened",
        "public_ip": "100.93.10.***"
      },
      "result_id": "f989**25-b3a4-4d88-b05a-cc***cd1205",
      "severity": "High",
      "task_id": "cc****7a-bf3c-4b6a-9f77-32857****5504",
      "task_name": "Custom Scan-20250121211946"
    }
  ],
  "total_num": 3849
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
