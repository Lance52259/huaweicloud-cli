# ExportSecurityCheckReport

This API is used to export the configuration check report to an Excel file based on the query results.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/risk-config/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    optional    string    query    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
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
  --group_id
    optional    string    query    Unique ID of a server group.
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --scan_result
    optional    string    query    **Definition**
    Check results.
    **Constraints**
    N/A
    **Range**
    - **pass**: The check is passed.
    - **failed**: failed
    **Default Value**
    N/A
  --severity
    optional    string    query    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **Low**
    - **Medium**
    - **High**
    **Default Value**
    N/A
  --standard
    optional    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    cis_standard: general security standard
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportSecurityCheckReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportSecurityCheckReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "host_id": "value",
    "scan_result": "value",
    "severity": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportSecurityCheckReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of configuration detection records
  data_list.[N].host_id
    string    Server ID
  data_list.[N].host_name
    string    Server name
  data_list.[N].host_public_ip
    string    Server EIP
  data_list.[N].host_private_ip
    string    Server private IP address
  data_list.[N].check_type
    string    Baseline type. The values for **check_type** and **check_name** are the same for Linux servers. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**.
  data_list.[N].check_name
    string    Baseline name, for example, SSH, CentOS 7, and Windows.
  data_list.[N].standard
    string    Baseline standards - cn_standard# DJCP compliance standards - hw_standard# Cloud security practice standards
  data_list.[N].check_rule_name
    string    Check item (rule) name
  data_list.[N].executable_file_path
    string    Path information of the configuration check (baseline)
  data_list.[N].severity
    string    Risk level. Its value can be:
      - Low
      - Medium
      - High
  data_list.[N].scan_result
    string    Version check result.
    - pass
    - failed
  data_list.[N].status
    string    Status
    - safe: No action is required.
    - ignored: ignored
    - unhandled: not handled
  data_list.[N].check_rule_desc
    string    Rule description
  data_list.[N].audit
    string    Audit description
  data_list.[N].remediation
    string    Modification suggestions
  data_list.[N].check_info_list
    string    Test case information
  data_list.[N].create_time
    integer    First scanning time (timestamp, in milliseconds).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "audit": "xxx",
      "check_info_list": "xxx",
      "check_name": "xxx",
      "check_rule_desc": "xxx",
      "check_rule_name": "xxx",
      "check_type": "xxx",
      "create_time": 253,
      "executable_file_path": "xxx",
      "host_id": "xxx",
      "host_name": "xxx",
      "host_private_ip": "xxx",
      "host_public_ip": "xxx",
      "remediation": "xxx",
      "scan_result": "pass",
      "severity": "Medium",
      "standard": "hw_standard",
      "status": "safe"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
