# CreateLogtank

This API is used to bind a cloud log to a specified topic to record information such as the message sending status of the topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the identifier, see [Querying Topics](smn_api_51004.xml).
  --log_group_id
    required    string    body    Specifies the LTS log group ID.
  --log_stream_id
    required    string    body    Specifies the LTS log stream ID.
```

## Examples

```bash
hcloud SMN CreateLogtank --cli-profile=profileName --project_id=value --topic_urn=value --log_group_id=value --log_stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the unique ID of a request.
  id
    string    Specifies the resource identifier of the cloud log, which is unique.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
  "request_id": "42f3b0cd1c894e87aa0275ce33305b21"
}
```
### Error response example (HTTP 403)

```json
{
  "code": "SMN.0167",
  "details": {
    "error_code": "string",
    "error_msg": "string"
  },
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "message": "xxxxxxxx",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
