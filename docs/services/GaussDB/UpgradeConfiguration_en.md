# UpgradeConfiguration

This API is used to update a custom parameter template by synchronizing the parameter values from the default parameter template, including the specification parameter values.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{configuration_id}}/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **en-us**: English
    - **zh-cn**: Chinese
    
    **Default Value**
    
    en-us
  --configuration_id
    required    string    path    **Definition**
    
    Unique ID of a parameter template.
    To obtain this value, see [Querying Parameter Templates](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlConfigurations.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --parameters.[N]
    optional    array<string>    body    **Definition**
    
    List of differential parameters to be updated.
    - If the parameter has a value, update it to the value in the default template.
    - If the parameter is left empty or not passed, retain the original value in the custom template.
    
    **Constraints**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpgradeConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpgradeConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "parameters": [
      {}
    ]
  },
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB UpgradeConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**
    
    Parameter template name.
    
    **Range**
    
    N/A
  diff_parameters.[N].name
    string    **Definition**
    
    Parameter name.
    
    **Range**
    
    N/A
  diff_parameters.[N].source_value
    string    **Definition**
    
    Source parameter value (value in the current template).
    
    **Range**
    
    N/A
  diff_parameters.[N].target_value
    string    **Definition**
    
    Target parameter value (value in the default template).
    
    **Range**
    
    N/A
  skipped_parameter_names.[N]
    array<string>    **Definition**
    
    List of parameters that are skipped during the update (the original value is the same as the target value).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diff_parameters": [
    {
      "name": "max_connections",
      "source_value": "100",
      "target_value": "200"
    }
  ],
  "name": "paramTemplate-test",
  "skipped_parameter_names": [
    "innodb_buffer_pool_size"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
