# SetInstanceScheduleEvents

This API is used to perform operations on events, such as authorizing immediate execution, canceling execution, or authorizing scheduled execution.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/schedule-events`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --event_instances.[N].event_id
    required    string    body    **Definition**
    
    Event ID.
    
    To obtain this value, see [Obtaining the Event List](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowInstanceScheduleEvents.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **ev07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --operation_type
    required    string    body    **Definition**
    
    Event operation type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **execute**: immediate execution
    - **cancel**: execution cancellation
    - **reservation**: scheduled execution
    
    **Default Value**
    
    N/A
  --event_schedule_window.end_time
    optional    string    body    **Definition**
    
    End time of the event execution window.
    
    **Constraints**
    
    The value is in hh:mm format. This parameter is mandatory when **start_time** is specified.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    03:00
  --event_schedule_window.planned_day
    optional    string    body    **Definition**
    
    Execution date.
    
    **Constraints**
    
    The value is in yyyy-mm-dd format.
    
    **Range**
    
    The value must be later than or equal to the current date.
    
    **Default Value**
    
    N/A
  --event_schedule_window.start_time
    optional    string    body    **Definition**
    
    Start time of the event execution window.
    
    **Constraints**
    
    The value is in hh:mm format. This parameter is mandatory when **end_time** is specified.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    01:00
```

## Examples

1. Run `hcloud GaussDB SetInstanceScheduleEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SetInstanceScheduleEvents --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "value"
      }
    ],
    "event_schedule_window": {
      "end_time": "value",
      "planned_day": "value",
      "start_time": "value"
    },
    "operation_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SetInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].event_id
    string    **Definition**
    
    Event ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **ev07**. Only letters and digits are allowed.
  results.[N].instance_id
    string    **Definition**
    
    Instance ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **in07**. Only letters and digits are allowed.
  results.[N].job_id
    string    **Definition**
    
    ID of the data synchronization task.
    
    **Range**
    
    N/A
  results.[N].success
    boolean    **Definition**
    
    Whether the delivery is successful.
    
    **Range**
    
    - **true**: The delivery is successful.
    - **false**: The delivery failed.
  results.[N].error_code
    string    **Definition**
    
    Error code.
    
    **Range**
    
    N/A
  results.[N].error_msg
    string    **Definition**
    
    Error message.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "error_code": null,
      "error_msg": null,
      "event_id": "18855d0aa0c14685998e727a70d2760cev07",
      "instance_id": "5437da4b09c9450d9a4b87432bbf1336in07",
      "job_id": "2f092208-43b4-467f-b317-11001e5667ea",
      "success": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
