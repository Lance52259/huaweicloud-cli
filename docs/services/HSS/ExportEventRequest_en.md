# ExportEventRequest

This API is used to request for exporting intrusion events.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/event/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --event_id
    required    string    query    **Definition**
    Case code.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
    optional    integer    query    **Definition**
    Customized start time of a segment. The timestamp is accurate to milliseconds. The end_time should be no more than two days earlier than the begin_time. This parameter is mutually exclusive with the queried duration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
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
    optional    integer    query    **Definition**
    Customized end time of a query time range. The timestamp is accurate to milliseconds. The end_time should be no more than two days earlier than the begin_time. This parameter is mutually exclusive with the queried duration.
    **Constraints**
    N/A
    **Range**
    N/A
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
    
    **Default Value**
    N/A
  --event_id_list
    optional    array<string>    query    **Definition**
    Alarm ID set.
    **Constraints**
    N/A
    **Range**
    N/A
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
  --event_type
    optional    integer    query    **Definition**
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
  --event_types
    optional    array<integer>    query    **Definition**
    Event type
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
  --export_size
    optional    integer    query    **Definition**
    Quantity
    **Constraints**
    N/A
    **Range**
    N/A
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
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --last_days
    optional    integer    query    **Definition**
    Number of days to be queried. This parameter is manually exclusive with **begin_time** and **end_time**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    N/A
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
    optional    array<string>    query    **Definition**
    Event tag list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --[N].[N]
    optional    array<string>    body    **Definition**
    Export data table header details.
    **Constraints**
    The table header information must be in the following format: [[Field1,ColumnHeader1],[Field2,ColumnHeader2],[Field3,ColumnHeader3]]
    **Range**
    You can select some or all of the following values to form the table header information:
    All assets have the following fields:
    - **host_name**: server name
    - **host_ip**: server IP address
    Fields specific to other asset categories:
    - users
      - **user_name**: username
      - **login_permission**: whether the user has the login permission
      - **root_permission**: whether the user has the root permission
      - **user_group_name**: user group
      - **user_home_dir**: user directory
      - **shell**: shell started by the user
      - **recent_scan_time**: last scan time
      - **first_scan_time**: first scan time
      - **container_id**: container ID
      - **container_name**: container name
    - auto_launch
      - **name**: name
      - **type**: type
      - **path**: file path
      - **hash**: file hash
      - **run_user**: The user who runs it.
      - **recent_scan_time**: last scan time
      - **container_id**: container ID
      - **container_name**: container name
    - database
    - web_cms
    - web_service
      - **name**: software name
      - **version**: software version
      - **install_path**: installation path
      - **config_path**: configuration file path
      - **uid**: user ID
      - **mode**: software file permission
      - **pid**: software process ID
      - **proc_path**: software process path
      - **record_time**: scan time
      - **container_id**: container ID
      - **container_name**: container name
    - jar_package
      - **name**: name
      - **file_name**: file name
      - **catalogue**: category
      - **file_type**: file type
      - **version**: version
      - **path**: file path
      - **hash**: file hash
      - **uid**: user ID
      - **gid**: user group ID
      - **mode**: file permission
      - **pid**: process ID
      - **proc_path**: process path
      - **is_embedded**: whether the JAR package is an inner-layer JAR package
      - **package_path**: path of the outer JAR package
      - **record_time**: scan time
      - **container_id**: container ID
      - **container_name**: container name
    - port
      - **port_status**: whether the port needs to be processed
      - **port**: port number
      - **type**: type
      - **pid**: process ID
      - **path**: program file path
      - **laddr**: listening IP address
      - **container_id**: container ID
      - **container_name**: container name
    - process
      - **process_path**: process path
      - **launch_params**: startup parameter
      - **launch_time**: startup time
      - **user_name**: The user who runs it.
      - **run_permission**: execution permission
      - **process_pid**: process ID
      - **hash**: file hash
      - **container_id**: container ID
      - **container_name**: container name
    - web_framework
      - **name**: name
      - **file_name**: file name
      - **catalogue**: category
      - **file_type**: file type
      - **version**: version
      - **path**: file path
      - **hash**: file hash
      - **uid**: user ID
      - **gid**: user group ID
      - **mode**: file permission
      - **pid**: process ID
      - **proc_path**: process path
      - **record_time**: scan time
      - **container_id**: container ID
      - **container_name**: container name
    - web_site
      - **domain**: external domain name
      - **port**: external port number
      - **url_path**: URL path
      - **path**: web directory
      - **mode**: web directory file permission
      - **uid**: user ID
      - **record_time**: scan time
      - **is_https**: whether HTTPS is used
      - **pid**: process ID
      - **cert_issuer**: SSL certificate issuer
      - **cert_user**: SSL certificate user
      - **cert_issue_time**: SSL certificate issuance time
      - **cert_expired_time**: SSL certificate expiration time
      - **container_id**: container ID
      - **container_name**: container name
    - app
      - **app_name**: software name
      - **version**: version number
      - **update_time**: update time
      - **recent_scan_time**: last scan time
      - **container_id**: container ID
      - **container_name**: container name
    - kernel_module
      - **name**: name
      - **version**: version
      - **srcversion**: source code version
      - **desc**: description
      - **path**: file path
      - **size**: file size
      - **mode**: file permission
      - **uid**: user ID
      - **ctime**: file creation time
      - **mtime**: last modification time
      - **hash**: file hash
      - **record_time**: scan time
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportEventRequest --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportEventRequest --skeleton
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
    "begin_time": 1,
    "category": "value",
    "cluster_id": "value",
    "container_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "event_class_ids": [
      "value1"
    ],
    "event_id": "value",
    "event_id_list": [
      "value1"
    ],
    "event_name": "value",
    "event_type": 1,
    "event_types": [
      "value1"
    ],
    "export_size": 1,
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
hcloud HSS ExportEventRequest --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  record_total_num
    integer    **Definition**
    Total number of exported records.
    **Range**
    N/A
  task_id
    string    **Definition**
    Export task ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "record_total_num": 1,
  "task_id": "asdwwqdtut01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
