# ShowRaspPolicyDetail

This API is used to query protection policy details. It queries the detection rules configured for a protection policy, including 14 types of detection rules.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/policy/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
  --policy_id
    required    string    query    Policy ID
```

## Examples

```bash
hcloud HSS ShowRaspPolicyDetail --cli-profile=profileName --project_id=value --enterprise_project_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_name
    string    Protection policy name
  os_type
    string    **Definition**
    OS type.
    **Range**
    The options are as follows:
    - **Linux**
    - **Windows**
  rule_list.[N].chk_feature_id
    integer    Detection rule ID
  rule_list.[N].chk_feature_name
    string    Detection rule ID
  rule_list.[N].chk_feature_desc
    string    Detection rule description
  rule_list.[N].feature_configure
    string    Detection feature rule configuration information
  rule_list.[N].protective_action
    integer    **Definition**
    Protective action.
    **Constraints**
    N/A
    **Range**
    - **1**: detect
    - **2**: detect and block
    **Default Value**
    N/A
  rule_list.[N].optional_protective_action
    integer    **Definition**
    Available protection action.
    **Constraints**
    N/A
    **Range**
    - **1**: detect
    - **2**: detect and block
    - **3**: all
    **Default Value**
    N/A
  rule_list.[N].enabled
    integer    Enabling status. The options are as follows:
    - **0**: enabled
    - **1**: disabled
  rule_list.[N].editable
    integer    Whether the configuration information can be edited. The options are as follows:
    - **0**: no
    - **1**: yes
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "os_type": "Linux",
  "policy_name": "zsctest",
  "rule_list": [
    {
      "chk_feature_desc": "Detect and defend against SQL injection attacks, and check web applications for related vulnerabilities.",
      "chk_feature_id": 1,
      "chk_feature_name": "SQLI",
      "editable": 0,
      "enabled": 1,
      "feature_configure": "/hips/******-api/rasp/v1*****",
      "optional_protective_action": 1,
      "protective_action": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
