# ExecuteTicketAction

Change order approval and cancellation and all operations for issue orders are completed through this interface

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/{{ticket_type}}/actions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ticket_type
    required    string    path    Ticket type
  --action
    optional    string    body    Action name
  --params
    optional    object    body    Currently executing action information
  --task_id
    optional    string    body    Task ID
  --ticket_id
    optional    string    body    Work order number for current operation
  --user_id
    optional    string    body    user id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ExecuteTicketAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ExecuteTicketAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "gocm_issues_accepte",
    "params": {
      "level": "issues_level_4000",
      "up_down_grade_reason_comment": "Upgrade/downgrade explanation information",
      "up_down_updated_level": "issues_level_3000"
    },
    "task_id": 1.9410458913044643e+22,
    "ticket_id": "ISU20250704160617014971439",
    "user_id": "xxxx"
  },
  "path": {
    "ticket_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ExecuteTicketAction --cli-profile=profileName --cli-jsonInput=request.json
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
