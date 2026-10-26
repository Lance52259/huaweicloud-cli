# ListRiskConfigCheckRules

This API is used to query the checklist of a specified security configuration item.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/risk-config/{{check_name}}/check-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    required    string    path    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --standard
    required    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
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
  --host_id
    optional    string    query    **Definition**
    Server ID. If this parameter is not specified, all the servers of the user are queried.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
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
  --result_type
    optional    string    query    **Definition**
    Result type.
    **Constraints**
    N/A
    **Range**
    - **safe**: The item passed the check.
    - **unhandled**: The item failed the check and is not ignored.
    - **ignored**: The item failed the check but is ignored.
    **Default Value**
    unhandled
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRiskConfigCheckRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRiskConfigCheckRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "check_name": "value",
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "result_type": "value",
    "severity": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRiskConfigCheckRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total risks.
    **Range**
    N/A
  data_list.[N].severity
    string    **Definition**
    Risk level.
    **Range**
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
  data_list.[N].check_name
    string    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Range**
    N/A
  data_list.[N].check_type
    string    **Definition**
    Baseline type. The values for **check_type** and **check_name** are the same for Linux servers. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**.
    **Range**
    N/A
  data_list.[N].standard
    string    **Definition**
    Standard type.
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
  data_list.[N].check_rule_name
    string    **Definition**
    Check item (rule) name.
    **Range**
    N/A
  data_list.[N].check_rule_id
    string    **Definition**
    Check item ID.
    **Range**
    N/A
  data_list.[N].host_num
    integer    **Definition**
    Number of affected servers, that is, the number of servers where the current baseline check is performed.
    **Range**
    N/A
  data_list.[N].scan_result
    string    **Definition**
    Check result.
    **Range**
    - **pass**: The check is passed.
    - **failed**: The check is not passed.
  data_list.[N].status
    string    **Definition**
    Check item status.
    **Range**
    - **safe**: No action is required.
    - **ignored**: ignored
    - **unhandled**
    - **fixing**: fixing
    - **fix-failed**: The fix failed.
    - **verifying**
  data_list.[N].enable_fix
    integer    **Definition**
    Whether one-click fix is supported.
    **Range**
    - **1**: One-click fix is supported.
    - **0**: not supported
  data_list.[N].enable_click
    boolean    **Definition**
    Whether the **Fix**, **Ignore**, and **Verify** buttons of the check item are enabled.
    **Range**
    - **true**: The buttons are enabled.
    - **false**: The buttons are disabled.
  data_list.[N].not_enable_click_description
    string    **Definition**
    Reason why a button cannot be clicked.
    **Range**
    The value can contain 0 to 512 characters.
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
      "check_name": "SSH",
      "check_rule_id": "1.1",
      "check_rule_name": "Rule:Ensure that permissions on /etc/ssh/sshd_config are configured.",
      "check_type": "SSH",
      "enable_click": true,
      "enable_fix": 1,
      "host_num": 2,
      "rule_params": [
        {
          "default_value": 5,
          "range_max": 10,
          "range_min": 1,
          "rule_desc": "Set the timeout duration.",
          "rule_param_id": 1
        },
        {
          "default_value": 10,
          "range_max": 20,
          "range_min": 1,
          "rule_desc": "Set the number of restarts.",
          "rule_param_id": 2
        }
      ],
      "scan_result": "failed",
      "severity": "High",
      "standard": "hw_standard",
      "status": "unhandled"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
