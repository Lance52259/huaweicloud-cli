# ExportBaselineSecurityCheckReport

This API is used to export baseline check reports from the backend as Excel files.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/baseline/export`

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
    Length: 1 to 256 characters
    **Default Value**
    **0**: default enterprise project.
  --export_headers.[N].[N]
    required    array<string>    body    **Definition**
    Header information. The list contains two elements. The first is the key of the data in the column, and the second is the header name of the column. The list must contain at least one group of elements.
    **Constraints**
    N/A
    **Range**
    - ["host_id", "Server ID"]
    - ["host_name", "Server name"]
    - ["host_public_ip", "EIP"]
    - ["host_private_ip", "Private IP address"]
    - ["check_name", "Baseline name"]
    - ["check_type", "Baseline type"]
    - ["standard", "Standard type"]
    - ["executable_file_path", "Path"]
    - ["check_rule_name", "Check item"]
    - ["severity", "Risk level"]
    - ["status", "Status"]
    - ["check_rule_desc", "Rule description"]
    - ["audit", "Audit description"]
    - ["remediation", "Suggestion"]
    - ["check_info_list", "Test case information"]
    - ["formatted_first_scan_time", "Latest detection time"]
    -["tag","Check Type"]
    
    **Default Value**
    N/A
  --category
    optional    string    body    **Definition**
    Export type.
    **Constraints**
    N/A
    **Range**
    - **risk-config**: baseline configuration check
    - **password-complexity**: password complexity check
    - **weak-password**: weak password check
    
    **Default Value**
    risk-config
  --check_name
    optional    string    body    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --check_rule_name
    optional    string    body    **Definition**
    Check item name. Fuzzy match is supported.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 2,048 characters.
    **Default Value**
    N/A
  --check_type
    optional    string    body    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --cluster_id
    optional    string    body    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --export_size
    optional    integer    body    **Definition**
    Number of exported data records.
    **Constraints**
    N/A
    **Range**
    1 to 200000
    
    **Default Value**
    100000
  --group_id
    optional    string    body    **Definition**
    Policy group ID
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --host_id
    optional    string    body    **Definition**
    Server ID. If this parameter is not specified, all the servers of the user are queried.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 64 characters
    
    **Default Value**
    N/A
  --limit
    optional    integer    body    Number of records displayed on each page.
  --offset
    optional    integer    body    Offset, which specifies the start position of the record to be returned.
  --scan_result
    optional    string    body    **Definition**
    Check result.
    **Constraints**
    N/A
    **Range**
    - **pass**: The check is passed.
    - **failed**: The check is not passed. (This value has been discarded.)
    - **unhandled**: The check is not passed.
    
    **Default Value**
    N/A
  --severity
    optional    string    body    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
    
    **Default Value**
    N/A
  --standard
    optional    string    body    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    cis_standard: general security standard
    
    **Default Value**
    N/A
  --statistics_scan_result
    optional    string    body    **Definition**
    Statistical result type.
    **Constraints**
    N/A
    **Range**
    - **pass**: Check the server check items that passed the check.
    - **failed**: Check the server check items that failed the check and remain unhandled.
    - processed: Check the server check items that failed the check and have been handled (ignored or whitelisted).
    
    **Default Value**
    N/A
  --tag
    optional    string    body    **Definition**
    Baseline check item type.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportBaselineSecurityCheckReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportBaselineSecurityCheckReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "risk-config",
    "check_name": "string",
    "check_rule_name": "string",
    "check_type": "string",
    "cluster_id": "string",
    "export_headers": [
      {}
    ],
    "export_size": 0,
    "group_id": "string",
    "host_id": "string",
    "limit": 0,
    "offset": 0,
    "scan_result": "string",
    "severity": "string",
    "standard": "string",
    "statistics_scan_result": "string",
    "tag": "string"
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
hcloud HSS ExportBaselineSecurityCheckReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Task ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "f2bead8f-xxxx-xxxx-xxxx-911c461dxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
