# ListCheckRuleHost

This API is used to query the server list affected by a configuration check item.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/check-rule/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_rule_id
    required    string    query    **Definition**
    ID of a specific baseline check item.
    **Constraints**
    N/A
    **Range**
    - The value can be obtained by calling the API **/v5/{project_id}/baseline/risk-config/{check_name}/check-rules**.
    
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
  --check_cce
    optional    boolean    query    **Definition**
    Whether to filter only CCE servers. (Deprecated)
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    false
  --check_name
    optional    string    query    **Definition**
    Name of the configuration (baseline) check, such as SSH, CentOS 7, and Windows. Compared with **check_type**, **check_name** contains more process information, such as PID. In a query in the baseline dimension, **check_name** is required.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --check_type
    optional    string    query    **Definition**
    Type of the configuration (baseline) check, such as SSH, CentOS 7, and Windows. In a query in the check item dimension, **check_type** is required.
    **Constraints**
    N/A
    **Range**
    N/A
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
  --host_name
    optional    string    query    **Definition**
    Server name or IP address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --host_type
    optional    string    query    **Definition**
    Server type. (Deprecated)
    **Constraints**
    N/A
    **Range**
    - cce
    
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
  --policy_group_id
    optional    string    query    **Definition**
    Policy group ID. (Deprecated)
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
    - **safe**: The item passed the check.
    - **unhandled**
    - **ignored**
    - **fixing**: fixing
    - **fix-failed**: The fix failed.
    - **verifying**
    - **add_to_whitelist**: The item has been added to the whitelist.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCheckRuleHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCheckRuleHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_cce": true,
    "check_name": "value",
    "check_rule_id": "value",
    "check_type": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "host_type": "value",
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "result_type": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCheckRuleHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of servers affected by a single baseline check item.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].check_name
    string    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].baseline_name
    string    **Definition**
    Name of a baseline, for example, SSH application baseline check, CentOS 7 system baseline check, and Windows system baseline check.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].host_public_ip
    string    **Definition**
    Server EIP.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].scan_time
    integer    **Definition**
    Scan time (ms).
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].failed_num
    integer    **Definition**
    Number of risk items.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].passed_num
    integer    **Definition**
    Number of passed items.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].diff_description
    string    **Definition**
    Differentiated display of messages.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].description
    string    **Definition**
    Remarks for ignoring or whitelisting an item.
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].host_type
    string    **Definition**
    Server type. If the server type is **cce**, the return value is **cce**.
    **Range**
    - cce
  data_list.[N].enable_fix
    integer    **Definition**
    Whether one-click fix is supported.
    **Range**
    - **1**: One-click fix is supported.
    - **0**: not supported
  data_list.[N].enable_verify
    boolean    **Definition**
    Whether the check item can be verified. Linux must be used, and the agent version must be 3.2.24 or later.
    **Range**
    - **true**: verifiable
    - **false**: unverifiable
  data_list.[N].enable_click
    boolean    **Definition**
    Whether the **Fix**, **Ignore**, and **Verify** buttons of the check item are enabled.
    **Range**
    - **true**: The buttons are enabled.
    - **false**: The buttons are disabled.
  data_list.[N].cancel_ignore_enable_click
    boolean    **Definition**
    Whether an ignored check item can be clicked.
    **Range**
    - **true**: The buttons are enabled.
    - **false**: The buttons are disabled.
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
    - **add_to_whitelist*: Whitelisted (An item failed to pass the check but it has been added to the whitelist.)
  data_list.[N].fix_failed_reason
    string    **Definition**
    Cause of fix failure.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_name": "SSH",
      "host_id": "852d2054-ae2e-11f0-a086-fa163e358d0a",
      "host_name": "name",
      "host_private_ip": "192.168.0.108",
      "result_type": "unhandled",
      "scan_time": 1760988017640
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
