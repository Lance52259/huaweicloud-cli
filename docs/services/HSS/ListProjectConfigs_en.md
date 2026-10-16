# ListProjectConfigs

This API is used to query project configurations.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/config`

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
  --config_name_list.[N]
    required    array<string>    body    Configuration name list.
```

## Examples

1. Run `hcloud HSS ListProjectConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListProjectConfigs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config_name_list": [
      {}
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
hcloud HSS ListProjectConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].config_name
    string    Configuration name, the options are as follows:
       - password_min_len: minimum password length
       - password_digit_min_num: minimum number of numbers in a password
       - password_upper_letter_min_num: minimum number of uppercase letters in a password
       - password_lower_letter_min_num: minimum number of lowercase letters in a password
       - password_special_char_min_num: minimum number of special characters in a password
       - weakpwd: custom weak password policy
  data_list.[N].config_value
    string    Configuration Content
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "config_name": "password_min_len",
      "config_value": "8"
    },
    {
      "config_name": "password_digit_min_num",
      "config_value": "1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
