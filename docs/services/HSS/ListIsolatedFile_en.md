# ListIsolatedFile

This API is used to query the list of isolated files.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/isolated-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --asset_value
    optional    string    query    Asset importance. The options are as follows:
      - important
      - common
      - test
  --begin_time
    optional    integer    query    Start time of the custom query.
  --end_time
    optional    integer    query    End time of the custom query.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --file_hash
    optional    string    query    File hash. The current value is **sha256**.
  --file_path
    optional    string    query    File path
  --host_name
    optional    string    query    Server name
  --isolation_status
    optional    string    query    Isolation status. The options are as follows:
      - **isolated**
      - **restored**
      - **isolating**
      - **restoring**
  --last_days
    optional    integer    query    Number of days to be queried. This parameter is manually exclusive with **begin_time** and **end_time**.
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --private_ip
    optional    string    query    Server private IP address
  --public_ip
    optional    string    query    Server public IP address
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListIsolatedFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListIsolatedFile --skeleton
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
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "file_hash": "value",
    "file_path": "value",
    "host_name": "value",
    "isolation_status": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListIsolatedFile --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_hash
    string    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].file_attr
    string    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].isolation_status
    string    Isolation status. The options are as follows:
      - isolated
      - restored
      - isolating
      - restoring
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
  data_list.[N].update_time
    integer    Update time, in milliseconds
  data_list.[N].agent_version
    string    Agent version
  data_list.[N].isolate_source
    string    Isolation source. The options are as follows:
      - event: security alarm event
      - antivirus: virus scanning and removal
  data_list.[N].event_name
    string    **Definition**
    Event name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.event_id
    string    **Definition**
    Event ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].agent_event_info.event_class_id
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
  data_list.[N].agent_event_info.event_type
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
  data_list.[N].agent_event_info.event_name
    string    **Definition**
    Event name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.severity
    string    Threat level. The options are as follows:
    - **Security**
      - **Low**
      - **Medium**
      - **High**
    - **Critical**
  data_list.[N].agent_event_info.container_name
    string    **Definition**
    Container instance name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.image_name
    string    **Definition**
    Image name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].agent_event_info.private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].agent_event_info.public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].agent_event_info.os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].agent_event_info.host_status
    string    Server status. The options are as follows:
      - **ACTIVE**
      - **SHUTOFF**
      - **BUILDING**
      - **ERROR**
  data_list.[N].agent_event_info.agent_status
    string    Agent status. Its value can be:
      - installed
      - not_installed:
      - online
      - offline
      - install_failed
      - installing
  data_list.[N].agent_event_info.protect_status
    string    Protection status. Its value can be:
    - closed
    - opened
  data_list.[N].agent_event_info.asset_value
    string    Asset importance. The options are as follows:
      - important
      - common
      - test
  data_list.[N].agent_event_info.attack_phase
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
  data_list.[N].agent_event_info.attack_tag
    string    **Definition**
    Attack tag.
    **Range**
    - **attack_success**: successful attack
    - **attack_attempt**: attack attempt
    - **attack_blocked**: attack blocked
    - **abnormal_behavior**: abnormal behavior
    - **collapsible_host**: server compromised
    - **system_vulnerability**: system vulnerability
  data_list.[N].agent_event_info.occur_time
    integer    **Definition**
    Occurrence time, accurate to milliseconds
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].agent_event_info.recent_time
    integer    Occurrence time, accurate to milliseconds
  data_list.[N].agent_event_info.handle_time
    integer    **Definition**
    Handling time, in milliseconds. This parameter is available only for handled alarms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].agent_event_info.handle_status
    string    **Definition**
    Handling status.
    **Range**
    - **unhandled**
    - **handled**
  data_list.[N].agent_event_info.handle_method
    string    **Definition**
    Handling method, which is available only for handled alarms.
    **Range**
    - **mark_as_handled**: Mark as handled
    - **ignore**: Ignore
    - **add_to_alarm_whitelist**: Add to alarm whitelist
    - **add_to_login_whitelist**: Add to login whitelist
    - **isolate_and_kill**: Isolate and kill
  data_list.[N].agent_event_info.handler
    string    **Definition**
    Remarks. This parameter is available only for handled alarms.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.memo
    string    Remarks for manual handling
  data_list.[N].agent_event_info.operate_accept_list.[N]
    array<string>    Supported processing operations
  data_list.[N].agent_event_info.operate_detail_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].agent_event_info.operate_detail_list.[N].process_pid
    integer    **Definition**
    Process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].agent_event_info.operate_detail_list.[N].is_parent
    boolean    **Definition**
    Whether a process is a parent process.
    **Range**
    - **true**
    - **false**
  data_list.[N].agent_event_info.operate_detail_list.[N].file_hash
    string    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.operate_detail_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.operate_detail_list.[N].file_attr
    string    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.operate_detail_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].agent_event_info.operate_detail_list.[N].login_ip
    string    **Definition**
    Login source IP address.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.operate_detail_list.[N].login_user_name
    string    **Definition**
    Login username.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_event_info.operate_detail_list.[N].keyword
    string    Alarm event keyword, which is used only for the alarm whitelist.
  data_list.[N].agent_event_info.operate_detail_list.[N].hash
    string    Alarm event hash, which is used only for the alarm whitelist.
  data_list.[N].agent_event_info.forensic_info
    object    Forensic data
  data_list.[N].agent_event_info.resource_info
    object    Resource information
  data_list.[N].agent_event_info.geo_info
    object    Geographic information
  data_list.[N].agent_event_info.network_info
    object    Network information
  data_list.[N].agent_event_info.app_info
    object    Application information
  data_list.[N].agent_event_info.system_info
    object    System information
  data_list.[N].agent_event_info.malware_info
    object    Malware information
  data_list.[N].agent_event_info.extend_info
    object    Extension information
  data_list.[N].agent_event_info.recommendation
    string    Handling suggestion
  data_list.[N].agent_event_info.att_ck
    string    att_ck identifier
  data_list.[N].agent_event_info.event_details
    string    Event summary
  data_list.[N].agent_event_info.confidence
    integer    Confidence This field is displayed only for intelligence and antivirus alarms.
  data_list.[N].agent_event_info.process_info_list
    object    Process information list
  data_list.[N].agent_event_info.user_info_list
    object    User information list
  data_list.[N].agent_event_info.file_info_list
    object    File information list
  data_list.[N].agent_event_info.registry_info_list
    object    Registry information list
  data_list.[N].agent_event_info.cluster_info
    object    Registry information list
  data_list.[N].agent_event_info.tag_list.[N]
    array<string>    Tag list
  data_list.[N].agent_event_info.description
    string    Alarm description
  data_list.[N].agent_event_info.event_abstract
    string    Alarm summary
  data_list.[N].agent_event_info.event_count
    integer    Event occurrences
  data_list.[N].agent_event_info.cluster_id
    string    Cluster ID
  data_list.[N].antivirus_result_info.result_id
    string    Virus scan and removal result ID
  data_list.[N].antivirus_result_info.malware_name
    string    **Definition**
    Virus Name
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].antivirus_result_info.file_path
    string    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].antivirus_result_info.file_hash
    string    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].antivirus_result_info.file_size
    integer    **Definition**
    File size.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  data_list.[N].antivirus_result_info.file_owner
    string    **Definition**
    File attribute
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].antivirus_result_info.file_attr
    string    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].antivirus_result_info.file_ctime
    integer    File creation time.
  data_list.[N].antivirus_result_info.file_mtime
    integer    **Definition**
    File update time
    **Range**
    Non-negative long integer. The time format is a digit timestamp (UTC time, starting from 1970-01-01 00:00:00), in milliseconds.
  data_list.[N].antivirus_result_info.update_time
    integer    Update time, in milliseconds
  data_list.[N].antivirus_result_info.agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_event_info": {
        "att_ck": "Impact",
        "attack_phase": "installation",
        "attack_tag": "abnormal_behavior",
        "confidence": 90,
        "description": "A malicious program alarm is triggered by security software upon detecting potential malware within a system or network. Malware, or malicious software, is a program that can infect and damage authorized users' computers in multiple ways. Malicious program alarms are used to remind users to take measures to prevent malicious software threats.",
        "event_abstract": "A suspicious program was detected on server A at 11:42:00 on 2025-01-21. Confidence: medium. Access path: /root/Malware_Samples/Common-CVE/39d46a0cd60393e5571b720c915db30d",
        "event_class_id": "av_1002",
        "event_count": 4,
        "event_id": "ac04***86-d7a9-11ef-9fd1-fa1****8dea",
        "event_name": "Unclassified Malware",
        "event_type": 1001,
        "file_info_list": {
          "file_hash": "32d62a995215243f******34e9891b1264e222e55d78",
          "file_path": "/root/******les/*****-CVE/39d46a0cd603*****db30d"
        },
        "handle_method": "isolate_and_kill",
        "handle_status": "handled",
        "handle_time": 1737512072882,
        "handler": "scc_hss_g00840938_01",
        "host_id": "b44d***be-4c28-4bf3-8070-fde59***c6689",
        "host_name": "h00657476-linux",
        "malware_info": {
          "malware_family": "Generic",
          "severity": 0
        },
        "memo": "Two alarms have been handled.",
        "occur_time": 1737430920000,
        "recent_time": 1737465583543,
        "recommendation": "For malicious program alarms, you are advised to perform the following operations:\n1. If you receive an alarm, check whether the file or process mentioned in the alarm is normal. If it is normal, select the alarm, click **Handle**, and ignore it or add it to the alarm whitelist.\n2. If you receive an alarm, check whether the file or process mentioned in the alarm is normal. If it is malicious, select the alarm, click **Handle**, isolate and kill it, or manually clear viruses.\n3. If your data is lost due to malicious programs and you have subscribed to CBR, try using CBR to restore data.\n4. To prevent future intrusions, fix vulnerabilities on the **Vulnerabilities** page under the HSS risk prevention menu item.",
        "resource_info": {
          "agent_version": "3.2.15.10",
          "asset_value": "common",
          "cloud_id": "",
          "enterprise_project_id": "0",
          "host_id": "b4***1be-4c28-4bf3-8070-fde***6689",
          "host_ip": "192.168.0.***",
          "host_name": "h00657476-linux",
          "os_name": "HCE OS",
          "os_type": "Linux",
          "os_version": "2.0",
          "project_id": "84b5266c14ae489fa6549827f032dc62",
          "public_ip": "1**.93.10.***",
          "region_name": "cn-north-7",
          "vm_name": "h00657476-linux",
          "vm_uuid": "b4***1be-4c28-4bf3-8070-fde5***6689"
        },
        "severity": "High"
      },
      "agent_version": "3.2.15.10",
      "asset_value": "common",
      "event_name": "Unclassified Malware",
      "file_attr": "33261",
      "file_hash": "32d62a995215243********a611134e9891b1264e222e55d78",
      "file_path": "/root/***e_Samples/****-CVE/39d46a0*****20c915db30d",
      "host_id": "b44***1be-4c28-4bf3-8070-fde5****6689",
      "host_name": "h00657476-linux",
      "isolate_source": "event",
      "isolation_status": "isolated",
      "os_type": "Linux",
      "private_ip": "192.168.0.93",
      "public_ip": "100.93.10.247",
      "update_time": 1737512051632
    }
  ],
  "total_num": 1409
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
