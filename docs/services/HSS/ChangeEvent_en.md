# ChangeEvent

This API is used to handle alarm events.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/event/operate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --container_id
    optional    string    query    Container ID
  --container_name
    optional    string    query    Container instance name
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --operate_event_list.[N].event_class_id
    required    string    body    **Definition**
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
  --operate_event_list.[N].event_id
    required    string    body    **Definition**
    Event ID.
    **Range**
    The value can contain 1 to 64 characters.
  --operate_event_list.[N].event_type
    required    integer    body    **Definition**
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
  --operate_event_list.[N].occur_time
    required    integer    body    **Definition**
    Occurrence time, accurate to milliseconds
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  --operate_type
    required    string    body    **Definition**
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
  --event_white_rule_list.[N].agent_ids.[N]
    optional    array<string>    body    agentID
  --event_white_rule_list.[N].event_type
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
  --event_white_rule_list.[N].field_key
    optional    string    body    **Definition**
    Whitelist field.
    **Range**
    - **file/process hash**: file or process hash
    - **file_path**: file path
    - **process_path**: process path
    - **login_ip**: login IP address
    - **reg_key**: registry key
    - **process_cmdline**: process command line
    - **username**: username
  --event_white_rule_list.[N].field_value
    optional    string    body    Whitelist field value
  --event_white_rule_list.[N].instance_ids.[N]
    optional    array<string>    body    Instance ID.
  --event_white_rule_list.[N].judge_type
    optional    string    body    **Definition**
    Wildcard.
    **Range**
    - **equal**
    - **contain**
  --event_white_rule_list.[N].scope
    optional    boolean    body    **Definition**
    Whether to select all servers.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    **Default Value**
    false
  --handler
    optional    string    body    **Definition**
    Remarks. This parameter is available only for handled alarms.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].agent_id
    optional    string    body    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --operate_event_list.[N].operate_detail_list.[N].container_id
    optional    string    body    Container ID
  --operate_event_list.[N].operate_detail_list.[N].container_name
    optional    string    body    Container name
  --operate_event_list.[N].operate_detail_list.[N].file_attr
    optional    string    body    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].file_hash
    optional    string    body    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].file_path
    optional    string    body    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].hash
    optional    string    body    **Definition**
    Alarm event hash, which is used only for the alarm whitelist.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].keyword
    optional    string    body    **Definition**
    Alarm event keyword, which is used only for the alarm whitelist.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].login_ip
    optional    string    body    **Definition**
    Login source IP address.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].login_user_name
    optional    string    body    **Definition**
    Login username.
    **Range**
    The value can contain 1 to 256 characters.
  --operate_event_list.[N].operate_detail_list.[N].private_ip
    optional    string    body    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  --operate_event_list.[N].operate_detail_list.[N].process_pid
    optional    integer    body    **Definition**
    Process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ChangeEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeEvent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_white_rule_list": [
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
    "handler": "handler",
    "operate_event_list": [
      {
        "event_class_id": "malware_1001",
        "event_id": "0009bae0-8700-11eb-bb3f-fa163e01e338",
        "event_type": 1001,
        "occur_time": 1615564800000,
        "operate_detail_list": [
          {
            "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
            "container_id": "string",
            "container_name": "string",
            "file_attr": "33261",
            "file_hash": "4845dbb7c2e3e064d88d844cd23883703b02c31dbc7be8cfee84e291eca5cb7e",
            "file_path": "/root",
            "hash": "7e2368dcab39184f55203a3d6a901016633f7a43e5d36d0e116083d9a37c3557",
            "keyword": "/root/test",
            "login_ip": "127.0.0.1",
            "login_user_name": "root",
            "private_ip": "string",
            "process_pid": 313
          }
        ]
      }
    ],
    "operate_type": "ignore"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "container_name": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ChangeEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
