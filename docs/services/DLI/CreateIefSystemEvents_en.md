# CreateIefSystemEvents

This API is used to report IEF system events.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/system-events`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data.event_type
    required    string    body    Resource type.
  --data.name
    required    string    body    Resource name.
  --data.operation
    required    string    body    Operation type of a resource.
  --data.timestamp
    required    integer    body    Timestamp when an event is generated.
  --data.topic
    required    string    body    Topic to which a message is sent.
  --data.attributes
    optional    string    body    Resource attribute.
```

## Examples

1. Run `hcloud DLI CreateIefSystemEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateIefSystemEvents --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data": {
      "attributes": "value",
      "event_type": "value",
      "name": "value",
      "operation": "value",
      "timestamp": 1,
      "topic": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateIefSystemEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The IEF system event is processed."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.28208",
  "error_msg": "The IEF system failed to process events."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
