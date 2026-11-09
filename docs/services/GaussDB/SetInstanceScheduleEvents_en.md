# SetInstanceScheduleEvents

This API is used to perform operations on events, such as authorizing immediate execution, canceling execution, or authorizing scheduled execution.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/schedule-events`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB SetInstanceScheduleEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SetInstanceScheduleEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_instances": [
      {
        "event_id": "c01a5645eb2c4fb6a9373542f5366e50ev07"
      }
    ],
    "event_schedule_window": {
      "end_time": "01:00",
      "planned_day": "SELECT",
      "start_time": "00:00"
    },
    "operation_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB SetInstanceScheduleEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
