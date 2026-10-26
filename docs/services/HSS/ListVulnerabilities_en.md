# ListVulnerabilities

This API is used to query the list of detected vulnerabilities.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_value
    optional    string    query    **Definition**
    Asset importance of a server with vulnerabilities.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    
    **Default Value**
    N/A
  --cve_id
    optional    string    query    **Definition**
    CVE ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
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
    The group that a server with vulnerabilities belongs to.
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
  --label_list
    optional    string    query    **Definition**
    Vulnerability tag.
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
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
      - **app_vul**: application vulnerabilities
    
    **Default Value**
    **linux_vul** (Linux vulnerabilities are queried by default.)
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

Run `hcloud HSS ListVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulnerabilities --skeleton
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
    "cve_id": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "handle_status": "value",
    "label_list": "value",
    "limit": 1,
    "node_type": "value",
    "offset": 1,
    "repair_priority": "value",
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
hcloud HSS ListVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of vulnerabilities.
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
    Necessity of fixing a vulnerability.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
      - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
      - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].severity_level
    string    **Definition**
    Vulnerability risk level.
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].host_num
    integer    **Definition**
    Number of affected servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].unhandle_host_num
    integer    **Definition**
    Number of unhandled servers, excluding ignored and fixed servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].scan_time
    integer    **Definition**
    Latest scan time, in ms.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].solution_detail
    string    **Definition**
    Vulnerability fixing guide.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].url
    string    **Definition**
    URL link.
    **Range**
    The value can contain 0 to 2,083 characters.
  data_list.[N].description
    string    **Definition**
    Vulnerability description.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].type
    string    **Definition**
    Vulnerability type.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
      - **app_vul**: application vulnerabilities
  data_list.[N].host_id_list.[N]
    array<string>    **Definition**
    ID of a server where the vulnerability can be handled.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].cve_list.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].cve_list.[N].cvss
    number    **Definition**
    CVSS score.
    **Range**
    Value range: 0 to 10
  data_list.[N].patch_url
    string    **Definition**
    Patch address.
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
  data_list.[N].hosts_num.important
    integer    **Definition**
    Number of important servers.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].hosts_num.common
    integer    **Definition**
    Number of common servers.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].hosts_num.test
    integer    **Definition**
    Number of test servers.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].repair_success_num
    integer    **Definition**
    Number of successful fixes.
    **Range**
    The value range is 0 to 1,000,000.
  data_list.[N].fixed_num
    integer    **Definition**
    Number of fixes.
    **Range**
    The value ranges from 0 to 1,000,000.
  data_list.[N].ignored_num
    integer    **Definition**
    Number of ignored items.
    **Range**
    The value ranges from 0 to 1,000,000.
  data_list.[N].verify_num
    integer    **Definition**
    Number of verifications.
    **Range**
    The value range is 0 to 1,000,000.
  data_list.[N].repair_priority_list.[N].repair_priority
    string    **Definition**
    Fixing priority.
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
  data_list.[N].repair_priority_list.[N].host_num
    integer    **Definition**
    Number of servers corresponding to the current fixing priority.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "description": "It was discovered that FreeType did not correctly handle certain malformed font files. If a user were tricked into using a specially crafted font file, a remote attacker could cause FreeType to crash, or possibly execute arbitrary code.",
      "host_id_list": [
        "caa958ad-a481-4d46-b51e-6861b8864515"
      ],
      "host_num": 1,
      "repair_necessity": "Critical",
      "repair_priority_list": [
        {
          "host_num": 0,
          "repair_priority": "Critical"
        },
        {
          "host_num": 0,
          "repair_priority": "High"
        },
        {
          "host_num": 1,
          "repair_priority": "Medium"
        },
        {
          "host_num": 0,
          "repair_priority": "Low"
        }
      ],
      "scan_time": 1661752185836,
      "severity_level": "Critical",
      "solution_detail": "To upgrade the affected software",
      "type": "linux_vul",
      "unhandle_host_num": 0,
      "url": "https://ubuntu.com/security/CVE-2022-27405",
      "vul_id": "USN-5528-1",
      "vul_name": "USN-5528-1: FreeType vulnerabilities"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
