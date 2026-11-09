# HandlerAlarm

auto-process alarm.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/alarm-mgmt/alarm/{{alarm_id}}/auto-process`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC HandlerAlarm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC HandlerAlarm --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associated_task_enterprise_project_id": "Customization",
    "associated_task_id": "Customization",
    "associated_task_name": "patch",
    "associated_task_type": "script",
    "input_param": {
      "{*}": "value"
    },
    "region_id": "string",
    "runbook_instance_mode": "mode",
    "sub_task_info": {
      "sub_associated_task_id": "string",
      "sub_associated_task_name": "string",
      "sub_associated_task_type": "CUSTOMIZATION",
      "sub_task_type": "script"
    },
    "target_instances": [
      {
        "batch_strategy": "AUTO_BATCH",
        "order_no": 0,
        "target_instances": "string",
        "target_selection": "ALL"
      }
    ],
    "task_type": "script"
  },
  "path": {
    "alarm_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC HandlerAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
