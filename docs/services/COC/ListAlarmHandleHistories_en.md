# ListAlarmHandleHistories

List Alarm History.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/alarm-mgmt/alarm/{{alarm_id}}/handle-histories`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --alarm_id
    required    string    path    alarm id
  --limit
    required    integer    query    limit
  --offset
    required    integer    query    offset
```

## Examples

```bash
hcloud COC ListAlarmHandleHistories --cli-profile=profileName --alarm_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    count
  alarm_handle_histories.[N].work_order_id
    string    workorder id
  alarm_handle_histories.[N].create_name
    string    creator name
  alarm_handle_histories.[N].create_alias
    string    creator alias
  alarm_handle_histories.[N].task_type
    string    task type
  alarm_handle_histories.[N].start_time
    integer    start time
  alarm_handle_histories.[N].end_time
    integer    end time
  alarm_handle_histories.[N].duration
    integer    duration
  alarm_handle_histories.[N].status
    string    status
  alarm_handle_histories.[N].associated_task_id
    string    task id
  alarm_handle_histories.[N].associated_task_name
    string    task name
  alarm_handle_histories.[N].sub_task_info.sub_task_type
    string    task type
  alarm_handle_histories.[N].sub_task_info.sub_associated_task_id
    string    task id
  alarm_handle_histories.[N].sub_task_info.sub_associated_task_name
    string    task name
  alarm_handle_histories.[N].sub_task_info.sub_associated_task_type
    string    task type
  resolved_record.resolved_time
    integer    resolved time
  resolved_record.create_name
    string    create name
  resolved_record.remarks
    string    remarks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_handle_histories": [
    {
      "associated_task_id": "string",
      "associated_task_name": "string",
      "create_alias": "string",
      "create_name": "string",
      "duration": 0,
      "end_time": 0,
      "start_time": 0,
      "status": "string",
      "sub_task_info": {
        "sub_associated_task_id": "string",
        "sub_associated_task_name": "string",
        "sub_associated_task_type": "CUSTOMIZATION",
        "sub_task_type": "script"
      },
      "task_type": "string",
      "work_order_id": "string"
    }
  ],
  "count": 0,
  "resolved_record": {
    "create_name": "string",
    "remarks": "string",
    "resolved_time": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
