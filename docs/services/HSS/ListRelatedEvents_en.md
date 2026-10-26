# ListRelatedEvents

This API is used to query the alarms associated with an alarm event.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/related-events`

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
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
  --event_id
    required    string    query    **Definition**
    Event ID
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --occur_time
    required    integer    query    **Definition**
    Event occurrence time.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRelatedEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRelatedEvents --skeleton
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
    "limit": 1,
    "occur_time": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRelatedEvents --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].event_name
    string    **Definition**
    Event name.
    **Range**
    The value can contain 1 to 256 characters.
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
  data_list.[N].event_id
    string    **Definition**
    Event ID.
    **Range**
    The value can contain 1 to 64 characters.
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
  data_list.[N].severity
    string    Threat level. The options are as follows:
    - **Security**
      - **Low**
      - **Medium**
      - **High**
    - **Critical**
  data_list.[N].abstract
    string    **Definition**
    Alarm summary.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].event_abstract
    string    **Definition**
    Alarm summary.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].similiar_type
    string    **Definition**
    Similar type
    **Range**
    The value can contain 0 to 128 characters.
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
    Handling account information
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].memo
    string    **Definition**
    Handling remarks
    **Range**
    The value contains 1 to 2,048 characters.
  data_list.[N].handle_time
    integer    **Definition**
    Handling time, in milliseconds. This parameter is available only for handled alarms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "abstract": "xxx",
      "event_abstract": "xxx",
      "event_class_id": "container_1001",
      "event_id": "xxx",
      "event_name": "1001",
      "event_type": 1001,
      "handle_method": "mark_as_handled",
      "handle_time": 1,
      "handler": "xxx",
      "memo": "xxx",
      "severity": "Security",
      "similiar_type": "xxx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
