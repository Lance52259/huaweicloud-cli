# ListAntivirusHandleHistory

This API is used to query the list of historical virus scan records.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/handle-history`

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
  --event_type
    optional    integer    query    **Definition**
    Event type
    **Constraints**
    N/A
    **Range**
    **0** (virus scan) or **1** (malicious file handling)
    **Default Value**
    N/A
  --file_path
    optional    string    query    **Definition**
    File path.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 512 characters.
    **Default Value**
    N/A
  --handle_method
    optional    string    query    **Definition**
    Handling method.
    **Constraints**
    N/A
    **Range**
    Handling method. Its value can be:
      - **mark_as_handled**: Mark as handled
      - **ignore**: Ignore
    - **add_to_alarm_whitelist**: Add to the alarm whitelist
    - **manual_isolate_and_kill**: manual isolation and killing
      - **auto_isolate_and_kill**: automatic isolation and killing
      - **unhandle**: Cancel manual handling
      - **do_not_ignore**: Unignore
    - **remove_from_alarm_whitelist**: Delete from the alarm whitelist
      - **do_not_isolate_or_kill**: Cancel isolation of a file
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
  --malware_name
    optional    string    query    **Definition**
    Virus name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
  --sort_dir
    optional    string    query    **Definition**
    Sorting order.
    **Constraints**
    N/A
    **Range**
    - **asc**: ascending
      - **desc**: descending
    
    **Default Value**
    Sort in ascending order.
  --sort_key
    optional    string    query    **Definition**
    Sorting field.
    **Constraints**
    N/A
    **Range**
    - **handle_time**: handling time
    **Default Value**
    N/A
  --user_name
    optional    string    query    **Definition**
    Username
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAntivirusHandleHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAntivirusHandleHistory --skeleton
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
    "event_type": 1,
    "file_path": "value",
    "handle_method": "value",
    "host_name": "value",
    "limit": 1,
    "malware_name": "value",
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severities": "value",
    "severity_list": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAntivirusHandleHistory --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Threat level. The options are as follows:
    - **Security**
      - **Low**
      - **Medium**
      - **High**
    - **Critical**
  data_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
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
  data_list.[N].notes
    string    **Definition**
    Remarks.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].handle_time
    integer    **Definition**
    Handling Time
    **Range**
    Non-negative long integer. The time format is a digit timestamp (UTC time, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].user_name
    string    **Definition**
    Username
    **Range**
    The value can contain 1 to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "file_path": "/root/Malware_Samples/IRC-Robot/c77ba47e",
      "handle_method": "mark_as_handled",
      "handle_status": "handled",
      "handle_time": 1736925153481,
      "host_name": "111",
      "malware_name": "Linux.Trojan.Ircbot",
      "malware_type": "Trojan",
      "notes": "One file has been handled.",
      "occur_time": 1736923907117,
      "private_ip": "192.168.0.93",
      "public_ip": "100.93.10.247",
      "result_id": "d8980c20-fd83-418a-a9c1-1abe9044ee3a",
      "severity": "High",
      "user_name": "1111"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
