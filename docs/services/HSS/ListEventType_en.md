# ListEventType

This API is used to query event type statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/event-type`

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
  --category
    required    string    query    **Definition**
    Event type.
    **Constraints**
    N/A
    **Range**
    - **host**: server security event
    - **container**: container security event
    - **serverless**: serverless security event
    **Default Value**
    N/A
  --asset_value
    optional    string    query    Asset importance. The options are as follows:
      - important
      - common
      - test
  --att_ck
    optional    string    query    ATT&CK attack stage, including:
      - Reconnaissance:
      - Initial Access:
      - Execution:
      - Persistence:
      - Privilege Escalation:
      - Defense Evasion: defense bypass
      - Credential Access:
      - Command and Control:
      - Impact: Damage is affected.
  --attack_tag
    optional    string    query    Attack tag. Its value can be:
      - attack_success
      - attack_attempt
      - attack_blocked
      - abnormal_behavior
      - collapsible_host
      - system_vulnerability
  --begin_time
    optional    integer    query    **Definition**
    Start time, which is a 13-digit timestamp.
    **Constraints**
    The value must be earlier than or equal to **end_time**. If **end_time** is not specified, the current time is used as the query time by default.
    **Range**
    The value ranges from 0 to 9223372036854775807 (UTC time, starting from 1970-01-01 00:00:00).
    **Default Value**
    N/A
  --container_name
    optional    string    query    Container instance name
  --end_time
    optional    integer    query    **Definition**
    End time, which is a 13-digit timestamp.
    **Constraints**
    The value must be greater than or equal to **begin_time**. If **begin_time** is not specified, the query starts from timestamp 0.
    **Range**
    The value ranges from 0 to 9223372036854775807 (UTC time, starting from 1970-01-01 00:00:00).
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
  --event_name
    optional    string    query    Alarm name
  --handle_status
    optional    string    query    Status. Its value can be:
      - unhandled
      - handled
  --host_id
    optional    string    query    Server ID
  --host_name
    optional    string    query    Server name
  --last_days
    optional    integer    query    Number of days to be queried. This parameter is mutually exclusive with **begin_time** and **end_time**.
  --private_ip
    optional    string    query    Server private IP address
  --public_ip
    optional    string    query    Server public IP address
  --severity
    optional    string    query    Threat level. Its value can be:
      - Security
      - Low
      - Medium
      - High
      - Critical
  --severity_list
    optional    array<string>    query    Threat level. Its value can be:
      - Security
      - Low
      - Medium
      - High
      - Critical
  --tag_list
    optional    array<string>    query    Event tag list, for example, ["hot event"].
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListEventType --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListEventType --skeleton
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
    "att_ck": "value",
    "attack_tag": "value",
    "begin_time": 1,
    "category": "value",
    "container_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "event_name": "value",
    "handle_status": "value",
    "host_id": "value",
    "host_name": "value",
    "last_days": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severity": "value",
    "severity_list": [
      "value1"
    ],
    "tag_list": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListEventType --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].event_type_name
    string    Category names.
      - **malicious_software**: malware
      - **exploit_attack**: vulnerability exploit
      - **system_abnormal_behavior**: abnormal system behavior
      - **user_abnormal_behavior**: abnormal user behavior
      - **network_abnormal_access**: abnormal network access
      - **resource_recon**: resource reconnaissance
      - **risk_audit**: risk audit
      - **information_destroy**: information damage
      - **denial_of_service**: denial of service (DoS)
      - **advanced_threat**: advanced threat
      - **extend**: Other types that are not listed are displayed in the outer layer.
  data_list.[N].event_type_num
    integer    Total number of event categories.
  data_list.[N].event_type_list.[N].event_type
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
  data_list.[N].event_type_list.[N].event_num
    integer    Number of events
  data_list.[N].event_type_list.[N].status
    string    Status. The options are as follows:
      - locked
      - unlocked
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "event_type_list": [
        {
          "event_num": 1,
          "event_type": 1001,
          "status": "unlocked"
        }
      ],
      "event_type_name": "malicious_software",
      "event_type_num": 1
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
