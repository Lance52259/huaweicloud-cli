# ListVulScanTaskHost

This API is used to query the list of servers corresponding to a vulnerability scan task.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/scan-task/{{task_id}}/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    **Definition**
    Vulnerability scan task ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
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
  --scan_status
    optional    string    query    **Definition**
    Vulnerability scan task status.
    **Constraints**
    N/A
    **Range**
    - **scanning**: scanning
    - **success**: The scan succeeded.
    - **failed**: The scan failed.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulScanTaskHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulScanTaskHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "scan_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulScanTaskHost --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].host_id
    string    **Definition**
    Host ID
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_name
    string    **Definition**
    Host Name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].private_ip
    string    **Definition**
    Private IP Address
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].asset_value
    string    **Definition**
    Server asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].scan_status
    string    **Definition**
    Server scan status.
    **Range**
    - **scanning**: scanning
    - **success**: The scan succeeded.
    - **failed**: The scan failed.
  data_list.[N].failed_reasons.[N].vul_type
    string    **Definition**
    Types of the vulnerabilities you want to scan.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
  data_list.[N].failed_reasons.[N].failed_reason
    string    **Definition**
    Cause of the scanning failure.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].vul_scan_details.[N].vul_type
    string    **Definition**
    Types of the vulnerabilities you want to scan.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
  data_list.[N].vul_scan_details.[N].status
    string    **Definition**
    Vulnerability scan status of the specified type.
    **Range**
    - **scanning**: scanning
    - **success**: The scan succeeded.
    - **failed**: The scan failed.
  data_list.[N].vul_scan_details.[N].failed_reason
    string    **Definition**
    Reason why a scan failed. This field is available only if a type of vulnerabilities fails to be scanned.
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].vul_id
    string    **Definition**
    Vulnerability ID
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].vul_name
    string    **Definition**
    Vulnerability name
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].status
    string    **Definition**
    Vulnerability scan status.
    **Range**
    - **scanning**: scanning
    - **success**: The scan succeeded.
    - **failed**: The scan failed.
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].failed_reason
    string    **Definition**
    Reason why the vulnerability fails to be scanned. This field is available only for vulnerabilities that fail to be scanned.
    **Range**
    The value contains 0 to 1,024 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "asset_value": "important",
      "failed_reasons": [
        {
          "failed_reason": "this_is_failed_reason",
          "vul_type": "linux_vul"
        }
      ],
      "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "host_name": "ecs-ubuntu-abc123",
      "private_ip": "192.168.10.1",
      "public_ip": "112.10.10.3",
      "scan_status": "failed",
      "vul_scan_details": [
        {
          "failed_reason": "this_is_failed_reason",
          "status": "failed",
          "vul_type": "linux_vul"
        },
        {
          "scan_vul_list": [
            {
              "failed_reason": "this_is_vul_failed_reason",
              "status": "failed",
              "vul_id": "URGENT-CVE-2024-6387",
              "vul_name": "OpenSSH Race Condition Vulnerability ( CVE-2024-6387)"
            },
            {
              "status": "scanning",
              "vul_id": "URGENT-CVE-2024-3094",
              "vul_name": "XZ-Utils 5.6.0-5.6.1 Backdoor Risks (CVE-2024-3094)"
            }
          ],
          "status": "scanning",
          "vul_type": "urgent_vul"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
