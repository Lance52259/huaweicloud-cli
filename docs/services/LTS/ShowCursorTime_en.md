# ShowCursorTime

Query server time by cursor

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/shards/{{shard_id}}/time`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Log group ID. See how to obtain the project ID, account ID, log group ID, and log stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --shard_id
    required    string    path    Shard ID
  --stream_id
    required    string    path    Log stream ID. See how to obtain the project ID, account ID, log group ID, and log stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --cursor
    required    string    query    Cursor value
```

## Examples

1. Run `hcloud LTS ShowCursorTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ShowCursorTime --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value",
    "shard_id": "value",
    "stream_id": "value"
  },
  "query": {
    "cursor": "value"
  }
}
```

```bash
hcloud LTS ShowCursorTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cursor_time": 0
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.2465",
    "details": "get Time By Cursor failed."
  }
}
```
### Error response example (HTTP 403)

```json
{
  "message": {
    "code": "LTS.2465",
    "details": "get Time By Cursor failed."
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.2465",
    "details": "get Time By Cursor failed."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
