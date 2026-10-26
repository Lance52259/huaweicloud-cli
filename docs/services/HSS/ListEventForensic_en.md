# ListEventForensic

This API is used to query the forensics information about a specific event.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/forensic`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_id
    required    string    query    **Definition**
    Case code.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --event_type
    required    integer    query    **Definition**
    Event type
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
    - **3027**: suspicious crontab task
    - **3029**: system protection disabled
    - **3030**: backup deletion
    - **3031**: suspicious registry operations
    - **3036**: container image blocking
    - **4002**: brute-force attack
    - **4004**: abnormal login
    - **4006**: invalid account
    - **4014**: account added
    - **4020**: password theft
    - **6002**: port scan
    - **6003**: server scan
    - **13001**: Kubernetes event deletion
    - **13002**: abnormal pod behavior
    - **13003**: user information enumeration
    - **13004**: cluster role binding
    - 11001: advanced threat event
    
    **Default Value**
    N/A
  --occur_time
    required    integer    query    **Definition**
    Time when the event was generated.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --category
    optional    string    query    **Definition**
    Event type.
    **Constraints**
    N/A
    **Range**
    - **host**: server security event
    - **container**: container security event
    - **serverless**: serverless security event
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListEventForensic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListEventForensic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "event_id": "value",
    "event_type": 1,
    "occur_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListEventForensic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  event_type
    integer    **Definition**
    Event type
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
    - **3027**: suspicious crontab task
    - **3029**: system protection disabled
    - **3030**: backup deletion
    - **3031**: suspicious registry operations
    - **3036**: container image blocking
    - **4002**: brute-force attack
    - **4004**: abnormal login
    - **4006**: invalid account
    - **4014**: account added
    - **4020**: password theft
    - **6002**: port scan
    - **6003**: server scan
    - **13001**: Kubernetes event deletion
    - **13002**: abnormal pod behavior
    - **13003**: user information enumeration
    - **13004**: cluster role binding
    - 11001: advanced threat event
  event_class_id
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
    - **honeypot_0001**: suspicious honeypot access
  support_download_file
    boolean    **Definition**
    Whether alarm source file download is supported.
    **Range**
    - **true**: supported
    - **false**: not supported
  malware_file_hash
    string    **Definition**
    Hash value of the malicious file. Currently, the value is sha256.
    **Range**
    N/A
  event_forensic_info.occur_time
    integer    **Definition**
    Occurrence time, accurate to milliseconds
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_path
    string    **Definition**
    File path.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_new_path
    string    **Definition**
    New File Path
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_name
    string    **Definition**
    File name.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_sha256
    string    **Definition**
    SHA256 value of the file.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_action
    string    **Definition**
    File action.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_operation
    integer    **Definition**
    File operation type.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_size
    integer    **Definition**
    File Size
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_hash
    string    **Definition**
    File hash. The current value is **sha256**.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_desc
    string    **Definition**
    File description.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].is_dir
    boolean    **Definition**
    Whether it is a directory.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_mtime
    integer    **Definition**
    Last file modification time (ms).
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_atime
    integer    **Definition**
    Last file access time (ms)
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_ctime
    integer    **Definition**
    Time when the file status last changed (ms)
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_alias
    string    **Definition**
    File alias.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_md5
    string    **Definition**
    File MD5 value.
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_type
    string    **Definition**
    File type
    **Range**
    N/A
  event_forensic_info.file_forensic_list.[N].file_key_word
    string    **Definition**
    File keyword.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_name
    string    **Definition**
    Process name.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_path
    string    **Definition**
    Process file path.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_pid
    integer    **Definition**
    Process ID.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_uid
    integer    **Definition**
    User ID associated with the process.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_gid
    integer    **Definition**
    Process group ID.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_egid
    integer    **Definition**
    Valid process group ID.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_euid
    integer    **Definition**
    Valid user ID of a process.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_username
    string    **Definition**
    Process username.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_cmdline
    string    **Definition**
    Process file command line.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_start_time
    integer    **Definition**
    Process start time
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].process_file_hash
    string    **Definition**
    Process file hash.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].ancestor_process_pid
    integer    **Definition**
    Grandparent process ID.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].ancestor_process_cmdline
    string    **Definition**
    Grandparent process command line.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].ancestor_process_path
    string    **Definition**
    Grandparent process path.
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].session_id
    integer    **Definition**
    Session ID
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].event_num
    integer    **Definition**
    Number of threat events
    **Range**
    N/A
  event_forensic_info.process_chain_forensic.[N].[N].type
    string    **Definition**
    Node Type
    **Range**
    - 0: process
    - 1: registry
    - 2: file
  event_forensic_info.network_forensic.local_address
    string    **Definition**
    Local IP address
    **Range**
    N/A
  event_forensic_info.network_forensic.local_port
    integer    **Definition**
    Local port
    **Range**
    N/A
  event_forensic_info.network_forensic.src_ip
    string    **Definition**
    Source IP address.
    **Range**
    N/A
  event_forensic_info.network_forensic.remote_address
    string    **Definition**
    Remote IP address (attacker IP address)
    **Range**
    N/A
  event_forensic_info.network_forensic.remote_port
    integer    **Definition**
    Remote Port
    **Range**
    N/A
  event_forensic_info.network_forensic.protocol
    string    **Definition**
    Protocol
    **Range**
    N/A
  event_forensic_info.network_forensic.app_protocol
    string    **Definition**
    Application-Layer Protocol
    **Range**
    N/A
  event_forensic_info.network_forensic.flow_direction
    string    **Definition**
    Traffic Direction
    **Range**
    N/A
  event_forensic_info.network_forensic.count
    integer    **Definition**
    Connections
    **Range**
    N/A
  event_forensic_info.network_forensic.first_time
    integer    **Definition**
    First connection time (ms)
    **Range**
    N/A
  event_forensic_info.network_forensic.last_time
    integer    **Definition**
    Last Connection Time (ms)
    **Range**
    N/A
  event_forensic_info.network_forensic.request_method
    string    **Definition**
    Request Methods
    **Range**
    N/A
  event_forensic_info.network_forensic.request_url
    string    **Definition**
    Request URL.
    **Range**
    N/A
  event_forensic_info.network_forensic.query_string
    string    **Definition**
    Query string
    **Range**
    N/A
  event_forensic_info.network_forensic.request_params
    string    **Definition**
    Request parameters.
    **Range**
    N/A
  event_forensic_info.network_forensic.request_header
    string    **Definition**
    Request header.
    **Range**
    N/A
  event_forensic_info.user_forensic.user_id
    integer    **Definition**
    User ID (UID).
    **Range**
    N/A
  event_forensic_info.user_forensic.user_gid
    integer    **Definition**
    User GID.
    **Range**
    N/A
  event_forensic_info.user_forensic.user_name
    string    **Definition**
    Username.
    **Range**
    N/A
  event_forensic_info.user_forensic.user_group_name
    string    **Definition**
    User group name.
    **Range**
    N/A
  event_forensic_info.user_forensic.user_home_dir
    string    **Definition**
    User home directory.
    **Range**
    N/A
  event_forensic_info.user_forensic.login_ip
    string    **Definition**
    User login IP address
    **Range**
    N/A
  event_forensic_info.user_forensic.service_type
    string    **Definition**
    Login Service Type
    **Range**
    N/A
  event_forensic_info.user_forensic.service_port
    integer    **Definition**
    Login service port.
    **Range**
    N/A
  event_forensic_info.user_forensic.login_mode
    integer    **Definition**
    Login mode.
    **Range**
    N/A
  event_forensic_info.user_forensic.login_last_time
    integer    **Definition**
    Last login time of a user.
    **Range**
    N/A
  event_forensic_info.user_forensic.login_fail_count
    integer    **Definition**
    Number of failed login attempts.
    **Range**
    N/A
  event_forensic_info.registry_forensic.reg_key
    string    **Definition**
    Registry key
    **Range**
    N/A
  event_forensic_info.registry_forensic.reg_value
    string    **Definition**
    Registry value
    **Range**
    N/A
  event_forensic_info.registry_forensic.reg_new_key
    string    **Definition**
    New key in the registry
    **Range**
    N/A
  event_forensic_info.registry_forensic.reg_op_type
    string    **Definition**
    Registry key/value operation type
    **Range**
    N/A
  event_forensic_info.abnormal_login_forensic.ip
    string    **Definition**
    IP
    **Range**
    N/A
  event_forensic_info.abnormal_login_forensic.user
    string    **Definition**
    User
    **Range**
    N/A
  event_forensic_info.abnormal_login_forensic.country
    string    **Definition**
    Country/Region
    **Range**
    N/A
  event_forensic_info.abnormal_login_forensic.sub_division
    string    **Definition**
    Province
    **Range**
    N/A
  event_forensic_info.abnormal_login_forensic.city
    string    **Definition**
    City
    **Range**
    N/A
  event_forensic_info.abnormal_login_forensic.city_id
    integer    **Definition**
    Login Source (Mapping Location Name)
    **Range**
    N/A
  event_forensic_info.container_forensic.container_id
    string    **Definition**
    Container ID
    **Range**
    N/A
  event_forensic_info.container_forensic.container_status
    string    **Definition**
    Container Status.
    **Range**
    N/A
  event_forensic_info.container_forensic.pod_uid
    string    **Definition**
    pod uid
    **Range**
    N/A
  event_forensic_info.container_forensic.pod_name
    string    **Definition**
    pod name
    **Range**
    N/A
  event_forensic_info.container_forensic.namespace
    string    **Definition**
    namespace
    **Range**
    N/A
  event_forensic_info.container_forensic.cluster_id
    string    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  event_forensic_info.container_forensic.cluster_name
    string    **Definition**
    Cluster name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  event_forensic_info.container_forensic.image_id
    string    **Definition**
    Image ID.
    **Range**
    N/A
  event_forensic_info.container_forensic.image_name
    string    **Definition**
    Image name.
    **Range**
    N/A
  event_forensic_info.container_forensic.priviledged
    boolean    **Definition**
    Privileged Container
    **Range**
    N/A
  event_forensic_info.container_forensic.pid_mode
    string    **Definition**
    Container PID Namespace Mode
    **Range**
    N/A
  event_forensic_info.container_forensic.ipc_mode
    string    **Definition**
    Container IPC Namespace Mode
    **Range**
    N/A
  event_forensic_info.container_forensic.network_mode
    string    **Definition**
    Container Network Namespace Mode
    **Range**
    N/A
  event_forensic_info.container_forensic.publish_allports
    boolean    **Definition**
    Open All Container Ports
    **Range**
    N/A
  event_forensic_info.container_forensic.capabilities
    string    **Definition**
    Container Capability
    **Range**
    N/A
  event_forensic_info.container_forensic.security_opts
    string    **Definition**
    Container Security Option
    **Range**
    N/A
  event_forensic_info.container_forensic.ports
    string    **Definition**
    Container Open Port
    **Range**
    N/A
  event_forensic_info.container_forensic.mounts
    string    **Definition**
    Container Mount Point
    **Range**
    N/A
  event_forensic_info.container_forensic.sys_call
    string    **Definition**
    System call
    **Range**
    N/A
  event_forensic_info.container_forensic.container_name
    string    **Definition**
    Container name.
    **Range**
    N/A
  event_forensic_info.malware_forensic.malware_family
    string    **Definition**
    Malware family.
    **Range**
    N/A
  event_forensic_info.malware_forensic.malware_name
    string    **Definition**
    Malware name
    **Range**
    N/A
  event_forensic_info.malware_forensic.malware_type
    string    **Definition**
    Malware type
    **Range**
    N/A
  event_forensic_info.malware_forensic.confidence
    integer    **Definition**
    Credibility
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.event
    integer    **Definition**
    Event
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.type
    integer    **Definition**
    Type.
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.owner
    string    **Definition**
    User
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.name
    string    **Definition**
    Command
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.run_interval
    string    **Definition**
    Running Interval
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.hash
    string    **Definition**
    hash
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.mtime
    string    **Definition**
    hash
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.description
    string    **Definition**
    Startup Items
    **Range**
    N/A
  event_forensic_info.auto_launch_forensic.path
    string    **Definition**
    Process file command line.
    **Range**
    N/A
  event_forensic_info.kernel_forensic_list.[N].read_addr
    integer    **Definition**
    Address
    **Range**
    N/A
  event_forensic_info.kernel_forensic_list.[N].syscall_num
    integer    **Definition**
    System call ID
    **Range**
    N/A
  event_forensic_info.kernel_forensic_list.[N].function
    string    **Definition**
    System function
    **Range**
    N/A
  event_forensic_info.kernel_forensic_list.[N].module
    string    **Definition**
    Kernel modules
    **Range**
    N/A
  event_forensic_info.kernel_forensic_list.[N].ext_info
    string    **Definition**
    Extended information.
    **Range**
    N/A
  event_forensic_info.geo_forensic.src_country
    string    **Definition**
    Source Country
    **Range**
    N/A
  event_forensic_info.geo_forensic.src_city
    string    **Definition**
    Source city.
    **Range**
    N/A
  event_forensic_info.geo_forensic.src_latitude
    integer    **Definition**
    Source Latitude
    **Range**
    N/A
  event_forensic_info.geo_forensic.src_longitude
    integer    **Definition**
    Source Longitude
    **Range**
    N/A
  event_forensic_info.geo_forensic.dest_country
    string    **Definition**
    Destination Country
    **Range**
    N/A
  event_forensic_info.geo_forensic.dest_city
    string    **Definition**
    Destination City
    **Range**
    N/A
  event_forensic_info.geo_forensic.dest_latitude
    integer    **Definition**
    Destination Latitude
    **Range**
    N/A
  event_forensic_info.geo_forensic.dest_longitude
    integer    **Definition**
    Destination Longitude
    **Range**
    N/A
  event_forensic_info.stack_forensic.attack_input_value
    string    **Definition**
    Attack Payload
    **Range**
    N/A
  event_forensic_info.stack_forensic.app_stack
    string    **Definition**
    Stack Information
    **Range**
    N/A
  event_forensic_info.stack_forensic.chk_probe
    integer    **Definition**
    Attack probe
    **Range**
    N/A
  event_forensic_info.stack_forensic.chk_rule
    integer    **Definition**
    Feature rule
    **Range**
    N/A
  event_forensic_info.stack_forensic.plugin_name
    integer    **Definition**
    Rule
    **Range**
    N/A
  event_forensic_info.image_block_forensic.type
    string    **Definition**
    Block type.
    **Range**
    N/A
  event_forensic_info.image_block_forensic.msg
    string    **Definition**
    Reason for Blocking
    **Range**
    N/A
  event_forensic_info.image_block_forensic.path
    string    **Definition**
    Path
    **Range**
    N/A
  event_forensic_info.image_block_forensic.image
    string    **Definition**
    Image name.
    **Range**
    N/A
  event_forensic_info.image_block_forensic.version
    boolean    **Definition**
    Image tag.
    **Range**
    N/A
  event_forensic_info.image_block_forensic.result
    string    **Definition**
    Blocking result
    **Range**
    N/A
  event_forensic_info.image_block_forensic.time
    string    **Definition**
    Occurred On
    **Range**
    N/A
  event_forensic_info.honey_forensic.[N].attack_ip
    string    **Definition**
    Attack source IP address
    **Range**
    N/A
  event_forensic_info.honey_forensic.[N].sandbox_name
    string    **Definition**
    Sandbox Name
    **Range**
    N/A
  event_forensic_info.honey_forensic.[N].service_name
    string    **Definition**
    Spoofing service
    **Range**
    N/A
  event_forensic_info.honey_forensic.[N].attack_type
    string    **Definition**
    Attack Type
    **Range**
    - probe: probe
    - invade: intrusion
  event_forensic_info.honey_forensic.[N].attack_method_desc
    string    **Definition**
    Attack methods
    **Range**
    N/A
  event_forensic_info.honey_forensic.[N].attack_desc
    string    **Definition**
    Attack behavior
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "event_class_id": "av_1008",
  "event_forensic_info": {
    "network_forensic": {
      "count": 1,
      "first_time": 1615564800000,
      "last_time": 1615564800000,
      "local_address": "1.1.1.1",
      "local_port": 0,
      "remote_address": "1.1.1.3",
      "remote_port": 0,
      "src_ip": "1.1.1.2"
    },
    "occur_time": 1615564800000
  },
  "event_type": 1001,
  "malware_file_hash": "d36b44b1cd6d5767f788ba326",
  "support_download_file": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
