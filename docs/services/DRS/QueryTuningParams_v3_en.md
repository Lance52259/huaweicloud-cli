# QueryTuningParams

This API is used to query advanced settings.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/job/{{job_id}}/tuning-params/query-params`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID. If the task is a primary/standby task, the parent task ID is used.
```

## Examples

```bash
hcloud DRS QueryTuningParams/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  full_sync.[N].param_name
    string    Parameter name.
  full_sync.[N].param_value
    string    Parameter value.
  full_sync.[N].availability
    string    Whether it is available.
  full_sync.[N].range
    string    Value range.
  incre_capture.[N].param_name
    string    Parameter name.
  incre_capture.[N].param_value
    string    Parameter value.
  incre_capture.[N].availability
    string    Whether it is available.
  incre_capture.[N].range
    string    Value range.
  incre_apply.[N].param_name
    string    Parameter name.
  incre_apply.[N].param_value
    string    Parameter value.
  incre_apply.[N].availability
    string    Whether it is available.
  incre_apply.[N].range
    string    Value range.
  incre_relay.[N].param_name
    string    Parameter name.
  incre_relay.[N].param_value
    string    Parameter value.
  incre_relay.[N].availability
    string    Whether it is available.
  incre_relay.[N].range
    string    Value range.
  modify_result
    string    Indicates whether a parameter is successfully modified. This field is not returned when you query the parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "incre_capture": [
    {
      "availability": "true",
      "param_name": "hisKmsInfo",
      "param_value": " "
    }
  ],
  "incre_relay": [
    {
      "availability": "true",
      "param_name": "fetchLogByTable",
      "param_value": "false",
      "range": "true,false"
    },
    {
      "availability": "true",
      "param_name": "excludeUsers",
      "param_value": " "
    },
    {
      "availability": "true",
      "param_name": "slotAdvanceInterval",
      "param_value": "1",
      "range": "[1,2147483647]"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
