# HandleAntiVirusResult

This API is used to handle virus scan results.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/antivirus/result/operate`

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
  --operate_type
    required    string    body    Handling method. Its value can be:
      - **mark_as_handled**: Mark as handled
      - **ignore**: Ignore
      - **add_to_alarm_whitelist**: Add to alarm whitelist
      - **manual_isolate_and_kill**: Isolate a file
      - **unhandle**: Cancel manual handling
      - **do_not_ignore**: Unignore
      - **remove_from_alarm_whitelist**: Remove from the alarm whitelist
      - **do_not_isolate_or_kill**: Cancel isolation of a file
  --event_white_rules.[N].agent_ids.[N]
    optional    array<string>    body    agentID
  --event_white_rules.[N].event_type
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
  --event_white_rules.[N].field_key
    optional    string    body    Whitelist fields. The options are as follows:
    - file_path
  --event_white_rules.[N].field_value
    optional    string    body    Whitelist field value
  --event_white_rules.[N].instance_ids.[N]
    optional    array<string>    body    Instance ID.
  --event_white_rules.[N].judge_type
    optional    string    body    Wildcard. The options are as follows:
    - equal
    - contain
  --event_white_rules.[N].scope
    optional    boolean    body    **Definition**
    Whether to select all servers.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    **Default Value**
    false
  --memo
    optional    string    body    **Definition**
    Remarks.
    **Range**
    The value can contain 0 to 512 characters.
  --operate_results.[N].agent_id
    optional    string    body    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --operate_results.[N].event_type
    optional    integer    body    **Definition**
    Event type ID corresponding to the virus scan and removal result.
    **Range**
    0 to 10. (**0** indicates a file virus event. **1** indicates a memory virus event. For more information, see the product error code or enumeration document.)
  --operate_results.[N].file_attr
    optional    string    body    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  --operate_results.[N].file_hash
    optional    string    body    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_results.[N].file_path
    optional    string    body    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_results.[N].occur_time
    optional    integer    body    **Definition**
    Occurrence time, accurate to milliseconds
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  --operate_results.[N].result_id
    optional    string    body    Virus scan and removal result ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS HandleAntiVirusResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS HandleAntiVirusResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_white_rules": [
      {
        "agent_ids": [
          {}
        ],
        "event_type": 1001,
        "field_key": "string",
        "field_value": "string",
        "instance_ids": [
          {}
        ],
        "judge_type": "string",
        "scope": true
      }
    ],
    "memo": "memo",
    "operate_results": [
      {
        "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
        "event_type": 1001,
        "file_attr": "33261",
        "file_hash": "4845dbb7c2e3e064d88d844cd23883703b02c31dbc7be8cfee84e291eca5cb7e",
        "file_path": "/root",
        "occur_time": 1615564800000,
        "result_id": "0009bae0-8700-11eb-bb3f-fa163e01e338"
      }
    ],
    "operate_type": "ignore"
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
hcloud HSS HandleAntiVirusResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
