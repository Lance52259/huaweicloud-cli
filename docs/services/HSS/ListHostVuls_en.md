# ListHostVuls

This API is used to query the vulnerability information about a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/host/{{host_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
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
  --excluded_label_list
    optional    string    query    **Definition**
    Vulnerability labels to be deselected. (Use commas [,] to separate multiple labels.)
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --label_list
    optional    string    query    **Definition**
    Vulnerability label. (Use commas [,] to separate multiple labels.)
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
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
    The default value is **0**.
  --repair_priority
    optional    string    query    **Definition**
    Vulnerability fixing priority.
    **Constraints**
    N/A
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
    
    **Default Value**
    N/A
  --severity_level
    optional    string    query    **Definition**
    Risk level.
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
    - **vul_status_unfix**: not fixed
    - **vul_status_ignored**: ignored
    - **vul_status_verified**: verification in progress
    - **vul_status_fixing**: fixing
    - **vul_status_fixed**: fixed
    - **vul_status_reboot**: fixed and pending restart
    - **vul_status_failed**: fix failed
    - **vul_status_fix_after_reboot**: Restart the server and try again.
    
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Vulnerability type to be queried.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
    
    **Default Value**
    **linux_vul**: Linux vulnerabilities
  --vul_id
    optional    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListHostVuls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHostVuls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "excluded_label_list": "value",
    "handle_status": "value",
    "is_affect_business": true,
    "label_list": "value",
    "limit": 1,
    "offset": 1,
    "repair_priority": "value",
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHostVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of vulnerabilities on a server.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].label_list.[N]
    array<string>    **Definition**
    Vulnerability tag.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].repair_necessity
    string    **Definition**
    Repair urgency.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].type
    string    **Definition**
    Type
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
  data_list.[N].app_list.[N].app_name
    string    **Definition**
    Name
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].app_list.[N].app_version
    string    **Definition**
    Version.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].app_list.[N].upgrade_version
    string    **Definition**
    Version that the software with vulnerability needs to be upgraded to
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].app_list.[N].app_path
    string    **Definition**
    Path of the application software (This field is available only for application vulnerabilities.)
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].severity_level
    string    **Definition**
    Severity.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].solution_detail
    string    **Definition**
    Solution.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].url
    string    **Definition**
    URL.
    **Range**
    The value can contain 0 to 2,048 characters.
  data_list.[N].description
    string    **Definition**
    Vulnerability description.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].repair_cmd
    string    **Definition**
    Fix command.
    **Range**
    The value can contain 1 to 256 characters.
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
  data_list.[N].repair_success_num
    integer    **Definition**
    Number of times that the vulnerability has been fixed by HSS on the entire network.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  data_list.[N].cve_list.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].cve_list.[N].cvss
    number    **Definition**
    CVSS score.
    **Range**
    Minimum value: **0**; Maximum value: **10**
  data_list.[N].is_affect_business
    boolean    **Definition**
    Whether services are affected.
    **Range**
    - **true**: Services are affected.
    - **false**: Services are not affected.
  data_list.[N].first_scan_time
    integer    **Definition**
    First scan time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].app_name
    string    **Definition**
    Software name (of an application vulnerability or emergency vulnerability).
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].app_path
    string    **Definition**
    Application vulnerability software path.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].version
    string    **Definition**
    Server quota.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].support_restore
    boolean    **Definition**
    Whether data can be rolled back to the backup created when the vulnerability is fixed.
    **Range**
    - **true**: Rollback is allowed.
    - **false**: Rollback is not allowed.
  data_list.[N].disabled_operate_types.[N].operate_type
    string    **Definition**
    Operation type.
    **Range**
    - **ignore**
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
    Fixing priority.
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
  data_list.[N].software_version
    string    **Definition**
    Current and fixed software information in Linux.
    **Range**
    The value contains 1 to 2,048 characters.
  data_list.[N].backup_name
    string    **Definition**
    Backup name.
    **Range**
    The value contains 1 to 2,048 characters.
  data_list.[N].failed_reason
    string    **Definition**
    Cause of fix failure.
    **Range**
    The value can contain 1 to 65,535 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_list": [
        {
          "app_name": "Apache Log4j API(Apache Log4j API)",
          "app_path": "/CloudResetPwdUpdateAgent/lib/log4j-api-2.8.2.jar",
          "app_version": "2.8.2",
          "upgrade_version": "2.8.3"
        },
        {
          "app_name": "Apache Log4j Core(Apache Log4j Core)",
          "app_path": "/CloudResetPwdUpdateAgent/lib/log4j-api-2.8.2.jar",
          "app_version": "2.8.2",
          "upgrade_version": "2.8.3"
        }
      ],
      "app_name": "Apache Log4j API(Apache Log4j API)",
      "app_path": "/CloudResetPwdUpdateAgent/lib/log4j-api-2.8.2.jar",
      "cve_list": [
        {
          "cve_id": "CVE-2021-45046",
          "cvss": 9
        }
      ],
      "description": "It was found that the fix for address CVE-2021-44228 in Apache Log4j 2.15.0 was incomplete in some non-default configurations. This could allow attackers with control over Thread Context Map (MDC) input data when the logging configuration uses a non-default Pattern Layout with either a Context Lookup (for example, $${ctx:loginId}) or a Thread Context Map pattern (%X, %mdc, or %MDC) to craft malicious input data using a JNDI Lookup pattern, leading to information leakage and remote code execution in some environments. Log4j 2.16.0 (Java 8) and 2.12.2 (Java 7) fix this issue by removing support for the message search mode and disabling the JNDI function by default.",
      "disabled_operate_types": [
        {
          "operate_type": "immediate_repair",
          "reason": "The kernel vulnerability of CCE container node cannot be automatically fixed."
        }
      ],
      "first_scan_time": 1688956612533,
      "is_affect_business": true,
      "label_list": [],
      "repair_cmd": "yum update tcpdump",
      "repair_necessity": "Critical",
      "repair_success_num": 3,
      "scan_time": 1690469489713,
      "severity_level": "Critical",
      "solution_detail": "The official fixing suggestions for this vulnerability have been released. You can click the link to fix the vulnerability according to the suggestions.\nhttps://logging.apache.org/log4j/2.x/security.html\nFor details about the patch for this vulnerability, visit the following website:\nhttps://www.oracle.com/security-alerts/cpujan2022.html\nFor details about unofficial fixing suggestions for this vulnerability, visit the following website:\nhttp://www.openwall.com/lists/oss-security/2021/12/14/4\nhttps://www.intel.com/content/www/us/en/security-center/advisory/intel-sa-00646.html\nhttps://tools.cisco.com/security/center/content/CiscoSecurityAdvisory/cisco-sa-apache-log4j-qRuKNEbd\nhttp://www.openwall.com/lists/oss-security/2021/12/15/3\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-661247.pdf\nhttps://www.kb.cert.org/vuls/id/930724\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-714170.pdf\nhttps://www.debian.org/security/2021/dsa-5022\nhttps://www.oracle.com/security-alerts/alert-cve-2021-44228.html\nhttps://psirt.global.sonicwall.com/vuln-detail/SNWLID-2021-0032\nhttp://www.openwall.com/lists/oss-security/2021/12/18/1\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-397453.pdf\nhttps://cert-portal.siemens.com/productcert/pdf/ssa-479842.pdf\nhttps://lists.fedoraproject.org/archives/list/package-announce@lists.fedoraproject.org/message/EOKPQGV24RRBBI4TBZUDQMM4MEH7MXCY/\nhttps://lists.fedoraproject.org/archives/list/package-announce@lists.fedoraproject.org/message/SIG7FZULMNK2XF6FZRU4VWYDQXNMUGAJ/\nThe vulnerability exploitation/POC of this vulnerability has been exposed. You can verify the vulnerability by referring to the following link:\nhttps://github.com/X1pe0/Log4J-Scan-Win\nhttps://github.com/cckuailong/Log4j_CVE-2021-45046\nhttps://github.com/BobTheShoplifter/CVE-2021-45046-Info\nhttps://github.com/tejas-nagchandi/CVE-2021-45046\nhttps://github.com/pravin-pp/log4j2-CVE-2021-45046\nhttps://github.com/mergebase/log4j-samples\nhttps://github.com/lukepasek/log4jjndilookupremove\nhttps://github.com/ludy-dev/cve-2021-45046\nhttps://github.com/lijiejie/log4j2_vul_local_scanner\nhttps://github.com/CaptanMoss/Log4Shell-Sandbox-Signature\nhttps://github.com/taise-hub/log4j-poc",
      "status": "vul_status_unfix",
      "support_restore": true,
      "type": "app_vul",
      "url": "[\"https://www.oracle.com/security-alerts/cpujan2022.html\"]",
      "version": "hss.version.wtp",
      "vul_id": "HCVD-APP-CVE-2021-45046",
      "vul_name": "CVE-2021-45046"
    }
  ],
  "total_num": 31
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
