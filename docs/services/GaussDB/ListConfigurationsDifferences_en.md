# ListConfigurationsDifferences

This API is used to compare two parameter templates.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/comparison`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --source_configuration_id
    required    string    body    ID of the source parameter template to be compared.
    
    To obtain the value, see [Querying Parameter Templates] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlConfigurations.html).
    
    After the request is processed, the value of **id** in the response body is the value of **source_configuration_id**.
  --target_configuration_id
    required    string    body    ID of the target parameter template to be compared.
    
    To obtain the value, see [Querying Parameter Templates] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlConfigurations.html).
    
    After the request is processed, the value of **id** in the response body is the value of **target_configuration_id**.
```

## Examples

```bash
hcloud GaussDB ListConfigurationsDifferences --cli-profile=profileName --project_id=value --source_configuration_id=value --target_configuration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  differences.[N].parameter_name
    string    Parameter name.
  differences.[N].source_value
    string    Parameter value in the source parameter template.
  differences.[N].target_value
    string    Parameter value in the target parameter template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "differences": [
    {
      "parameter_name": "innodb_purge_threads",
      "source_value": 1,
      "target_value": 4
    },
    {
      "parameter_name": "connect_timeout",
      "source_value": 10,
      "target_value": 20
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
