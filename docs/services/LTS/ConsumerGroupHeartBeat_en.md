# ConsumerGroupHeartBeat

The consumer sends a heartbeat message to the server.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups/{{consumer_group_name}}/heartbeat`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --consumer_group_name
    required    string    path    Consumer Group Name
  --group_id
    required    string    path    Specifies the log group ID. For details about how to obtain the log group ID, see Obtaining a Project ID, Obtaining an Account ID, Log Group ID, and Log Stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --stream_id
    required    string    path    Log stream ID. For details about how to obtain the log stream ID, see Obtaining a Project ID, Obtaining an Account ID, Log Group ID, and Log Stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --consumer_name
    required    string    query    Consumer Name
  --[N]
    required    array<string>    body    -
```

## Examples

1. Run `hcloud LTS ConsumerGroupHeartBeat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ConsumerGroupHeartBeat --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "consumer_group_name": "value",
    "group_id": "value",
    "project_id": "value",
    "stream_id": "value"
  },
  "query": {
    "consumer_name": "value"
  }
}
```

```bash
hcloud LTS ConsumerGroupHeartBeat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "lts-1",
  "lts-2"
]
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.2449",
    "details": "heart beat failed."
  }
}
```
### Error response example (HTTP 403)

```json
{
  "message": {
    "code": "LTS.2448",
    "details": "heart beat failed."
  }
}
```
### Error response example (HTTP 404)

```json
{
  "message": {
    "code": "LTS.2463",
    "details": "Consumer group does not exist or retrieval failed."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
