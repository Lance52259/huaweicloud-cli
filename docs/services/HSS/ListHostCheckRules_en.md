# ListHostCheckRules

This API is used to query lists of servers affected by configuration check items.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/host/check-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    required    string    query    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --host_id
    required    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --standard
    required    string    query    **Definition**
    Baseline Type
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    cis_standard: general security standard
    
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
  --policy_group_id
    optional    string    query    **Definition**
    Policy group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --result_type
    optional    string    query    **Definition**
    Check result type.
    **Constraints**
    N/A
    **Range**
    - safe: The item passed the check.
    - **unhandled**
    - **ignored**: ignored
    - **fixing**: fixing
    - **fix-failed**: The fix failed.
    - **verifying**
    - **add_to_whitelist**: The item has been added to the whitelist.
    
    **Default Value**
    N/A
  --severity
    optional    string    query    **Definition**
    Risk Level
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

Run `hcloud HSS ListHostCheckRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListHostCheckRules --skeleton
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
    "check_rule_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "result_type": "value",
    "severity": "value",
    "standard": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListHostCheckRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of servers affected by a single baseline check item.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data_list.[N].check_rule_id
    string    **Definition**
    Check item ID.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].check_rule_name
    string    **Definition**
    Check item (rule) name.
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].tag
    string    Check type of items in the baseline check.
    - Access control
    - Service configuration
  data_list.[N].severity
    string    Risk level. Its value can be:
      - Low
      - Medium
      - High
  data_list.[N].result_type
    string    **Definition**
    Check result type.
    **Range**
    - **safe**: The item passed the check.
    - **unhandled**
    - **ignored**
    - **fixing**: fixing
    - **fix-failed**: The fix failed.
    - **verifying**
    - **add_to_whitelist**: The item has been added to the whitelist.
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
  data_list.[N].scan_time
    integer    **Definition**
    Check Item Scan Time (ms)
    **Range**
    N/A
  data_list.[N].host_type
    string    **Definition**
    Server type. If the value is cce, cce is returned. Otherwise, null is returned.
    **Range**
    - cce
  data_list.[N].diff_description
    string    **Definition**
    Differentiated display of messages.
    **Range**
    The value can contain 0 to 2,048 characters.
  data_list.[N].description
    string    **Definition**
    Description about ignoring or whitelisting an item.
    **Range**
    The value can contain 0 to 512 characters.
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
  data_list.[N].enable_verify
    boolean    **Definition**
    Whether the check item can be verified. Linux must be used, and the agent version must be 3.2.24 or later.
    **Range**
    - **true**: verifiable
    - **false**: unverifiable
  data_list.[N].cancel_ignore_enable_click
    boolean    **Definition**
    Whether an ignored check item can be clicked.
    **Range**
    - **true**: The buttons are enabled.
    - **false**: The buttons are disabled.
  data_list.[N].fix_failed_reason
    string    **Definition**
    Cause of fix failure.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cancel_ignore_enable_click": true,
      "check_rule_id": "xxx",
      "check_rule_name": "xxx",
      "diff_description": "xxx",
      "enable_click": true,
      "enable_fix": 1,
      "enable_verify": true,
      "fix_failed_reason": "xxx",
      "host_type": "cce",
      "result_type": "unhandled",
      "rule_params": [
        {
          "default_value": 1,
          "range_max": 1,
          "range_min": 1,
          "rule_desc": "xxx",
          "rule_param_id": 1
        }
      ],
      "scan_time": 1,
      "severity": "Low",
      "tag": "Access control"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
