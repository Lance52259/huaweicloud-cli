# ShowDefaultSecurityCheckPolicyDetails

This API is used to query detailed check items of a baseline.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/security-checks/default-policy/details`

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
  --standard
    required    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
    cis_standard: general security standard
    **Default Value**
    N/A
  --support_os
    required    string    query    **Definition**
    OS supported by the policy
    **Constraints**
    N/A
    **Range**
    - Linux
    - Windows
    **Default Value**
    Linux
  --check_rule_name
    optional    string    query    **Definition**
    Name of the configuration (baseline) check item.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 2,048 characters.
    **Default Value**
    N/A
  --check_type
    optional    string    query    **Definition**
    Configuration check (baseline) type, for example, SSH, CentOS 7, Windows Server 2019 R2, Windows Server 2016 R2, MySQL5-Windows, weakpwd, and pwdcomplexity.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --checked
    optional    boolean    query    **Definition**
    Whether it is selected by default.
    **Constraints**
    N/A
    **Range**
    false: deselected
    true: yes
    **Default Value**
    true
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
    optional    string    query    **Definition**
    Policy group ID
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --level
    optional    string    query    **Definition**
    Version information of the configuration (baseline) check item.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
  --severity
    optional    string    query    **Definition**
    Risk level of the configuration (baseline) check item.
    **Constraints**
    N/A
    **Range**
    - **Low**
    - **Medium**
    - **High**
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

Run `hcloud HSS ShowDefaultSecurityCheckPolicyDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowDefaultSecurityCheckPolicyDetails --skeleton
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
    "checked": true,
    "enterprise_project_id": "value",
    "group_id": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "severity": "value",
    "standard": "value",
    "support_os": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowDefaultSecurityCheckPolicyDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of check items in the list.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_details.[N].key
    string    **Definition**
    Unique value of a check item.
    **Range**
    The value can contain 0 to 256 characters.
  check_details.[N].check_rule_id
    string    **Definition**
    Check item ID.
    **Range**
    The value can contain 0 to 256 characters.
  check_details.[N].check_rule_name
    string    **Definition**
    Check item (rule) name.
    **Range**
    The value can contain 0 to 65,534 characters.
  check_details.[N].check_rule_type
    integer    **Definition**
    Check whether the item type is numeric.
    **Range**
    - **1**: yes
    - **0**: no
  check_details.[N].check_type
    string    **Definition**
    Configuration check (baseline) name, for example, SSH, CentOS 7, or Windows.
    **Range**
    The value can contain 0 to 256 characters.
  check_details.[N].severity
    string    **Definition**
    Risk level of a check item.
    **Range**
    - **Low**
    - **Medium**
    - **High**
  check_details.[N].level
    string    **Definition**
    Configuration check (baseline) version information of a check item.
    **Range**
    The value can contain 0 to 32 characters.
  check_details.[N].checked
    boolean    **Definition**
    Whether a check item is selected.
    **Range**
    - **true**: selected
    - **false**: not selected
  check_details.[N].rule_params.[N].rule_param_id
    integer    **Definition**
    Check item parameter ID.
    **Range**
    Value range: 0 to 10
  check_details.[N].rule_params.[N].rule_desc
    string    **Definition**
    Check item parameter description.
    **Range**
    The value can contain 0 to 256 characters.
  check_details.[N].rule_params.[N].default_value
    integer    **Definition**
    Default values of check item parameters.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_details.[N].rule_params.[N].range_min
    integer    **Definition**
    Minimum value of check item parameters.
    **Range**
    The value range is 0 to 2,147,483,647.
  check_details.[N].rule_params.[N].range_max
    integer    **Definition**
    Maximum value of check item parameters.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_details": [
    {
      "check_rule_id": "1.1",
      "check_rule_name": "Disable the FTP service. (Auto)",
      "check_rule_type": 1,
      "check_type": "SSH",
      "checked": true,
      "key": "hw_standard-SSH-AccessControl",
      "level": "level1/level2",
      "rule_params": [
        {
          "default_value": 2147483647,
          "range_max": 2147483647,
          "range_min": 2147483647,
          "rule_desc": "Number",
          "rule_param_id": 10
        }
      ],
      "severity": "High"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
