# ShowCursorByTime

Query cursor by time

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/shards/{{shard_id}}/cursor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Log group ID. See how to obtain the project ID, account ID, log group ID, and log stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --shard_id
    required    string    path    Shrad ID
  --stream_id
    required    string    path    Log stream ID. See how to obtain the project ID, account ID, log group ID, and log stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --from
    required    string    query    Start timestamp, unit is nanoseconds
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ShowCursorByTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ShowCursorByTime --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value",
    "shard_id": "value",
    "stream_id": "value"
  },
  "query": {
    "from": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ShowCursorByTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cursor": 1718935200000000000
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.2464",
    "details": "get Cursor By Time failed."
  }
}
```
### Error response example (HTTP 403)

```json
{
  "message": {
    "code": "LTS.2464",
    "details": "get Cursor By Time failed."
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.2464",
    "details": "get Cursor By Time failed."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
