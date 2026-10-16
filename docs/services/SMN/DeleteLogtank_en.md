# DeleteLogtank

This API is used to unbind a cloud log from a specified topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/logtanks/{{logtank_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --logtank_id
    required    string    path    Specifies the resource identifier of the cloud log, which is unique. To obtain the identifier, see [Querying Cloud Logs](ListLogtank.xml).
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN DeleteLogtank --cli-profile=profileName --project_id=value --logtank_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique ID of a request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "fe5cec832a5249169d433b6b0b5902a3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
