# ShowConfigurationAppliedHistory

This API is used to view application records of a parameter template.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}/applied-histories`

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
    Number of records to be queried.
    **Constraints**
    The value must be a positive integer.
    **Range**
    1 to 100
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset.
    **Constraints**
    The value must be an integer.
    **Range**
    The value cannot be a negative number.
    **Default Value**
    0: The query starts from the first data record.
```

## Examples

```bash
hcloud DDS ShowConfigurationAppliedHistory --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  histories.[N].instance_id
    string    **Definition**
    DB instance ID.
    **Range**
    N/A
  histories.[N].instance_name
    string    **Definition**
    DB instance name.
    **Range**
    N/A
  histories.[N].applied_at
    string    **Definition**
    Application time. The format is "yyyy-MM-ddTHH:mm:ssZ". T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Range**
    N/A
  histories.[N].apply_result
    string    **Definition**
    Application result.
    **Range**
    - SUCCESS: The parameter template is applied to the corresponding instance.
    - FAILED: The parameter template failed to be applied to the corresponding instance.
    - APPLYING: The parameter template is being applied to the corresponding instance.
  histories.[N].failure_reason
    string    **Definition**
    Failure cause.
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "applied_at": "2022-06-07T09:25:45+0000",
      "apply_result": "SUCCESS",
      "instance_id": "a2d0cf32db3e4f2aa3a684240e10b457in02",
      "instance_name": "dds-4525"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
