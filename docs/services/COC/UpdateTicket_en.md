# UpdateTicket

Update change ticket

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/{{ticket_type}}/tickets/{{ticket_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_id
    required    string    path    change ticket id
  --ticket_type
    required    string    path    ticket type
  --history_info.action
    optional    string    body    Operation type
  --sub_tickets.[N].change_fail_type
    optional    string    body    Change failure type
  --sub_tickets.[N].change_result
    optional    string    body    Change result
  --sub_tickets.[N].comment
    optional    string    body    Change failure reason description
  --sub_tickets.[N].is_monitor_found
    optional    boolean    body    Whether detected by monitoring
  --sub_tickets.[N].is_rollback_success
    optional    boolean    body    Whether rollback succeeded
  --sub_tickets.[N].is_verified_in_change_time
    optional    boolean    body    Whether verifiable within time window
  --sub_tickets.[N].rollback_end_time
    optional    integer    body    Rollback end time
  --sub_tickets.[N].rollback_start_time
    optional    integer    body    Rollback start time
  --sub_tickets.[N].ticket_id
    optional    string    body    Sub-order
  --sub_tickets.[N].verified_docs
    optional    string    body    Verification document id
  --ticket_info.phase
    optional    string    body    Type of work order operation
  --ticket_info.work_flow_status
    optional    string    body    Work order status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateTicket --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateTicket --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "history_info": {
      "action": "change_set_change_result_success"
    },
    "sub_tickets": [
      {
        "change_fail_type": "fr_dependent_service_issue",
        "change_result": "change_result_failed",
        "comment": "comment info",
        "is_monitor_found": true,
        "is_rollback_success": true,
        "is_verified_in_change_time": true,
        "rollback_end_time": 1677674295413,
        "rollback_start_time": 1677674295413,
        "ticket_id": "b74acf6b-215c-4f4f-bff0-ad8bef57c8ad",
        "verified_docs": "170b5-8756-489a-9f23-12e7"
      }
    ],
    "ticket_info": {
      "phase": "phase_change_end",
      "work_flow_status": "COMPLETE"
    }
  },
  "path": {
    "ticket_id": "value",
    "ticket_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateTicket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.is_start_process_async
    boolean    Whether to asynchronously start process
  data.is_update_null
    boolean    Whether to resubmit empty fields
  data.is_return_full_info
    boolean    Whether to return all fields
  data.is_start_process
    boolean    Whether to start process
  data.ticket_id
    string    Updated change order number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "history_info": null,
    "ticket_info": {
      "enum_data_list": [],
      "is_return_full_info": false,
      "is_start_process": true,
      "is_start_process_async": true,
      "is_update_null": false,
      "sub_tickets": [],
      "ticket_id": "CM202506261919380164485133"
    }
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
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
