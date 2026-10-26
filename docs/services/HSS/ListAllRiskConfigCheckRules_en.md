# ListAllRiskConfigCheckRules

This API is used to query the check item list of a specified policy group.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/risk-config/check-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --check_rule_name
    optional    string    query    **Definition**
    Check item name. Fuzzy match is supported.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 2,048 characters.
    **Default Value**
    N/A
  --check_type
    optional    string    query    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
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
  --policy_group_id
    optional    string    query    **Definition**
    Policy group ID. If no value is assigned, all servers of the user are queried. If host_id exists, the value is invalid.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --statistics_flag
    optional    boolean    query    **Definition**
    Whether to display data from the statistical dimension.
    **Constraints**
    N/A
    **Range**
    - **false**: Do not display data from the statistical dimension.
    - **true**: Display data from the statistical dimension.
    
    **Default Value**
    false
  --statistics_scan_result
    optional    string    query    **Definition**
    Statistical result type.
    **Constraints**
    N/A
    **Range**
    - pass: indicates that all the check items of the server are passed.
    - failed: indicates that all the check items of the server fail to pass the check and are not processed.
    - processed: processed, indicating that the server has check items that fail to pass the check and have been processed (ignored or whitelisted) by the server.
    **Default Value**
    N/A
  --tag
    optional    string    query    **Definition**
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

Run `hcloud HSS ListAllRiskConfigCheckRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAllRiskConfigCheckRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "check_type": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "severity": "value",
    "standard": "value",
    "statistics_flag": true,
    "statistics_scan_result": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAllRiskConfigCheckRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total Risks
    **Range**
    0 to 200,000
  pass_num
    integer    **Definition**
    Number of passed check items
    **Range**
    0 to 200,000
  failed_num
    integer    **Definition**
    Number of failed check items
    **Range**
    0 to 200,000
  processed_num
    integer    **Definition**
    Number of handled check items.
    **Range**
    0 to 200,000
  data_list.[N].tag
    string    **Definition**
    Baseline check item type.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].check_rule_name
    string    **Definition**
    Check item (rule) name.
    **Range**
    The value can contain 0 to 2,048 characters.
  data_list.[N].check_rule_id
    string    **Definition**
    Check item ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].severity
    string    **Definition**
    Risk level. Its value can be:
    **Range**
    - **Low**
    - **Medium**
    - **High**
  data_list.[N].check_type
    string    **Definition**
    Baseline type. The values for **check_type** and **check_name** are the same for Linux servers. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].check_type_name
    string    **Definition**
    Type name of the configuration check (baseline). Generally, the value is check_type + system baseline check | application baseline check.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].standard
    string    **Definition**
    Standard type. The options are as follows**:
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    - **cis_standard**: general security standard
  data_list.[N].host_num
    integer    **Definition**
    Number of affected servers, that is, the number of servers where the current baseline check is performed.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].failed_num
    integer    **Definition**
    Number of servers that fail the check and are neither ignored nor whitelisted.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].scan_time
    integer    Latest check time (ms).
  data_list.[N].statistics_scan_result
    string    **Definition**
    Check result statistics.
    **Range**
    - **pass**: All the servers involved in this check item have passed the check.
    - **failed**: Some servers involved in the check item fail to pass the check, and some servers are not handled (ignored or whitelisted).
    - **processed**: Some servers involved in the check item fail to pass the check, but all the servers that fail to pass the check have been handled (ignored or whitelisted).
  data_list.[N].enable_fix
    integer    **Definition**
    Whether one-click fix is supported.
    **Range**
    - **1**: One-click fix is supported.
    - **0**: not supported
  data_list.[N].enable_click
    boolean    **Definition**
    Whether the **Fix** and **Verify** buttons of the check item are enabled.
    **Range**
    - **true**: The buttons are enabled.
    - **false**: The buttons are disabled.
  data_list.[N].cancel_ignore_enable_click
    boolean    **Definition**
    Whether an ignored check item can be clicked.
    **Range**
    - **true**: The buttons are enabled.
    - **false**: The buttons are disabled.
  data_list.[N].rule_params.[N].rule_param_id
    integer    **Definition**
    Check item parameter ID.
    **Range**
    Value range: 0 to 10
  data_list.[N].rule_params.[N].rule_desc
    string    **Definition**
    Check item parameter description.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].rule_params.[N].default_value
    integer    **Definition**
    Default values of check item parameters.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].rule_params.[N].range_min
    integer    **Definition**
    Minimum value of check item parameters.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].rule_params.[N].range_max
    integer    **Definition**
    Maximum value of check item parameters.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cancel_ignore_enable_click": true,
      "check_rule_id": "2.1",
      "check_rule_name": "Check Item",
      "check_type": "SSH",
      "check_type_name": "SSH system baseline inspection.",
      "enable_click": true,
      "enable_fix": 1,
      "failed_num": 2,
      "host_num": 3,
      "scan_time": 9223372036854775807,
      "severity": "Low",
      "standard": "hw_standard",
      "tag": "Network configurations"
    }
  ],
  "failed_num": 2,
  "pass_num": 7,
  "processed_num": 1,
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
