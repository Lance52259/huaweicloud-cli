# ChangeCheckRuleAction

This API is used to ignore, unignore, repair, or verify the failed configuration check items.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/baseline/check-rule/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    query    **Definition**
    Operation type of a check item.
    **Constraints**
    N/A
    **Range**
    - **ignore**: Ignore
    - **unignore**: Unignore
    - **fix**: Fix
    - **verify**: Verify
    - **add_to_whitelist**: Add to whitelist
    
    **Default Value**
    ignore
  --check_cce
    optional    boolean    query    **Definition**
    Whether to verify CCE.
    **Constraints**
    N/A
    **Range**
    - **true**: Tags will be synchronized.
    - **false**: Tags will not be synchronized.
    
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
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  --check_rules.[N].check_name
    optional    string    body    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --check_rules.[N].check_rule_id
    optional    string    body    **Definition**
    Check item ID, which can be obtained from the return data of the API **/v5/{project_id}/baseline/risk-config/{check_name}/check-rules**.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --check_rules.[N].fix_values.[N].fix_value
    optional    integer    body    **Definition**
    Parameter value for fixing a check item.
    **Constraints**
    N/A
    **Range**
    The value is a string of 0 to 512 characters.
    **Default Value**
    N/A
  --check_rules.[N].fix_values.[N].rule_param_id
    optional    integer    body    **Definition**
    Parameter ID of the check item
    **Constraints**
    N/A
    **Range**
    The value is a string of 1 to 128 characters.
    **Default Value**
    N/A
  --check_rules.[N].standard
    optional    string    body    **Definition**
    Baseline standard
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS
    - **hw_standard**: cloud security practice
    - **cis_standard**: general security standard
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ChangeCheckRuleAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeCheckRuleAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "check_rules": [
      {
        "check_name": "string",
        "check_rule_id": "string",
        "fix_values": [
          {
            "fix_value": 0,
            "rule_param_id": 0
          }
        ],
        "standard": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "check_cce": true,
    "enterprise_project_id": "value",
    "host_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ChangeCheckRuleAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
