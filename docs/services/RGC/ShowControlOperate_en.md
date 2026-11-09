# ShowControlOperate

This API is used to query the operating status by operation ID.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/operation-control-status/{{operation_control_status_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --operation_control_status_id
    required    string    path    Request ID for performing operations on a governance policy.
```

## Examples

```bash
hcloud RGC ShowControlOperate --cli-profile=profileName --operation_control_status_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  control_operation.operation_control_status_id
    string    ID of an entity performing operations on a governance policy.
  control_operation.operation_type
    string    Type of operations on a governance policy. It can be enabling or disabling operations.
  control_operation.status
    string    Implementation status of a governance policy. It can be SUCCEEDED, FAILED, or IN_PROGRESS.
  control_operation.message
    string    Error messages about the failure to implement a governance policy.
  control_operation.start_time
    string    Time when an operation is started.
  control_operation.end_time
    string    Time when an operation is ended.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control_operation": {
    "end_time": "string",
    "message": "string",
    "operation_control_status_id": "string",
    "operation_type": "string",
    "start_time": "string",
    "status": "string"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
