# HandlerAlarm

auto-process alarm.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/alarm-mgmt/alarm/{{alarm_id}}/auto-process`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --alarm_id
    required    string    path    alarm id
  --associated_task_id
    required    string    body    task id
  --associated_task_name
    required    string    body    task name
  --associated_task_type
    required    string    body    task type
  --input_param.{*}
    required    string    body    input param
  --task_type
    required    string    body    Task Type
  --associated_task_enterprise_project_id
    optional    string    body    enterprise project id
  --region_id
    optional    string    body    region
  --runbook_instance_mode
    optional    string    body    runbook instance mode
  --sub_task_info.sub_associated_task_id
    optional    string    body    task id
  --sub_task_info.sub_associated_task_name
    optional    string    body    task name
  --sub_task_info.sub_associated_task_type
    optional    string    body    task type
  --sub_task_info.sub_task_type
    optional    string    body    task type
  --target_instances.[N].batch_strategy
    optional    string    body    AUTO_BATCH, MANUAL_BATCH, NONE
  --target_instances.[N].order_no
    optional    integer    body    order no
  --target_instances.[N].target_instances
    optional    string    body    target instances
  --target_instances.[N].target_selection
    optional    string    body    ALL, MANUAL, NONE
```

## Examples

1. Run `hcloud COC HandlerAlarm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC HandlerAlarm --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "associated_task_enterprise_project_id": "value",
    "associated_task_id": "value",
    "associated_task_name": "value",
    "associated_task_type": "value",
    "input_param": {
      "{*}": "value"
    },
    "region_id": "value",
    "runbook_instance_mode": "value",
    "sub_task_info": {
      "sub_associated_task_id": "value",
      "sub_associated_task_name": "value",
      "sub_associated_task_type": "value",
      "sub_task_type": "value"
    },
    "target_instances": [
      {
        "batch_strategy": "value",
        "order_no": 1,
        "target_instances": "value",
        "target_selection": "value"
      }
    ],
    "task_type": "value"
  },
  "path": {
    "alarm_id": "value"
  }
}
```

```bash
hcloud COC HandlerAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
