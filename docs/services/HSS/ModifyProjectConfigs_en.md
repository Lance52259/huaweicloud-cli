# ModifyProjectConfigs

This API is used to modify project configurations.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --cascade
    optional    boolean    body    Whether to perform cascading modification. If this parameter is set to true and enterprise_project_id is set to all_granted_eps, all enterprise projects are modified. If this parameter is set to false and enterprise_project_id is set to all_granted_eps, only all_granted_eps is modified. In other scenarios, this parameter is invalid.
  --config_info_list.[N].config_name
    optional    string    body    Configuration name, the options are as follows:
       - password_min_len: minimum password length
       - password_digit_min_num: minimum number of numbers in a password
       - password_upper_letter_min_num: minimum number of uppercase letters in a password
       - password_lower_letter_min_num: minimum number of lowercase letters in a password
       - password_special_char_min_num: minimum number of special characters in a password
       - weakpwd: custom weak password policy
  --config_info_list.[N].config_value
    optional    string    body    Configuration Content
```

## Examples

1. Run `hcloud HSS ModifyProjectConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ModifyProjectConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cascade": true,
    "config_info_list": [
      {
        "config_name": "value",
        "config_value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ModifyProjectConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
