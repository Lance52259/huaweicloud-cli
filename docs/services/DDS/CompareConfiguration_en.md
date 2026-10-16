# CompareConfiguration

This API is used to compare two parameter templates.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/comparison`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_configuration_id
    required    string    body    **Definition**
    ID of the source parameter template to be compared.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --target_configuration_id
    required    string    body    **Definition**
    ID of the target parameter template to be compared.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DDS CompareConfiguration --cli-profile=profileName --project_id=value --source_configuration_id=value --target_configuration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  differences.[N].parameter_name
    string    **Definition**
    Parameter name.
    **Range**
    N/A
  differences.[N].source_value
    string    **Definition**
    Parameter value in the source parameter template.
    **Range**
    N/A
  differences.[N].target_value
    string    **Definition**
    Parameter value in the target parameter template.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "differences": [
    {
      "parameter_name": "connPoolMaxConnsPerHost",
      "source_value": "600",
      "target_value": "601"
    },
    {
      "parameter_name": "connPoolMaxShardedConnsPerHost",
      "source_value": "600",
      "target_value": "601"
    },
    {
      "parameter_name": "cursorTimeoutMillis",
      "source_value": "600000",
      "target_value": "600001"
    },
    {
      "parameter_name": "userCacheInvalidationIntervalSecs",
      "source_value": "30",
      "target_value": "31"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
