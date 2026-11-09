# ListQueuePlans

This API is used to query the scheduled CU changes and list the changes of a specified queue.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1/{{project_id}}/queues/{{queue_name}}/plans`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Name of the queue for which the scheduled CU change is to be queried.
```

## Examples

```bash
hcloud DLI ListQueuePlans --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successfully executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  plans.[N].activate
    boolean    Whether the current scaling plan is activated.
  plans.[N].id
    integer    ID of a scheduled CU change.
  plans.[N].last_execute_time
    integer    Time when the scaling plan was last executed.
  plans.[N].plan_name
    string    Name of a scaling plan.
  plans.[N].repeat_day.[N]
    array<string>    Repetition period of a scheduled scaling plan.
  plans.[N].start_hour
    integer    Start hour of a queue scaling plan, in the 24-hour format.
  plans.[N].start_minute
    integer    Start minute of a scheduled scaling plan.
  plans.[N].target_cu
    integer    Target value of the CU in the scheduled CU change.
  plans.[N].valid_date_begin
    integer    Start time of the validity period (13-digit timestamp).
  plans.[N].valid_date_end
    integer    End time of the validity period (13-digit timestamp).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "",
  "plans": [
    {
      "activate": true,
      "id": 1,
      "last_execute_time": 1593573428857,
      "plan_name": "plan_Aa",
      "repeat_day": [
        "MONDAY",
        "TUESDAY",
        "WEDNESDAY",
        "SUNDAY"
      ],
      "start_hour": 11,
      "start_minute": 15,
      "target_cu": 32
    },
    {
      "activate": true,
      "id": 6,
      "last_execute_time": 1593584829260,
      "plan_name": "plan_Ab",
      "repeat_day": [
        "MONDAY",
        "TUESDAY",
        "WEDNESDAY",
        "SUNDAY",
        "THURSDAY",
        "FRIDAY",
        "SATURDAY"
      ],
      "start_hour": 14,
      "start_minute": 25,
      "target_cu": 16
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0008",
  "error_msg": "There is no queue named queue1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
