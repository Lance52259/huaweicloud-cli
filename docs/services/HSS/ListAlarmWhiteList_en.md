# ListAlarmWhiteList

This API is used to query the alarm whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/white-list/alarm`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --event_type
    optional    integer    query    Event type. Its value can be:
      - **1001**: common malware
      - **1002**: virus
      - **1003**: worm
      - **1004**: Trojan
      - **1005**: botnet
      - **1006**: backdoor
      - **1010**: rootkit
      - **1011**: ransomware
      - **1012**: hacker tool
      - **1015**: web shell
      - **1016**: mining
      - **1017**: reverse shell
      - **2001**: common vulnerability exploit
      - **2012**: remote code execution
      - **2047**: Redis vulnerability exploit
      - **2048**: Hadoop vulnerability exploit
      - **2049**: MySQL vulnerability exploit
      - **3002**: file privilege escalation
      - **3003**: process privilege escalation
      - **3004**: critical file change
      - **3005**: file/directory change
      - **3007**: abnormal process behavior
      - **3015**: high-risk command execution
      - **3018**: abnormal shell
      - **3027**: suspicious crontab task
      - **3029**: system protection disabled
      - **3030**: backup deletion
      - **3031**: suspicious registry operations
      - **3036**: container image blocking
      - **4002**: brute-force attack
      - **4004**: abnormal login
      - **4006**: invalid accounts
      - **4014**: account added
      - **4020**: password theft
      - **6002**: port scan
      - **6003**: server scan
      - **13001**: Kubernetes event deletion
      - **13002**: abnormal pod behavior
      - **13003**: user information enumeration
      - **13004**: cluster role binding
  --hash
    optional    string    query    Hash value of the event whitelist description (SHA256 algorithm)
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAlarmWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAlarmWhiteList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "event_type": 1,
    "hash": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAlarmWhiteList --cli-profile=profileName --cli-jsonInput=request.json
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
  remain_num
    integer    Number of whitelists that can be added
  limit_num
    integer    Maximum number of whitelists
  event_type_list.[N]
    array<integer>    Types of events that can be filtered
  data_list.[N].enterprise_project_name
    string    Enterprise project name
  data_list.[N].hash
    string    **Definition**
    Hash value of the event whitelist description (SHA256 algorithm).
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].description
    string    **Definition**
    Description.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].event_type
    integer    **Definition**
    Event type.
    **Range**
      - **1001**: common malware
      - **1002**: virus
      - **1003**: worm
      - **1004**: Trojan
      - **1005**: botnet
      - **1006**: backdoor
      - **1010**: rootkit
      - **1011**: ransomware
      - **1012**: hacker tool
      - **1015**: web shell
      - **1016**: mining
      - **1017**: reverse shell
      - **2001**: common vulnerability exploit
      - **2012**: remote code execution
      - **2047**: Redis vulnerability exploit
      - **2048**: Hadoop vulnerability exploit
      - **2049**: MySQL vulnerability exploit
      - **3002**: file privilege escalation
      - **3003**: process privilege escalation
      - **3004**: critical file change
      - **3005**: file/directory change
      - **3007**: abnormal process behavior
      - **3015**: high-risk command execution
      - **3018**: abnormal shell
      - **3027**: suspicious crontab task
      - **3029**: system protection disabled
      - **3030**: backup deletion
      - **3031**: suspicious registry operations
      - **3036**: container image blocking
      - **4002**: brute-force attack
      - **4004**: abnormal login
      - **4006**: invalid accounts
      - **4014**: account added
      - **4020**: password theft
      - **6002**: port scan
      - **6003**: server scan
      - **13001**: Kubernetes event deletion
      - **13002**: abnormal pod behavior
      - **13003**: user information enumeration
      - **13004**: cluster role binding
  data_list.[N].white_field
    string    Whitelist fields. The options are as follows:
    - "file/process hash" # process/file hash
    - "file_path"
    - "process_path"
    - "login_ip" # login IP address
    - "reg_key" # registry key
    - "process_cmdline" # process command line
    - "username"
  data_list.[N].field_value
    string    Whitelist fields value
  data_list.[N].judge_type
    string    Wildcard. The options are as follows:
    - "equal"
    - "contain"
  data_list.[N].update_time
    integer    Time when the event whitelist is updated, in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "description": "/opt/cloud/3rdComponent/install/jre-8u201/bin/java",
      "enterprise_project_name": "All projects",
      "event_type": 1001,
      "field_value": "abcd12345612311112212323",
      "hash": "9ab079e5398cba3a368ccffbd478f54c5ec3edadf6284ec049a73c36419f1178",
      "judge_type": "contain",
      "update_time": 1665715677307,
      "white_field": "file_path"
    }
  ],
  "event_type_list": [
    1001
  ],
  "limit_num": 10000,
  "remain_num": 9978,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
