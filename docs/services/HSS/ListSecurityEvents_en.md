# ListSecurityEvents

This API is used to query security alarm events.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/events`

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
    The value can contain 0 to 128 characters.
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
  --att_ck
    optional    string    query    **Definition**
    ATT&CK phase.
    **Constraints**
    N/A
    **Range**
    - **Reconnaissance**
    - **Initial Access**
    - **Execution**
    - **Persistence**
    - **Privilege Escalation**
    - **Defense Evasion**
    - **Credential Access**
    - **Command and Control**
    - **Impact**
    
    **Default Value**
    N/A
  --attack_tag
    optional    string    query    **Definition**
    Attack tag.
    **Constraints**
    N/A
    **Range**
    - **attack_success**: successful attack
    - **attack_attempt**: attack attempt
    - **attack_blocked**: attack blocked
    - **abnormal_behavior**: abnormal behavior
    - **collapsible_host**: server compromised
    - **system_vulnerability**: system vulnerability
    
    **Default Value**
    N/A
  --auto_block
    optional    boolean    query    **Definition**
    Whether to automatically block alarms.
    **Constraints**
    N/A
    **Range**
    - **true**: Automatically block alarms.
    - **false**: Do not automatically block alarms.
    **Default Value**
    N/A
  --begin_time
    optional    string    query    **Definition**
    Start time of the custom query.
    **Constraints**
    N/A
    **Range**
    The value contains 13 characters.
    **Default Value**
    N/A
  --container_name
    optional    string    query    **Definition**
    Container instance name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  --end_time
    optional    string    query    **Definition**
    End time of the custom query.
    **Constraints**
    N/A
    **Range**
    The value contains 13 characters.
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
  --event_class_ids
    optional    array<string>    query    **Definition**
    Event ID.
    **Constraints**
    N/A
    **Range**
    - **container_1001**: container namespace
    - **container_1002**: container open port
    - **container_1003**: container security option
    - **container_1004**: container mount directory
    - **containerescape_0001**: high-risk system call
    - **containerescape_0002**: shocker attack
    - **containerescape_0003**: Dirty Cow attack
    - **containerescape_0004**: container file escape
    - **dockerfile_001**: modification of user-defined protected container file
    - **dockerfile_002**: modification of executable files in the container file system
    - **dockerproc_001**: abnormal container process
    - **fileprotect_0001**: file privilege escalation
    - **fileprotect_0002**: critical file change
    - **fileprotect_0003**: critical file path change
    - **fileprotect_0004**: file/directory change
    - **av_1002**: virus
    - **av_1003**: worm
    - **av_1004**: Trojan
    - **av_1005**: botnet
    - **av_1006**: backdoor
    - **av_1007**: spyware
    - **av_1008**: adware
    - **av_1009**: phishing
    - **av_1010**: rootkit
    - **av_1011**: ransomware
    - **av_1012**: hacker tool
    - **av_1013**: grayware
    - **av_1015**: web shell
    - **av_1016**: mining software
    - **login_0001**: brute-force attack attempt
    - **login_0002**: successful brute-force attack
    - **login_1001**: successful login
    - **login_1002**: remote login
    - **login_1003**: weak password
    - **malware_0001**: shell change event
    - **malware_0002**: reverse shell event
    - **malware_1001**: malicious program
    - **procdet_0001**: abnormal process behavior
    - **procdet_0002**: process privilege escalation
    - **crontab_0001**: crontab script privilege escalation
    - **crontab_0002**: malicious path privilege escalation
    - **procreport_0001**: risky command
    - **user_1001**: account change
    - **user_1002**: risky account
    - **vmescape_0001**: VM sensitive command execution
    - **vmescape_0002**: access from virtualization process to sensitive file
    - **vmescape_0003**: abnormal VM port access
    - **webshell_0001**: web shell
    - **network_1001**: mining
    - **network_1002**: servers exploited to launch DDoS attacks
    - **network_1003**: malicious scan
    - **network_1004**: attack in sensitive areas
    - **ransomware_0001**: ransomware attack
    - **ransomware_0002**: ransomware attack
    - **ransomware_0003**: ransomware attack
    - **fileless_0001**: process injection
    - **fileless_0002**: dynamic library injection
    - **fileless_0003**: critical configuration change
    - **fileless_0004**: environment variable change
    - **fileless_0005**: memory file process
    - **fileless_0006**: VDSO hijacking
    - **crontab_1001**: suspicious crontab task
    - **vul_exploit_0001**: Redis vulnerability exploit
    - **vul_exploit_0002**: Hadoop vulnerability exploit
    - **vul_exploit_0003**: MySQL vulnerability exploit
    - **rootkit_0001**: suspicious rootkit file
    - **rootkit_0002**: suspicious kernel module
    - **RASP_0004**: web shell upload
    - **RASP_0018**: fileless web shell
    - **blockexec_001**: known ransomware attack
    - **hips_0001**: Windows Defender disabled
    - **hips_0002**: suspicious hacker tool
    - **hips_0003**: suspicious ransomware encryption behavior
    - **hips_0004**: hidden account creation
    - **hips_0005**: user password and credential reading
    - **hips_0006**: suspicious SAM file export
    - **hips_0007**: suspicious shadow copy deletion
    - **hips_0008**: backup file deletion
    - **hips_0009**: registry operation probably performed by ransomware
    - **hips_0010**: suspicious abnormal process
    - **hips_0011**: suspicious scan
    - **hips_0012**: suspicious ransomware script execution
    - **hips_0013**: suspicious mining command execution
    - **hips_0014**: suspicious Windows security center disabling
    - **hips_0015**: suspicious firewall disabling
    - **hips_0016**: suspicious disabling of system automatic recovery
    - **hips_0017**: executable file creation in Office
    - **hips_0018**: abnormal file creation with macros in Office
    - **hips_0019**: suspicious registry operation
    - **hips_0020**: Confluence remote code execution
    - **hips_0021**: MSDT remote code execution
    - **portscan_0001**: common port scan
    - **portscan_0002**: secret port scan
    - **k8s_1001**: Kubernetes event deletion
    - **k8s_1002**: privileged pod creation
    - **k8s_1003**: interactive shell used in pod
    - **k8s_1004**: pod created with sensitive directory
    - **k8s_1005**: pod created with server network
    - **k8s_1006**: pod created with host PID space
    - **k8s_1007**: authentication failure when common pods access API server
    - **k8s_1008**: API server access from common pod using cURL
    - **k8s_1009**: exec in system management space
    - **k8s_1010**: pod created in management space
    - **k8s_1011**: static pod creation
    - **k8s_1012**: DaemonSet creation
    - **k8s_1013**: scheduled cluster task creation
    - **k8s_1014**: operation on secrets
    - **k8s_1015**: allowed operation enumeration
    - **k8s_1016**: high privilege RoleBinding or ClusterRoleBinding
    - **k8s_1017**: ServiceAccount creation
    - **k8s_1018**: Cronjob creation
    - **k8s_1019**: interactive shell used for exec in pods
    - **k8s_1020**: unauthorized access to API server
    - **k8s_1021**: access to API server with curl
    - **k8s_1022**: Ingress vulnerability
    - **k8s_1023**: man-in-the-middle (MITM) attack
    - **k8s_1024**: worm, mining, or Trojan
    - **k8s_1025**: K8s event deletion
    - **k8s_1026**: SelfSubjectRulesReview
    - **imgblock_0001**: image blocking based on whitelist
    - **imgblock_0002**: image blocking based on blacklist
    - **imgblock_0003**: image tag blocking based on whitelist
    - **imgblock_0004**: image tag blocking based on blacklist
    - **imgblock_0005**: container creation blocked based on whitelist
    - **imgblock_0006**: container creation blocked based on blacklist
    - **imgblock_0007**: container mount proc
    - **imgblock_0008**: container seccomp unconfined
    - **imgblock_0009**: container privilege blocking
    - **imgblock_0010**: container capabilities blocking
    
    **Default Value**
    N/A
  --event_name
    optional    string    query    **Definition**
    Alarm name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --event_types
    optional    array<integer>    query    **Definition**
    Event type.
    **Constraints**
    N/A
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
    - 3026: crontab privilege escalation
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
    
    **Default Value**
    N/A
  --handle_status
    optional    string    query    **Definition**
    Handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **handled**
    
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --last_days
    optional    integer    query    **Definition**
    Number of days to be queried. This parameter is manually exclusive with **begin_time** and **end_time**.
    **Constraints**
    N/A
    **Range**
    The value range is 1 to 30.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    The value range is 10 to 1,000.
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
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --severity
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
    - **Critical**
    
    **Default Value**
    N/A
  --severity_list
    optional    array<string>    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
    - **Critical**
    
    **Default Value**
    N/A
  --tag_list
    optional    array<string>    query    Event tag list, for example, ["hot event"].
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListSecurityEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListSecurityEvents --skeleton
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
    "auto_block": true,
    "begin_time": "value",
    "category": "value",
    "container_name": "value",
    "end_time": "value",
    "enterprise_project_id": "value",
    "event_class_ids": [
      "value1"
    ],
    "event_name": "value",
    "event_types": [
      "value1"
    ],
    "handle_status": "value",
    "host_id": "value",
    "host_name": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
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
hcloud HSS ListSecurityEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of alarm events.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].event_id
    string    **Definition**
    Event ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].event_class_id
    string    **Definition**
    Event Category
    **Range**
      - **container_1001**: container namespace
      - **container_1002**: container open port
      - **container_1003**: container security option
      - **container_1004**: container mount directory
      - **containerescape_0001**: high-risk system call
      - **containerescape_0002**: shocker attack
      - **containerescape_0003**: Dirty Cow attack
      - **containerescape_0004**: container file escape
      - **dockerfile_001**: modification of user-defined protected container file
      - **dockerfile_002**: modification of executable files in the container file system
      - **dockerproc_001**: abnormal container process
      - **fileprotect_0001**: file privilege escalation
      - **fileprotect_0002**: critical file change
      - **fileprotect_0003**: critical file path change
      - **fileprotect_0004**: file/directory change
      - **av_1002**: virus
      - **av_1003**: worm
      - **av_1004**: Trojan
      - **av_1005**: botnet
      - **av_1006**: backdoor
      - **av_1007**: spyware
      - **av_1008**: adware
      - **av_1009**: phishing
      - **av_1010**: rootkit
      - **av_1011**: ransomware
      - **av_1012**: hacker tool
      - **av_1013**: grayware
      - **av_1015**: web shell
      - **av_1016**: mining software
      - **login_0001**: brute-force attack attempt
      - **login_0002**: successful brute-force attack
      - **login_1001**: successful login
      - **login_1002**: remote login
      - **login_1003**: weak password
      - **malware_0001**: shell change event
      - **malware_0002**: reverse shell event
      - **malware_1001**: malicious program
      - **procdet_0001**: abnormal process behavior
      - **procdet_0002**: process privilege escalation
      - **procreport_0001**: risky command
      - **user_1001**: account change
      - **user_1002**: risky account
      - **vmescape_0001**: VM sensitive command execution
      - **vmescape_0002**: access from virtualization process to sensitive file
      - **vmescape_0003**: abnormal VM port access
      - **webshell_0001**: web shell
      - **network_1001**: mining
      - **network_1002**: servers exploited to launch DDoS attacks
      - **network_1003**: malicious scan
      - **network_1004**: attack in sensitive areas
      - **ransomware_0001**: ransomware attack
      - **ransomware_0002**: ransomware attack
      - **ransomware_0003**: ransomware attack
      - **fileless_0001**: process injection
      - **fileless_0002**: dynamic library injection
      - **fileless_0003**: critical configuration change
      - **fileless_0004**: environment variable change
      - **fileless_0005**: memory file process
      - **fileless_0006**: VDSO hijacking
      - **crontab_1001**: suspicious crontab task
      - **vul_exploit_0001**: Redis vulnerability exploit
      - **vul_exploit_0002**: Hadoop vulnerability exploit
      - **vul_exploit_0003**: MySQL vulnerability exploit
      - **rootkit_0001**: suspicious rootkit file
      - **rootkit_0002**: suspicious kernel module
      - **RASP_0004**: web shell upload
      - **RASP_0018**: fileless web shell
      - **blockexec_001**: known ransomware attack
      - **hips_0001**: Windows Defender disabled
      - **hips_0002**: suspicious hacker tool
      - **hips_0003**: suspicious ransomware encryption behavior
      - **hips_0004**: hidden account creation
      - **hips_0005**: user password and credential reading
      - **hips_0006**: suspicious SAM file export
      - **hips_0007**: suspicious shadow copy deletion
      - **hips_0008**: backup file deletion
      - **hips_0009**: registry operation probably performed by ransomware
      - **hips_0010**: suspicious abnormal process
      - **hips_0011**: suspicious scan
      - **hips_0012**: suspicious ransomware script execution
      - **hips_0013**: suspicious mining command execution
      - **hips_0014**: suspicious Windows security center disabling
      - **hips_0015**: suspicious firewall disabling
      - **hips_0016**: suspicious disabling of system automatic recovery
    - **hips_0017**: executable file creation in Office
    - **hips_0018**: abnormal file creation with macros in Office
      - **hips_0019**: suspicious registry operation
      - **hips_0020**: Confluence remote code execution
      - **hips_0021**: MSDT remote code execution
      - **portscan_0001**: common port scan
      - **portscan_0002**: secret port scan
      - **k8s_1001**: Kubernetes event deletion
      - **k8s_1002**: privileged pod creation
      - **k8s_1003**: interactive shell used in pod
      - **k8s_1004**: pod created with sensitive directory
      - **k8s_1005**: pod created with server network
      - **k8s_1006**: pod created with host PID space
      - **k8s_1007**: authentication failure when common pods access API server
      - **k8s_1008**: API server access from common pod using cURL
      - **k8s_1009**: exec in system management space
      - **k8s_1010**: pod created in management space
      - **k8s_1011**: static pod creation
      - **k8s_1012**: DaemonSet creation
      - **k8s_1013**: scheduled cluster task creation
      - **k8s_1014**: operation on secrets
      - **k8s_1015**: allowed operation enumeration
      - **k8s_1016**: high privilege RoleBinding or ClusterRoleBinding
      - **k8s_1017**: ServiceAccount creation
      - **k8s_1018**: Cronjob creation
      - **k8s_1019**: interactive shell used for exec in pods
      - **k8s_1020**: unauthorized access to API server
      - **k8s_1021**: access to API server with curl
      - **k8s_1022**: Ingress vulnerability
      - **k8s_1023**: man-in-the-middle (MITM) attack
      - **k8s_1024**: worm, mining, or Trojan
      - **k8s_1025**: K8s event deletion
      - **k8s_1026**: SelfSubjectRulesReview
      - **imgblock_0001**: image blocking based on whitelist
      - **imgblock_0002**: image blocking based on blacklist
      - **imgblock_0003**: image tag blocking based on whitelist
      - **imgblock_0004**: image tag blocking based on blacklist
      - **imgblock_0005**: container creation blocked based on whitelist
      - **imgblock_0006**: container creation blocked based on blacklist
      - **imgblock_0007**: container mount proc
      - **imgblock_0008**: container seccomp unconfined
      - **imgblock_0009**: container privilege blocking
      - **imgblock_0010**: container capabilities blocking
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
  data_list.[N].event_name
    string    **Definition**
    Event name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].severity
    string    Threat level. The options are as follows:
    - **Security**
      - **Low**
      - **Medium**
      - **High**
    - **Critical**
  data_list.[N].container_name
    string    **Definition**
    Container instance name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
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
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    - **installed**
    - **not_installed**
     - **online**
    - **offline**
    - **install_failed**
    - **installing**
  data_list.[N].protect_status
    string    **Definition**
    Protection status.
    **Range**
    - **closed**: not protected
    - **opened**: protected
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].attack_phase
    string    **Definition**
    Attack phase.
    **Range**
    - **reconnaissance**
    - **weaponization**
    - **delivery**
    - **exploit**
    - **installation**
    - **command_and_control**
    - **actions**
  data_list.[N].attack_tag
    string    **Definition**
    Attack tag.
    **Range**
    - **attack_success**: successful attack
    - **attack_attempt**: attack attempt
    - **attack_blocked**: attack blocked
    - **abnormal_behavior**: abnormal behavior
    - **collapsible_host**: server compromised
    - **system_vulnerability**: system vulnerability
  data_list.[N].occur_time
    integer    **Definition**
    Occurrence time, accurate to milliseconds
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].handle_time
    integer    **Definition**
    Handling time, in milliseconds. This parameter is available only for handled alarms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].handle_status
    string    **Definition**
    Handling status.
    **Range**
    - **unhandled**
    - **handled**
  data_list.[N].handle_method
    string    **Definition**
    Handling method, which is available only for handled alarms.
    **Range**
    - **mark_as_handled**: Mark as handled
    - **ignore**: Ignore
    - **add_to_alarm_whitelist**: Add to alarm whitelist
    - **add_to_login_whitelist**: Add to login whitelist
    - **isolate_and_kill**: Isolate and kill
  data_list.[N].handler
    string    **Definition**
    Remarks. This parameter is available only for handled alarms.
    **Range**
    The value can contain 1 to 256 characters.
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
  data_list.[N].operate_detail_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].operate_detail_list.[N].process_pid
    integer    **Definition**
    Process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].operate_detail_list.[N].is_parent
    boolean    **Definition**
    Whether a process is a parent process.
    **Range**
    - **true**
    - **false**
  data_list.[N].operate_detail_list.[N].file_hash
    string    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].operate_detail_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].operate_detail_list.[N].file_attr
    string    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].operate_detail_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].operate_detail_list.[N].login_ip
    string    **Definition**
    Login source IP address.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].operate_detail_list.[N].login_user_name
    string    **Definition**
    Login username.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].operate_detail_list.[N].keyword
    string    Alarm event keyword, which is used only for the alarm whitelist.
  data_list.[N].operate_detail_list.[N].hash
    string    Alarm event hash, which is used only for the alarm whitelist.
  data_list.[N].forensic_info
    object    Attack information, in JSON format.
  data_list.[N].resource_info.domain_id
    string    **Definition**
    Tenant account ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.project_id
    string    **Definition**
    Project ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.region_name
    string    **Definition**
    Region name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.vpc_id
    string    **Definition**
    VPC ID
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.cloud_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.vm_name
    string    **Definition**
    VM name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.vm_uuid
    string    **Definition**
    VM UUID, that is, the server ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.container_status
    string    **Definition**
    Container status.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.pod_uid
    string    **Definition**
    pod uid
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.pod_name
    string    **Definition**
    pod name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.namespace
    string    **Definition**
    namespace
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.image_name
    string    **Definition**
    Image name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.host_attr
    string    **Definition**
    Server attribute.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.service
    string    **Definition**
    Service.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.micro_service
    string    **Definition**
    Microservice.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.sys_arch
    string    **Definition**
    System CPU architecture.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.os_bit
    string    **Definition**
    OS bit version.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.os_type
    string    **Definition**
    OS type.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.os_version
    string    **Definition**
    OS version.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].geo_info
    object    Geographical location, in JSON format.
  data_list.[N].malware_info
    object    Malware information, in JSON format.
  data_list.[N].network_info
    object    Network information, in JSON format.
  data_list.[N].app_info
    object    Application information, in JSON format.
  data_list.[N].system_info
    object    System information, in JSON format.
  data_list.[N].extend_info
    object    Extended event information, in JSON format
  data_list.[N].recommendation
    string    **Definition**
    Suggestion.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].description
    string    **Definition**
    Alarm description.
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].event_abstract
    string    **Definition**
    Alarm summary.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].process_info_list.[N].process_name
    string    **Definition**
    Process name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].process_path
    string    **Definition**
    Process file path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].process_pid
    integer    **Definition**
    Process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].process_uid
    integer    **Definition**
    Process user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].process_username
    string    **Definition**
    Process username.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].process_cmdline
    string    **Definition**
    Process file command line.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].process_filename
    string    **Definition**
    Process file name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].process_start_time
    integer    **Definition**
    Process start time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info_list.[N].process_gid
    integer    **Definition**
    Process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].process_egid
    integer    **Definition**
    Effective process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].process_euid
    integer    **Definition**
    Effective process user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].ancestor_process_path
    string    **Definition**
    Grandparent process file path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].ancestor_process_pid
    integer    **Definition**
    Grandparent process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].ancestor_process_cmdline
    string    **Definition**
    Grandparent process file command line.
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].process_info_list.[N].parent_process_name
    string    **Definition**
    Parent process name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].parent_process_path
    string    **Definition**
    Parent process file path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].parent_process_pid
    integer    **Definition**
    Parent process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].parent_process_uid
    integer    **Definition**
    Parent process user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].parent_process_cmdline
    string    **Definition**
    Parent process file command line.
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].process_info_list.[N].parent_process_filename
    string    **Definition**
    Parent process file name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].parent_process_start_time
    integer    **Definition**
    Parent process start time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info_list.[N].parent_process_gid
    integer    **Definition**
    Parent process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].parent_process_egid
    integer    **Definition**
    Effective parent process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].parent_process_euid
    integer    **Definition**
    Effective parent process user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].child_process_name
    string    **Definition**
    Subprocess name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].child_process_path
    string    **Definition**
    Subprocess file path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].child_process_pid
    integer    **Definition**
    Subprocess ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].child_process_uid
    integer    **Definition**
    User ID associated with the subprocess.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].child_process_cmdline
    string    **Definition**
    Subprocess file command line.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].child_process_filename
    string    **Definition**
    Subprocess file name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].child_process_start_time
    integer    **Definition**
    Subprocess start time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info_list.[N].child_process_gid
    integer    **Definition**
    Subprocess group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].child_process_egid
    integer    **Definition**
    Effective subprocess group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].child_process_euid
    integer    **Definition**
    Effective subprocess user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info_list.[N].virt_cmd
    string    **Definition**
    Virtualization command.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].virt_process_name
    string    **Definition**
    Virtualization process name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].escape_mode
    string    **Definition**
    Escape method.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].escape_cmd
    string    **Definition**
    Command executed after the escape.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].process_info_list.[N].process_hash
    string    **Definition**
    Process startup file hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].process_file_hash
    string    **Definition**
    Process file hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].parent_process_file_hash
    string    **Definition**
    Hash of the parent process file.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info_list.[N].block
    integer    Indicates whether the blocking is successful. 1: yes 0: no
  data_list.[N].user_info_list.[N].user_id
    integer    **Definition**
    User ID (UID).
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].user_gid
    integer    **Definition**
    User GID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].user_name
    string    **Definition**
    Username.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].user_info_list.[N].user_group_name
    string    **Definition**
    User group name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].user_info_list.[N].user_home_dir
    string    **Definition**
    User home directory.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].user_info_list.[N].login_ip
    string    **Definition**
    User login IP address.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].user_info_list.[N].service_type
    string    **Definition**
    Service type.
    **Range**
    - **system**
    - **mysql**
    - **redis**
  data_list.[N].user_info_list.[N].service_port
    integer    **Definition**
    Login service port.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].login_mode
    integer    **Definition**
    Login mode.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].login_last_time
    integer    **Definition**
    Last login time of a user.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].user_info_list.[N].login_fail_count
    integer    **Definition**
    Number of failed login attempts.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].pwd_hash
    string    **Definition**
    Password hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].user_info_list.[N].pwd_with_fuzzing
    string    **Definition**
    Anonymized password.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].user_info_list.[N].pwd_used_days
    integer    **Definition**
    Password age (days).
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].pwd_min_days
    integer    **Definition**
    Minimum password validity period.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].pwd_max_days
    integer    **Definition**
    Maximum password validity period.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user_info_list.[N].pwd_warn_left_days
    integer    **Definition**
    Advance warning of password expiration (days).
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].file_info_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_alias
    string    **Definition**
    File alias.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_size
    integer    **Definition**
    File size.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].file_info_list.[N].file_mtime
    integer    **Definition**
    Time when the file is last modified.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].file_info_list.[N].file_atime
    integer    **Definition**
    Time when the file is last accessed.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].file_info_list.[N].file_ctime
    integer    **Definition**
    Time when the file status last changes.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].file_info_list.[N].file_hash
    string    **Definition**
    File hash. The current value is **sha256**.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_md5
    string    **Definition**
    File MD5 value.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_sha256
    string    **Definition**
    SHA256 value of the file.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_type
    string    **Definition**
    File type.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_content
    string    **Definition**
    File content.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_attr
    string    **Definition**
    File attribute.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_operation
    integer    **Definition**
    File operation type.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].file_info_list.[N].file_action
    string    **Definition**
    File action.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_change_attr
    string    **Definition**
    Old/New attribute.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_new_path
    string    **Definition**
    New file path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_desc
    string    **Definition**
    File description.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].file_key_word
    string    **Definition**
    File keyword.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].is_dir
    boolean    **Definition**
    Whether it is a directory.
    **Range**
    - **true**
    - **false**
  data_list.[N].file_info_list.[N].fd_info
    string    **Definition**
    File handle information.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_info_list.[N].fd_count
    integer    **Definition**
    Number of file handles.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].event_details
    string    **Definition**
    Brief description of the event.
    **Range**
    The value can contain 0 to 204,800 characters.
  data_list.[N].tag_list.[N]
    array<string>    Tags
  data_list.[N].event_count
    integer    **Definition**
    Event occurrences.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].operate_type
    string    **Definition**
    Operation type.
    **Range**
    - **add**: Create
    - **delete**: Delete
    - **change_attribute**: Modify a file attribute.
    - **modify**: Modify the file content.
    - **move**: Move
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "asset_value": "common",
      "attack_phase": "exploit",
      "attack_tag": "abnormal_behavior",
      "description": "",
      "event_abstract": "",
      "event_class_id": "login_1002",
      "event_details": "file_path:/root/test",
      "event_id": "d8a12cf7-6a43-4cd6-92b4-aabf1e917",
      "event_name": "different locations",
      "event_type": 4004,
      "extend_info": {
        "region_name": ""
      },
      "forensic_info": {
        "city": "Lanzhou",
        "city_id": 3110,
        "country": "China",
        "ip": "127.0.0.1",
        "sub_division": "Gansu",
        "user": "zhangsan"
      },
      "handle_status": "unhandled",
      "host_name": "xxx",
      "host_status": "ACTIVE",
      "occur_time": 1661593036627,
      "operate_accept_list": [
        "ignore"
      ],
      "operate_detail_list": [
        {
          "agent_id": "c9bed5397db449ebdfba15e85fcfc36accee125c68954daf5cab0528bab59bd8",
          "file_attr": "33261",
          "file_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "file_path": "/usr/test",
          "hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "is_parent": false,
          "keyword": "file_path=/usr/test",
          "login_ip": "127.0.0.1",
          "login_user_name": "root",
          "private_ip": "127.0.0.2",
          "process_pid": 3123
        }
      ],
      "os_type": "Linux",
      "private_ip": "127.0.0.1",
      "process_info_list": [
        {
          "ancestor_process_cmdline": "/bin/bash",
          "ancestor_process_path": "/usr/bin/bash",
          "ancestor_process_pid": 372612,
          "block": 0,
          "child_process_cmdline": "/bin/bash",
          "child_process_egid": 10000,
          "child_process_euid": 10000,
          "child_process_filename": "test",
          "child_process_gid": 10000,
          "child_process_name": "test",
          "child_process_path": "/usr/bin/bash",
          "child_process_pid": 372612,
          "child_process_start_time": 1661593024,
          "child_process_uid": 10000,
          "escape_cmd": "/bin/bash",
          "escape_mode": "0",
          "parent_process_cmdline": "/bin/bash",
          "parent_process_egid": 10000,
          "parent_process_euid": 10000,
          "parent_process_file_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "parent_process_filename": "test",
          "parent_process_gid": 10000,
          "parent_process_name": "test",
          "parent_process_path": "/usr/bin/bash",
          "parent_process_pid": 372612,
          "parent_process_start_time": 1661593024,
          "parent_process_uid": 10000,
          "process_cmdline": "/bin/bash",
          "process_egid": 10000,
          "process_euid": 10000,
          "process_file_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "process_filename": "test",
          "process_gid": 10000,
          "process_hash": "e8b50f0b91e3dce0885ccc5902846b139d28108a0a7976c9b8d43154c5dbc44d",
          "process_name": "test",
          "process_path": "/root/test",
          "process_pid": 372612,
          "process_start_time": 1661593024,
          "process_uid": 10000,
          "process_username": "root",
          "virt_cmd": "/bin/bash",
          "virt_process_name": "test"
        }
      ],
      "protect_status": "opened",
      "resource_info": {
        "cloud_id": "",
        "cluster_id": "",
        "cluster_name": "",
        "container_id": "",
        "container_status": "running / terminated",
        "enterprise_project_id": "0",
        "image_id": "",
        "namespace": "",
        "os_type": "Linux",
        "os_version": "2.5",
        "pod_name": "",
        "pod_uid": "",
        "project_id": "",
        "region_name": "",
        "vm_name": "",
        "vm_uuid": "71a15ecc"
      },
      "severity": "Medium",
      "tag_list": [
        "Hot Event"
      ],
      "user_info_list": [
        {
          "login_fail_count": 0,
          "login_ip": "",
          "login_last_time": 1661593024,
          "login_mode": 0,
          "service_port": 22,
          "service_type": "redis",
          "user_name": "zhangsan"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
