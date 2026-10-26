# ShowLogStreamShards

Obtain all query shards for stream consumption.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/shards`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Specifies the log group ID. For details about how to obtain the log group ID, see Obtaining a Project ID, Obtaining an Account ID, Log Group ID, and Log Stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --stream_id
    required    string    path    For the Log Stream ID, please refer to: Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID
    Default Value: None
    Minimum Length: 36
    Maximum Length: 36
```

## Examples

```bash
hcloud LTS ShowLogStreamShards --cli-profile=profileName --project_id=value --group_id=value --stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": 200,
  "isQueryComplete": true,
  "result": [
    "lts-0",
    "lts-1"
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "message": {
    "code": "LTS.0011",
    "details": "invalid projectId"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "message": {
    "code": "LTS.2467",
    "details": "log stream is not exists"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.2467",
    "details": "query shards of log stream error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
