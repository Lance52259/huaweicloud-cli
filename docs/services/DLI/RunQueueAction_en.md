# RunQueueAction

This API is used to restart, scale out, and scale in queues.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/queues/{{queue_name}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    -
  --action
    required    string    body    Action. The value can be restart, scale_out, or scale_in.
  --cu_count
    optional    integer    body    Actual CUs of a queue.
  --force
    optional    boolean    body    Whether to forcibly restart the queue. This parameter is optional when action is set to restart. The default value is false.
```

## Examples

1. Run `hcloud DLI RunQueueAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RunQueueAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "cu_count": 1,
    "force": true
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI RunQueueAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Restart success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0008",
  "error_msg": "There is no queue named test"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DLI.0015",
  "error_msg": "Token info for token is null, return."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
