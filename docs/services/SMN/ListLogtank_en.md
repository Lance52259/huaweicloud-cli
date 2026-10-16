# ListLogtank

This API is used to query cloud logs bound to a specified topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN ListLogtank --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique ID of a request.
  count
    integer    Specifies the number of cloud logs.
  logtanks.[N].id
    string    Specifies the resource identifier of the cloud log, which is unique.
  logtanks.[N].log_group_id
    string    Specifies the LTS log group ID.
  logtanks.[N].log_stream_id
    string    Specifies the LTS log stream ID.
  logtanks.[N].create_time
    string    Specifies the creation time. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  logtanks.[N].update_time
    string    Specifies the update time. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "logtanks": [
    {
      "create_time": "2022-10-10T09:00:00Z",
      "id": "4ea80c8a68b840e19b4efd3a8f0d62ed",
      "log_group_id": "d1b6c352-ee45-4196-9230-c74b7894e356",
      "log_stream_id": "114960b4-1c26-48dd-93c2-4caae24aec49",
      "update_time": "2022-10-10T09:00:00Z"
    }
  ],
  "request_id": "f5c05cb70d264ca58d1080202ceba284"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
