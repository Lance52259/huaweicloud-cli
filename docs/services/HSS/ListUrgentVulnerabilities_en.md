# ListUrgentVulnerabilities

This API is used to query the emergency vulnerability list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/urgent-vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 256 characters.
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
    Handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **handled**
    
    **Default Value**
    N/A
  --is_container
    optional    boolean    query    **Definition**
    Whether it is the container scenario.
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    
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
  --max_scan_time
    optional    integer    query    **Definition**
    Maximum start time of a scan task.
    **Range**
    The value can contain 0 to 9223372036854775807 characters.
  --min_scan_time
    optional    integer    query    **Definition**
    Minimum start time of a scan task.
    **Range**
    The value can contain 0 to 9223372036854775807 characters.
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --severity_level
    optional    string    query    **Definition**
    Severity.
    **Constraints**
    N/A
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
    
    **Default Value**
    N/A
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Range**
    Length: 0 to 256 characters
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListUrgentVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListUrgentVulnerabilities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "is_container": true,
    "limit": 1,
    "max_scan_time": 1,
    "min_scan_time": 1,
    "offset": 1,
    "severity_level": "value",
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListUrgentVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    0 to 2147483647 characters
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].label_list.[N]
    array<string>    **Definition**
    Vulnerability tag.
    **Range**
    The value range is 0 to 2,147,483,647.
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
  data_list.[N].scan_time
    integer    **Definition**
    Last scan time.
    **Range**
    The value can contain 0 to 9223372036854775807 characters.
  data_list.[N].publish_time
    integer    **Definition**
    Vulnerability disclosure time.
    **Range**
    The value can contain 0 to 9223372036854775807 characters.
  data_list.[N].solution_detail
    string    **Definition**
    Solution
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].description
    string    **Definition**
    Vulnerability description
    **Range**
    The value can contain 0 to 2,048 characters.
  data_list.[N].scan_status
    string    **Definition**
    Vulnerability scan status.
    **Constraints**
    N/A
    **Range**
    - **never_scan**: not scanned
    - **scanning**
    - **finished**
    
    **Default Value**
    N/A
  data_list.[N].severity_level
    string    **Definition**
    Severity.
    **Constraints**
    N/A
    **Range**
    - **Critical**: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
    - **High**: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
    - **Medium**: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
    - **Low**: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
    
    **Default Value**
    N/A
  data_list.[N].scanning_host_num
    integer    **Definition**
    Number of servers being scanned.
    **Range**
    0 to 2147483647 characters
  data_list.[N].success_host_num
    integer    **Definition**
    Number of servers that have been scanned.
    **Range**
    0 to 2147483647 characters
  data_list.[N].failed_host_num
    integer    **Definition**
    Number of servers that fail to be scanned.
    **Range**
    0 to 2147483647 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "description": "Vite has an access control error vulnerability that can cause arbitrary file reading. This vulnerability occurs because `?raw??` or `?import\u0026raw??` in the URL can bypass file access restrictions and return arbitrary file content. Attackers can exploit this vulnerability to read arbitrary file content on the device, causing sensitive information leakage.",
      "failed_host_num": 111,
      "hosts_num": {
        "common": 0,
        "important": 0,
        "test": 0
      },
      "label_list": [
        "PoC disclosure"
      ],
      "publish_time": 1742745600000,
      "scan_status": "finished",
      "scan_time": 1780472414527,
      "scanning_host_num": 111,
      "severity_level": "Critical",
      "solution_detail": "An official fixed version has been released to address this vulnerability. Please update to the secure version immediately: \\r\\n\\r\\nKubernetes Ingress-Nginx \u003e= 1.12.1\\r\\n\\r\\nKubernetes Ingress-Nginx \u003e= 1.11.5\\r\\n\\r\\n; download link: \\r\\n\\r\\n https://github.com/kubernetes/ingress-nginx/releases \\r\\n\\r\\n. Before installation, ensure that all critical data is backed up and follow the official guide. After the installation, perform a comprehensive test to verify that the vulnerability has been completely fixed and ensure that other functions of the system are running properly.",
      "success_host_num": 11,
      "vul_id": "URGENT-CVE-2025-1974",
      "vul_name": "Kubernetes Ingress-Nginx design flaw may lead to remote code execution."
    }
  ],
  "total_num": 46
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
