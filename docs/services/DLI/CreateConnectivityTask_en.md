# CreateConnectivityTask

This API is used to send an address connectivity test request to a specified cluster, and insert the test address into the table.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/queues/{{queue_name}}/connection-test`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Queue name.
  --address
    required    string    body    Test address.
```

## Examples

```bash
hcloud DLI CreateConnectivityTask --cli-profile=profileName --project_id=value --queue_name=value --address=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successfully sent. Value true indicates that the request is successfully sent.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  task_id
    integer    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string",
  "task_id": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
