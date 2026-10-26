# ListAppWhitelistEvent

This API is used to query suspicious processes in the process whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/app/event`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --begin_time
    required    integer    query    Start time of the custom query.
  --end_time
    required    integer    query    End time of the custom query.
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
  --handle_status
    optional    string    query    **Definition**
    Handled or not.
    **Constraints**
    N/A
    **Range**
    - **handled**
    - **unhandled**
    
    **Default Value**
    N/A
  --host_ip
    optional    string    query    **Definition**
    Server IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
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
  --last_days
    optional    integer    query    **Definition**
    Number of days to be queried. This parameter is manually exclusive with **begin_time** and **end_time**.
    **Constraints**
    N/A
    **Range**
    The value range is 1 to 30.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAppWhitelistEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAppWhitelistEvent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "handle_status": "value",
    "host_ip": "value",
    "host_name": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAppWhitelistEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
    integer    Event type. Its value can be:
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
    string    Event name.
      - "white list alert malicious process"
      - "white list alert suspicious process"
  data_list.[N].severity
    string    Threat level. The options are as follows:
    - **Security**
      - **Low**
      - **Medium**
      - **High**
    - **Critical**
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
    Handling status.
    **Constraints**
    N/A
    **Range**
    - **mark_as_trust**
    - **mark_as_suspicious**
    - **isolate_and_kill**
    
    **Default Value**
    N/A
  data_list.[N].operate_accept_list.[N]
    array<string>    Handling method. The options are as follows:
      - **isolate_and_kill**
      - **do_not_isolate_or_kill**
      - **mark_as_trust**
      - **mark_as_suspicious**
      - **unmark**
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
  data_list.[N].resource_info.domain_id
    string    **Definition**
    Tenant account ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.project_id
    string    Project ID
  data_list.[N].resource_info.enterprise_project_id
    string    Specifies the ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  data_list.[N].resource_info.region_name
    string    Region ID
  data_list.[N].resource_info.vpc_id
    string    **Definition**
    VPC ID
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.cloud_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.vm_name
    string    **Definition**
    VM name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.vm_uuid
    string    **Definition**
    VM UUID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].resource_info.image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.image_name
    string    **Definition**
    Image name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.host_attr
    string    **Definition**
    Server attribute.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.service
    string    **Definition**
    Business service.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.micro_service
    string    **Definition**
    Microservice.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.sys_arch
    string    **Definition**
    System CPU architecture.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.os_bit
    string    **Definition**
    OS bit version.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].resource_info.os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].resource_info.host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].resource_info.host_ip
    string    **Definition**
    Server IP Address
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].resource_info.public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].resource_info.host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.pod_uid
    string    **Definition**
    pod uid
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.pod_name
    string    **Definition**
    pod name
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].resource_info.cluster_id
    string    Cluster ID.
  data_list.[N].resource_info.cluster_name
    string    **Definition**
    Cluster name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  data_list.[N].resource_info.asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].resource_info.container_status
    string    Container status.
  data_list.[N].resource_info.os_version
    string    **Definition**
    System version
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].resource_info.agent_version
    string    Agent version
  data_list.[N].recommendation
    string    **Definition**
    Suggestion.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data_list.[N].process_info.[N].process_name
    string    **Definition**
    Process name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].process_info.[N].process_path
    string    **Definition**
    Process path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].process_info.[N].process_pid
    integer    **Definition**
    Process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].process_uid
    integer    **Definition**
    Process name.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].process_username
    string    **Definition**
    Process username.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].process_info.[N].process_cmdline
    string    **Definition**
    Process command line.
    **Constraints**
    N/A
  data_list.[N].process_info.[N].process_filename
    string    **Definition**
    Process file name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].process_start_time
    integer    **Definition**
    Process start time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info.[N].process_gid
    integer    **Definition**
    Process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].process_egid
    integer    **Definition**
    Effective process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].process_euid
    integer    **Definition**
    Effective process user ID
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info.[N].parent_process_name
    string    **Definition**
    Parent process name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].parent_process_path
    string    **Definition**
    Parent process file path.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].parent_process_pid
    integer    **Definition**
    Parent process ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].parent_process_uid
    integer    **Definition**
    User ID associated with the parent process.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].parent_process_cmdline
    string    **Definition**
    Parent process file command line.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].parent_process_filename
    string    **Definition**
    Parent process file name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].parent_process_start_time
    integer    **Definition**
    Parent process start time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info.[N].parent_process_gid
    integer    **Definition**
    Parent process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].parent_process_egid
    integer    **Definition**
    Effective parent process group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].parent_process_euid
    integer    **Definition**
    Effective parent process user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].child_process_name
    string    **Definition**
    Subprocess name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].child_process_path
    string    **Definition**
    Subprocess file path.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].child_process_pid
    integer    **Definition**
    Subprocess ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].child_process_uid
    integer    **Definition**
    User ID associated with the subprocess.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].child_process_cmdline
    string    **Definition**
    Subprocess file command line.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].child_process_filename
    string    **Definition**
    Subprocess file name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].child_process_start_time
    integer    **Definition**
    Subprocess start time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].process_info.[N].child_process_gid
    integer    **Definition**
    Subprocess group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].child_process_egid
    integer    **Definition**
    Effective subprocess group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].child_process_euid
    integer    **Definition**
    Effective subprocess user ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].process_info.[N].virt_cmd
    string    **Definition**
    Virtualization command.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].virt_process_name
    string    **Definition**
    Virtualization process name.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].escape_mode
    string    **Definition**
    Escape method.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].escape_cmd
    string    **Definition**
    Command executed after the escape.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].process_info.[N].process_hash
    string    **Definition**
    Process startup file hash.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].mode
    string    **Definition**
    File attribute.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].rule
    integer    **Definition**
    Rule.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].score
    integer    **Definition**
    Score.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].process_file_hash
    string    **Definition**
    Process file hash.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].parent_process_file_hash
    string    **Definition**
    Hash of the parent process file.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].ancestor_process_pid
    integer    **Definition**
    Grandparent process ID.
    **Range**
    Value range: 1 to 2,147,483,647
  data_list.[N].process_info.[N].ancestor_process_cmdline
    string    **Definition**
    Grandparent process command line.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].ancestor_process_path
    string    **Definition**
    Grandparent process path.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].process_info.[N].operate_type
    integer    **Definition**
    Operation type.
    **Range**
    Value range: 1 to 2,147,483,647
  data_list.[N].process_info.[N].session_id
    integer    **Definition**
    Session ID.
    **Range**
    Value range: 1 to 2,147,483,647
  data_list.[N].policy_id
    string    Policy ID
  data_list.[N].policy_name
    string    Policy name
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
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
    - **not_online**: All status except online. This value is used only as a query condition.
  data_list.[N].protect_status
    string    **Definition**
    Protection status
    **Range**
     - **closed**
     - **opened**
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "attack_phase": "installation",
      "attack_tag": "abnormal_behavior",
      "event_class_id": "fileprotect_0001",
      "event_id": "4517fc****-a0ad-11ef-9ac9-********",
      "event_name": "Untrusted process running",
      "event_type": 3002,
      "handle_status": "unhandled",
      "host_id": "4517fc**-be4f-4cbe-9467-******",
      "occur_time": 1731385152000,
      "operate_accept_list": [
        "add_to_app_whitelist"
      ],
      "operate_detail_list": [
        {
          "agent_id": "3ed2e2aa24b******1231324********8c28f59cae2780e7bf6adf4e",
          "file_path": "/usr/bin/login",
          "process_pid": 1549
        }
      ],
      "process_info": [
        {
          "parent_process_cmdline": "/usr/lib/systemd/systemd",
          "parent_process_name": "systemd",
          "parent_process_path": "/usr/lib/systemd/systemd",
          "parent_process_pid": 1,
          "process_cmdline": "login -- root",
          "process_file_hash": "d0364db3f6****d969c4475705d57154df518d0560****21abd34ca",
          "process_filename": "login",
          "process_name": "login",
          "process_path": "/usr/bin/login",
          "process_pid": 1549,
          "process_start_time": 1719820957,
          "process_uid": 0
        }
      ],
      "resource_info": {
        "asset_value": "common",
        "cloud_id": "test1",
        "enterprise_project_id": "0",
        "host_id": "2c9****09-be4f-4cbe-9467-73b****8e48f",
        "host_ip": "192.168.0.178",
        "host_name": "ecs-hce",
        "os_name": "HCE",
        "os_type": "Linux",
        "os_version": "2.0",
        "project_id": "84b52****e489fa6549888832dc62",
        "public_ip": "100.93.9.43",
        "region_name": "cn-north-7",
        "vm_name": "ecs-hce",
        "vm_uuid": "2c****e09-be4f-4cbe-9467-73b80****e48f"
      },
      "severity": "High"
    }
  ],
  "total_num": 4715
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
