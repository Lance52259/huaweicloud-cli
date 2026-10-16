# UpdateChange

update change order

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v2/changes/{{change_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --change_id
    required    string    path    change ticket id
  --history_info.action
    optional    string    body    operation type
  --sub_tickets.[N].change_fail_type
    optional    string    body    Change failure type
  --sub_tickets.[N].change_result
    optional    string    body    Change result
  --sub_tickets.[N].comment
    optional    string    body    Failure reason description
  --sub_tickets.[N].is_monitor_found
    optional    boolean    body    Whether discovered by monitoring
  --sub_tickets.[N].is_rollback_success
    optional    boolean    body    Whether rollback was successful
  --sub_tickets.[N].is_verified_in_change_time
    optional    boolean    body    Whether verifiable within the time window
  --sub_tickets.[N].rollback_end_time
    optional    integer    body    Rollback end time
  --sub_tickets.[N].rollback_start_time
    optional    integer    body    Rollback start time
  --sub_tickets.[N].ticket_id
    optional    string    body    Subticket ID
  --sub_tickets.[N].verified_docs
    optional    string    body    Document ID
  --ticket_info.phase
    optional    string    body    Stage
  --ticket_info.work_flow_status
    optional    string    body    Status
```

## Examples

1. Run `hcloud COC UpdateChange --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateChange --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "history_info": {
      "action": "value"
    },
    "sub_tickets": [
      {
        "change_fail_type": "value",
        "change_result": "value",
        "comment": "value",
        "is_monitor_found": true,
        "is_rollback_success": true,
        "is_verified_in_change_time": true,
        "rollback_end_time": 1,
        "rollback_start_time": 1,
        "ticket_id": "value",
        "verified_docs": "value"
      }
    ],
    "ticket_info": {
      "phase": "value",
      "work_flow_status": "value"
    }
  },
  "path": {
    "change_id": "value"
  }
}
```

```bash
hcloud COC UpdateChange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
