# RemoveAlarmWhiteList

This API is used to delete an alarm whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/event/white-list/alarm`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --data_list.[N].delete_white_rule
    optional    boolean    body    **Definition**
    Whether to delete the alarm whitelist rule (used only when the whitelist to be deleted is of the rule type).
    **Constraints**
    N/A
    **Range**
    - **true**: Delete the alarm whitelist rule.
    - **false**: Do not delete the alarm whitelist rule.
    
    **Default Value**
    N/A
  --data_list.[N].description
    optional    string    body    **Definition**
    Description.
    **Constraints**
    N/A
    **Range**
    You can enter 0 to 64 characters.
    **Default Value**
    N/A
  --data_list.[N].event_type
    optional    integer    body    **Definition**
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
  --data_list.[N].field_value
    optional    string    body    **Definition**
    Whitelist field value.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
    **Default Value**
    N/A
  --data_list.[N].file_hash
    optional    string    body    **Definition**
    File hash.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
    **Default Value**
    N/A
  --data_list.[N].file_path
    optional    string    body    **Definition**
    File path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
    **Default Value**
    N/A
  --data_list.[N].hash
    optional    string    body    **Definition**
    Hash value of the event whitelist description (SHA256 algorithm).
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --data_list.[N].judge_type
    optional    string    body    **Definition**
    Wildcard.
    **Constraints**
    N/A
    **Range**
      - **equal**
      - **not_equal**
      - **contain**
      - **not_contain**
    
    **Default Value**
    N/A
  --data_list.[N].white_field
    optional    string    body    **Definition**
    Whitelist field.
    **Constraints**
    N/A
    **Range**
    - **file_path**: file path
    - **process_path**: process path
    - **login_ip**: login IP address
    - **reg_key**: registry key
    - **process_cmdline**: process command line
    - **username**: username
    
    **Default Value**
    N/A
  --delete_all
    optional    boolean    body    **Definition**
    Whether to delete all whitelist records.
    1. To delete all whitelist items, this parameter is mandatory. To delete all the whitelist items of a specific type, specify the **event_type** parameter as well.
    2. To delete specific whitelist items, specify **data_list**.
    **Constraints**
    N/A
    **Range**
    - **true**: Delete all whitelist records.
    - false: Do not delete all whitelist records.
    
    **Default Value**
    false
  --event_type
    optional    integer    body    **Definition**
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
  --restore_alarm
    optional    boolean    body    **Definition**
    Whether to restore alarms.
    **Constraints**
    N/A
    **Range**
    - **true**: Restore alarms.
    - **false**: Do not restore alarms.
    
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS RemoveAlarmWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS RemoveAlarmWhiteList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_list": [
      {
        "delete_white_rule": true,
        "description": "description",
        "event_type": 1001,
        "field_value": "string",
        "file_hash": "string",
        "file_path": "string",
        "hash": "81b6d5aeb96da420338fa42552db3c4f114673672de66fed6ff8d38de9cc866f",
        "judge_type": "string",
        "white_field": "string"
      }
    ],
    "delete_all": false,
    "event_type": 1001,
    "restore_alarm": false
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS RemoveAlarmWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
