# ShowEventAttackTag

This API is used to query attack identifier distribution statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/attack-tag`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --category
    required    string    query    **Definition**
    Event type.
    **Constraints**
    Mandatory
    **Range**
    - **host**: server security event
    - **container**: container security event
    - **serverless**: serverless security event
    **Default Value**
    N/A
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
    **Default Value**
    N/A
  --att_ck
    optional    string    query    **Definition**
    ATT&CK phase.
    **Constraints**
    N/A
    **Range**
    
    - **Reconnaissance**: reconnaissance
    - Initial **Access**: initial access
    - **Execution**: execution
    - **Persistence**: persistence
    - Privilege **Escalation**: privilege escalation
    - Defense **Evasion**: defense bypass
    - Credential **Access**: credential access
    - Command and **Control**: command and control
    - **Impact**: impact
    **Default Value**
    N/A
  --attack_tag
    optional    string    query    **Definition**
    Attack tag.
    **Constraints**
    N/A
    **Range**
    - **attack_success**: The attack is successful.
    - **attack_attempt**: attack attempt
    - **attack_blocked**: The attack is blocked.
    - **abnormal_behavior**: abnormal behavior
    - **collapsible_host**: The server is compromised.
    - **system_vulnerability**: system vulnerability
    **Default Value**
    N/A
  --container_name
    optional    string    query    **Definition**
    Container instance name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 512 characters
    
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml). To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    **0**: default enterprise project.
  --event_name
    optional    string    query    **Definition**
    Alarm name
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --event_type
    optional    integer    query    **Definition**
    Event type.
    **Constraints**
    N/A
    **Range**
    
    - **1001**: common malware
    - **1002**: virus
    - **1003**: worm
    - **1004**: Trojan
    - **1005**: Botnet
    - **1006**: backdoor
    - **1010**: Rootkit
    - **1011**: Ransomware
    - **1012**: hacker tool
    - **1015**: Webshell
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
    - **3026**: crontab privilege escalation
    - **3027**: crontab suspicious task
    - **3029**: system protection disabled
    - **3030**: backup deletion
    - **3031**: abnormal registry operation
    - **3036**: container image blocking
    - **4002**: brute-force attack
    - **4004**: abnormal login
    - **4006**: invalid system account
    - **4014**: account added
    - **4020**: password theft
    - **6002**: port scan
    - **6003**: server scan
    - **13001**: Kubernetes event deletion
    - **13002**: abnormal pod behavior
    - **13003**: user information enumeration
    - **13004**: cluster role binding
    **Default Value**
    N/A
  --handle_status
    optional    string    query    **Definition**
    Handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**: unhandled
    - **handled**: handled
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --last_days
    optional    integer    query    **Definition**
    Number of days to be queried. This parameter is manually exclusive with **begin_time** and **end_time**.
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; maximum value: 30
    
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --severity
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **Security**: security
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
    - **Critical**: critical
    **Default Value**
    N/A
  --severity_list
    optional    array<string>    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    
    - **Security**: security
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
    - **Critical**: critical
    **Default Value**
    N/A
  --tag_list
    optional    array<string>    query    Event tag list, for example, ["hot event"].
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowEventAttackTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowEventAttackTag --skeleton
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
    "category": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "event_name": "value",
    "event_type": 1,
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
hcloud HSS ShowEventAttackTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attack_success_num
    integer    **Definition**
    Number of successful attacks
    **Range**
    Minimum value: 0; maximum value: 2147483647
  attack_attempt_num
    integer    **Definition**
    Number of attack attempts
    **Range**
    Minimum value: 0; maximum value: 2147483647
  attack_blocked_num
    integer    **Definition**
    Number of blocked attacks
    **Range**
    Minimum value: 0; maximum value: 2147483647
  abnormal_behavior_num
    integer    **Definition**
    Number of attacks in the abnormal behavior phase
    **Range**
    Minimum value: 0; maximum value: 2147483647
  collapsible_host_num
    integer    **Definition**
    Number of attacks in the server compromise phase
    **Range**
    Minimum value: 0; maximum value: 2147483647
  system_vulnerability_num
    integer    **Definition**
    Number of attacks in the system vulnerability phase
    **Range**
    Minimum value: 0; maximum value: 2147483647
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_behavior_num": 10,
  "attack_attempt_num": 10,
  "attack_blocked_num": 10,
  "attack_success_num": 10,
  "collapsible_host_num": 10,
  "system_vulnerability_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
