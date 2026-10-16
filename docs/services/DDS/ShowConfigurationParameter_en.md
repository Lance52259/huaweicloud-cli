# ShowConfigurationParameter

This API is used to obtain parameter details of a specified parameter template.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Definition**
    Parameter template ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DDS ShowConfigurationParameter --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    The parameter template ID.
    **Range**
    N/A
  name
    string    **Definition**
    Parameter template name.
    **Range**
    N/A
  datastore_name
    string    **Definition**
    Database type.
    **Range**
    N/A
  datastore_version
    string    **Definition**
    Database version.
    **Range**
    N/A
  description
    string    **Definition**
    The parameter template description.
    **Range**
    N/A
  created
    string    **Definition**
    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
    **Range**
    N/A
  updated
    string    **Definition**
    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
    **Range**
    N/A
  parameters.[N].name
    string    **Definition**
    The parameter name.
    **Range**
    N/A
  parameters.[N].value
    string    **Definition**
    The parameter value.
    **Range**
    N/A
  parameters.[N].description
    string    **Definition**
    The parameter description.
    **Range**
    N/A
  parameters.[N].type
    string    **Definition**
    Parameter type.
    **Range**
    - integer
    - string
    - boolean
    - float
    - list
  parameters.[N].value_range
    string    **Definition**
    Value range.
    **Range**
    - For the integer type, the value ranges from 0 to 1.
    - For the boolean type, the value is true or false.
  parameters.[N].restart_required
    boolean    **Definition**
    Whether the instance needs to be restarted.
    **Range**
    - If the value is true, restart is required.
    - If the value is false, restart is not required.
  parameters.[N].readonly
    boolean    **Definition**
    Whether the parameter is read-only.
    **Range**
    - If the value is true, the parameter is read-only.
    - If the value false, the parameter is not read-only.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "configuration_parameters": [
        {
          "data_type": "integer",
          "description": "Specify the expiration time of idle cursors. DDS will delete idle cursors.",
          "parameter_name": "cursorTimeoutMillis",
          "readonly": false,
          "restart_required": false,
          "value": 600000,
          "value_range": "600000-1000000"
        }
      ],
      "created": "2017-01-01T10:00:00",
      "datastore_version_name": "4.0",
      "description": "",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
      "name": "paramsGroup-test",
      "type": "mongos",
      "updated": "2017-01-01T10:00:00"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
