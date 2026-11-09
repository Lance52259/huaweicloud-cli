# CreateIefSystemEvents

This API is used to report IEF system events.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/system-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateIefSystemEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateIefSystemEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data": {
      "attributes": "string",
      "event_type": "string",
      "name": "string",
      "operation": "string",
      "timestamp": 0,
      "topic": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateIefSystemEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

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
