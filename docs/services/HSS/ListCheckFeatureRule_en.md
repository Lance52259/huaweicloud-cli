# ListCheckFeatureRule

This API is used to query the detection rule list, including 14 detection rules. By default, all detection rules are disabled.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
  --os_type
    optional    string    query    OS type. Its value can be:
    - Linux
    - Windows
```

## Examples

```bash
hcloud HSS ListCheckFeatureRule --cli-profile=profileName --project_id=value --enterprise_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].chk_feature_id
    integer    Detection feature rule ID
  data_list.[N].chk_feature_name
    string    Detection feature rule ID
  data_list.[N].chk_feature_desc
    string    Detection feature rule description
  data_list.[N].os_type
    string    **Definition**
    OS supported by the policy.
    **Constraints**
    N/A
    **Range**
    Its value can be:
      - **Windows**
      - **Linux**
    **Default Value**
    N/A
  data_list.[N].feature_configure
    string    Detection feature rule configuration information
  data_list.[N].optional_protective_action
    integer    Available protection action. The options are as follows**:
    - **1**: detect
    - **2**: detect and block
    - **3**: all
  data_list.[N].protective_action
    integer    Default protection action. The options are as follows**:
    - **1**: detect
    - **2**: detect and block
  data_list.[N].editable
    integer    Whether the configuration information can be edited. The options are as follows**:
    - **0**: no
    - **1**: yes
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "chk_feature_desc": "command's stacks in the zeroDay blackList",
      "chk_feature_id": 1,
      "chk_feature_name": "zeroDay",
      "editable": 1,
      "feature_configure": "/guiserver/rule/create;/guiserver/rule/update",
      "optional_protective_action": -2,
      "os_type": "Linux",
      "protective_action": -1
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
