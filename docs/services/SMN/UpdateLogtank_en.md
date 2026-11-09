# UpdateLogtank

This API is used to update a cloud log bound to a specified topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks/{{logtank_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --logtank_id
    required    string    path    Specifies the resource identifier of the cloud log, which is unique. To obtain the identifier, see [Querying Cloud Logs](ListLogtank.xml).
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the identifier, see [Querying Topics](smn_api_51004.xml).
  --log_group_id
    required    string    body    Specifies the LTS log group ID.
  --log_stream_id
    required    string    body    Specifies the LTS log stream ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN UpdateLogtank --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN UpdateLogtank --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
    "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49"
  },
  "path": {
    "logtank_id": "value",
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN UpdateLogtank --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique ID of a request.
  logtank.id
    string    Specifies the resource identifier of the cloud log, which is unique.
  logtank.log_group_id
    string    Specifies the LTS log group ID.
  logtank.log_stream_id
    string    Specifies the LTS log stream ID.
  logtank.create_time
    string    Specifies the creation time. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  logtank.update_time
    string    Specifies the update time. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logtank": {
    "create_time": "2022-10-10T09:00:00Z",
    "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
    "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
    "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49",
    "update_time": "2022-10-10T09:00:00Z"
  },
  "request_id": "761bd2658f92411b9b01ae13e7961b11"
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
