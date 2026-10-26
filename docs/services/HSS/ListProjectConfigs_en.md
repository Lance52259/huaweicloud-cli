# ListProjectConfigs

This API is used to query project configurations.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListProjectConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListProjectConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListProjectConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
