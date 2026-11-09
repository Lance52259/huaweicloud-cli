# UpdateQueuePlan

This API is used to modify a scheduled CU change for a queue with a specified ID.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/queues/{{queue_name}}/plans/{{plan_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --plan_id
    required    string    path    ID of the scheduled CU change to be modified.
  --queue_name
    required    string    path    Name of the queue for which the scheduled CU change is to be deleted.
  --plan_name
    required    string    body    Name of a CU change. The name can contain only digits, letters, and underscores (_), but cannot contain only digits or start with an underscore (_).
  --repeat_day.[N]
    required    array<string>    body    Repetition period of a scheduled CU change. You can select one or more days from Monday to Sunday, or do not select any day. If this parameter is not specified, the scheduled CU change will be executed at the time specified by start_hour: start_minute after the current time. Example: "repeat_day": ["MONDAY", "TUESDAY", "WEDNESDAY","SUNDAY"]
  --start_hour
    required    integer    body    Start hour of the scheduled CU change.
  --start_minute
    required    integer    body    Start minute of a scheduled CU change.
  --target_cu
    required    integer    body    Target value of the CU in the scheduled CU change.
  --activate
    optional    boolean    body    Whether the scheduled CU change is activated. The default value is true, indicating that the change is activated.
  --valid_date_begin
    optional    integer    body    Start time of the validity period (13-digit timestamp).
  --valid_date_end
    optional    integer    body    End time of the validity period (13-digit timestamp).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateQueuePlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateQueuePlan --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "activate": false,
    "plan_name": "Example plan name. For example, you can set plan_name to plan_A.",
    "repeat_day": [
      {}
    ],
    "start_hour": "\"start_hour\": 20",
    "start_minute": "\"start_minute\": 30",
    "target_cu": "\"target_cu\": 64",
    "valid_date_begin": "Example start time of the validity period. If the value of the timestamp 2020-06-01 02:30:00 is 1590949800000, set the start time of the validity period to 1590949800000.",
    "valid_date_end": "Example end time of the validity period. If the value of the timestamp 2020-06-10 02:30:00 is 1591727400000, set this parameter to 1591727400000."
  },
  "path": {
    "plan_id": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateQueuePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successfully executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  plan_id
    integer    ID of a scheduled CU change.
  queue_name
    string    Name of the queue corresponding to the scheduled CU change.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "",
  "plan_id": 3,
  "queue_name": "queue1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Queue plans create failed. The plan plan_A can not generate a scale plan, please check all time settings for the plan."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
