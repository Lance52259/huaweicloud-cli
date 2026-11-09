# ShowVulReportData

This API is used to export the detailed vulnerability report in PDF format in the server view.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/report/data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
    required    string    body    **Definition**
    Handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**: unhandled.
    - **handled**: handled.
    **Default Value**
    N/A
  --asset_value
    optional    string    body    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**: important asset
    - **common**: common asset
    - **test**: test asset
    **Default Value**
    N/A
  --group_name
    optional    string    body    **Definition**
    Server group name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --host_ids.[N]
    optional    array<string>    body    **Definition**
    Host ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --host_ip
    optional    string    body    **Definition**
    Server IP address.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --host_name
    optional    string    body    **Definition**
    Server name
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --severity_level
    optional    string    body    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **High**: high
    - **Medium**: medium
    - **Low**: low
    - **Security**: security
    **Default Value**
    N/A
  --status
    optional    string    body    **Definition**
    Server vulnerability status.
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

Run `hcloud HSS ShowVulReportData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowVulReportData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_value": "string",
    "group_name": "string",
    "handle_status": "string",
    "host_ids": [
      {}
    ],
    "host_ip": "string",
    "host_name": "string",
    "severity_level": "string",
    "status": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowVulReportData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sumary.vul_num_repair_necessity
    integer    **Definition**
    Number of urgently fixed vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 1000000
  summary.vul_num_repair_necessity
    integer    **Definition**
    Number of fixed emergency vulnerabilities.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.vul_num_unfixed
    integer    **Definition**
    Number of vulnerabilities that have not been fixed.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.vul_num_linux
    integer    **Definition**
    Number of Linux vulnerabilities.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.vul_num_windows
    integer    **Definition**
    Number of Windows vulnerabilities.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.vul_num_web_cms
    integer    **Definition**
    Number of web-cms vulnerabilities.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.vul_num_app
    integer    **Definition**
    Application vulnerability
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.host_num_risk
    integer    **Definition**
    Number of unsafe servers
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.host_num_high_risk
    integer    **Definition**
    Number of servers with high risks.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.host_num_medium_risk
    integer    **Definition**
    Number of servers with medium risks.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.host_num_low_risk
    integer    **Definition**
    Number of servers with low risks
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.affect_asset_num_important
    integer    **Definition**
    Number of affected critical assets
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.affect_asset_num_common
    integer    **Definition**
    Number of affected general assets
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  summary.affect_asset_num_test
    integer    **Definition**
    Number of affected test assets
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  hosts.[N].host_name
    string    **Definition**
    Server name
    **Range**
    Length: 1 to 256 characters
  hosts.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    Length: 1 to 64 characters
  hosts.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    Length: 0 to 128 characters
  hosts.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  hosts.[N].severity_level
    string    **Definition**
    Risk level.
    **Range**
    - **Critical**: critical
    - **High**: high-risk
    - **Medium**: medium-risk
    - **Low**: low-risk
  hosts.[N].vul_total_num
    integer    **Definition**
    Number of vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 10000000
  hosts.[N].host_id
    string    **Definition**
    Host ID.
    **Range**
    Length: 1 to 128 characters
  vulnerabilities.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    Length: 0 to 256 characters
  vulnerabilities.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  vulnerabilities.[N].type
    string    **Definition**
    Vulnerability type.
    **Range**
    - **linux_vul**: Linux vulnerability.
    - **windows_vul**: Windows vulnerability.
    - **web_cms**: Web-CMS vulnerability.
    - **app_vul**: application vulnerability.
  vulnerabilities.[N].cve_list.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    Length: 1 to 32 characters
  vulnerabilities.[N].cve_list.[N].cvss
    number    **Definition**
    CVSS score.
    **Range**
    Minimum value: 0; maximum value: 10
  vulnerabilities.[N].repair_priority
    string    **Definition**
    Fixing priority.
    **Range**
    
    - **Critical**: critical
    - **High**: high
    - **Medium**: medium
    - **Low**: low
  vulnerabilities.[N].host_num
    integer    **Definition**
    Number of affected servers.
    **Range**
    Minimum value: 0; maximum value: 20000
  vulnerabilities.[N].host_id_list.[N]
    array<string>    **Definition**
    Host ID.
    **Range**
    Length: 1 to 128 characters
  report_create_time
    integer    **Definition**
    Report generation time.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  vulnerability_total_count
    integer    **Definition**
    Total number of vulnerabilities.
    **Range**
    Minimum value: 0; maximum value: 10000000
  host_total_count
    integer    **Definition**
    Total number of servers.
    **Range**
    Minimum value: 0; maximum value: 20000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_total_count": 23,
  "hosts": [
    {
      "host_id": "cf2f2f7d-48be-45a0-ad6f-5a89e62c4677",
      "host_name": "00693117",
      "private_ip": "192.168.0.246",
      "public_ip": "192.168.0.246",
      "scan_time": 253,
      "severity_level": "High",
      "vul_total_num": 1
    }
  ],
  "report_create_time": 1755570076030,
  "summary": {
    "affect_asset_num_common": 0,
    "affect_asset_num_important": 1,
    "affect_asset_num_test": 0,
    "host_num_high_risk": 1,
    "host_num_low_risk": 1,
    "host_num_medium_risk": 1,
    "host_num_risk": 1,
    "vul_num_app": 1,
    "vul_num_linux": 1,
    "vul_num_repair_necessity": 0,
    "vul_num_unfixed": 1,
    "vul_num_web_cms": 0,
    "vul_num_windows": 0
  },
  "vulnerabilities": [
    {
      "cve_list": [
        {
          "cve_id": "CVE-2024-50602",
          "cvss": 5
        }
      ],
      "host_id_list": [
        "cf2f2f7d-48be-45a0-ad6f-5a89e62c4677"
      ],
      "host_num": 1,
      "repair_priority": "High",
      "scan_time": 1755139626431,
      "type": "linux_vul",
      "vul_name": "HCE2-SA-2025-0089 An update for expat is now available for HCE 2.0"
    }
  ],
  "vulnerability_total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
