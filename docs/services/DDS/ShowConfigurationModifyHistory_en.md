# ShowConfigurationModifyHistory

This API is used to view change history of a parameter template.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/histories`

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
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried.
    **Constraints**
    If this parameter is not transferred, the first 100 records are queried by default.
    **Range**
    1 to 100
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset.
    **Constraints**
    If offset is set to N, the query starts from the N+1 piece of data. The value is 0 by default, indicating that the query starts from the first piece of data. The value must be a positive number or 0.
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

```bash
hcloud DDS ShowConfigurationModifyHistory --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].parameter_name
    string    **Definition**
    Parameter name.
    **Range**
    N/A
  histories.[N].old_value
    string    **Definition**
    Value before modification.
    **Range**
    N/A
  histories.[N].new_value
    string    **Definition**
    New value.
    **Range**
    N/A
  histories.[N].updated_at
    string    **Definition**
    Modification time. The format is "yyyy-MM-ddTHH:mm:ssZ". T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "new_value": "350",
      "old_value": "500",
      "parameter_name": "rateLimit.mbps",
      "updated_at": "2022-06-07T09:25:45+0000"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
