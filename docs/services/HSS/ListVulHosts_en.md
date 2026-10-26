# ListVulHosts

This API is used to query the servers affected by a vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    **Definition**
    Vulnerability type to be queried.
    **Constraints**
    N/A
    **Range**
    - **linux_vul**: Linux vulnerability
    - **windows_vul**: windows vulnerability
    - **web_cms**: Web-CMS vulnerability
    - **app_vul**: application vulnerability
     - **urgent_vul**: emergency vulnerability
    
    **Default Value**
    N/A
  --vul_id
    required    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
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
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --cluster_name
    optional    string    query    **Definition**
    Cluster name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --container_name
    optional    string    query    **Definition**
    Container name (valid in container scenarios).
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --group_name
    optional    string    query    **Definition**
    Server group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    
    **Default Value**
    N/A
  --handle_status
    optional    string    query    **Definition**
    Vulnerability handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **handled**
    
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
  --is_affect_business
    optional    boolean    query    **Definition**
    Whether services are affected.
    **Constraints**
    N/A
    **Range**
    - **true**: Services are affected.
    - **false**: Services are not affected.
    
    **Default Value**
    N/A
  --is_container
    optional    boolean    query    **Definition**
    Whether it is the container scenario.
    **Constraints**
    N/A
    **Range**
    - **true**: container scenario
    - **false**: non-container scenario
    
    **Default Value**
    false
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --max_scan_time
    optional    integer    query    **Definition**
    Maximum start time of a scan task (valid in container scenarios).
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2^63-1
    **Default Value**
    N/A
  --min_scan_time
    optional    integer    query    **Definition**
    Minimum start time of a scan task (valid in container scenarios).
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2^63-1
    **Default Value**
    N/A
  --node_type
    optional    string    query    **Definition**
    Node type.
    **Constraints**
    N/A
    **Range**
    - **cce**: CCE node
    - **not_cce**: non-CCE node
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --repair_priority
    optional    string    query    **Definition**
    Fixing priority.
    **Constraints**
    N/A
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
    
    You can use commas (,) to separate multiple values.
    **Default Value**
    N/A
  --severity_level
    optional    string    query    **Definition**
    Severity (risk level).
    **Constraints**
    N/A
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console. 
    
    You can use commas (,) to separate multiple values.
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Vulnerability status.
    **Constraints**
    N/A
    **Range**
    - **vul_status_unfix**: not handled
    - **vul_status_ignored**: ignored
    - **vul_status_verified**: verification in progress
    - **vul_status_fixing**: fixing
    - **vul_status_fixed**: fixed
    - **vul_status_reboot**: fixed and pending restart
    - **vul_status_failed**: fix failed
    - **vul_status_fix_after_reboot**: Restart the server and try again.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHosts --skeleton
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
    "cluster_id": "value",
    "cluster_name": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "handle_status": "value",
    "host_ip": "value",
    "host_name": "value",
    "is_affect_business": true,
    "is_container": true,
    "limit": 1,
    "max_scan_time": 1,
    "min_scan_time": 1,
    "node_type": "value",
    "offset": 1,
    "repair_priority": "value",
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Number of affected cloud servers.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].host_id
    string    **Definition**
    ID of the server affected by a vulnerability.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID of a server.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].repair_necessity
    string    **Definition**
    Repair urgency.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].severity_level
    string    **Definition**
    Severity.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].host_name
    string    **Definition**
    Name of an affected server.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].host_ip
    string    **Definition**
    IP address of an affected server.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].cve_num
    integer    **Definition**
    Number of vulnerability CVEs.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].cve_id_list.[N]
    array<string>    **Definition**
    CVE ID of a vulnerability.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].status
    string    **Definition**
    Vulnerability status.
    **Range**
    - **vul_status_unfix**: not fixed
    - **vul_status_ignored**: ignored
    - **vul_status_verified**: verification in progress
    - **vul_status_fixing**: fixing
    - **vul_status_fixed**: fixed
    - **vul_status_reboot**: fixed and pending restart
    - **vul_status_failed**: fix failed
    - **vul_status_fix_after_reboot**: Restart the server and try again.
  data_list.[N].remark
    string    **Definition**
    Handling remarks.
    **Range**
    The value can contain 1 to 65,535 characters.
  data_list.[N].repair_cmd
    string    **Definition**
    Command line to be executed to fix the vulnerability. (This field is available only for Linux vulnerabilities.)
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].version
    string    **Definition**
    Edition of a quota bound to a server.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].app_path
    string    **Definition**
    Path of the application software. (This field is available only for application vulnerabilities.)
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].is_affect_business
    boolean    **Definition**
    Whether services are affected.
    **Range**
    - **true**: Services are affected.
    - **false**: Services are not affected.
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].group_name
    string    **Definition**
    Server group name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].group_id
    string    **Definition**
    Server group ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].os_type
    string    **Definition**
    OS type.
    **Range**
    - Linux
    - Windows
  data_list.[N].os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].os_version
    string    **Definition**
    OS version.
    **Range**
    The value can contain 1 to 255 characters.
  data_list.[N].os_kernel
    string    **Definition**
    OS kernel.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
    **Default Value**
    N/A
  data_list.[N].first_scan_time
    integer    **Definition**
    First scan time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].scan_time
    integer    **Definition**
    Scan time, in ms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].failed_reason
    string    **Definition**
    Cause of fix failure.
    **Range**
    The value can contain 1 to 65,535 characters.
  data_list.[N].support_restore
    boolean    **Definition**
    Whether data can be rolled back to the backup created when the vulnerability is fixed.
    **Range**
    - **true**: Rollback is allowed.
    - **false**: Rollback is not allowed.
  data_list.[N].backup_name
    string    **Definition**
    Backup name.
    **Range**
    The value contains 1 to 2,048 characters.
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
  data_list.[N].disabled_operate_types.[N].operate_type
    string    **Definition**
    Operation type.
    **Range**
    - **ignore**: ignore
    - **not_ignore**: unignore
    - **immediate_repair**: fix
    - **manual_repair**: manual fix
    - **verify**
    - **add_to_whitelist**
  data_list.[N].disabled_operate_types.[N].reason
    string    **Definition**
    Reason why an operation cannot be performed.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].repair_priority
    string    **Definition**
    Fixing priority. Its value can be**:
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
  data_list.[N].node_type
    string    **Definition**
    Node type.
    **Constraints**
    N/A
    **Range**
    - **cce**: CCE node
    - **not_cce**: non-CCE node
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
      "agent_status": "online",
      "app_path": "/root/apache-tomcat-8.5.15/bin/bootstrap.jar",
      "asset_value": "common",
      "backup_name": "test",
      "cve_id_list": [
        "CVE-2022-1664"
      ],
      "cve_num": 1,
      "disabled_operate_types": [
        {
          "operate_type": "immediate_repair",
          "reason": "The kernel vulnerability of CCE container node cannot be automatically fixed."
        }
      ],
      "failed_reason": "test",
      "first_scan_time": 1781536920340,
      "group_id": "d9327506-5282-3017-9077-e385eacca1af",
      "group_name": "test",
      "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "host_ip": "xxx.xxx.xxx.xxx",
      "host_name": "ecs",
      "host_status": "ACTIVE",
      "is_affect_business": false,
      "node_type": "not_cce",
      "os_kernel": "3.10.0-514.44.5.10.h254.x86_64",
      "os_name": "EulerOS",
      "os_type": "Linux",
      "os_version": "2.3",
      "private_ip": "192.168.0.25",
      "repair_cmd": "zypper update update-alternatives",
      "repair_priority": "Critical",
      "scan_time": 1784040352038,
      "severity_level": "Critical",
      "status": "vul_status_ignored",
      "support_restore": true,
      "version": "hss.version.enterprise"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
