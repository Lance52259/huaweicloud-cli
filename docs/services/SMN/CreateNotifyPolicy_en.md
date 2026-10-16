# CreateNotifyPolicy

This API is used to create a notification policy.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/notify-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --polling.[N].order
    required    integer    body    Specifies the sequence number of the subscription endpoint being polled.
  --polling.[N].subscription_urns.[N]
    required    array<string>    body    Specifies the URN list of subscription endpoints.
  --protocol
    required    string    body    Specifies the notification policy type. Only the voice notification policies are supported.
```

## Examples

1. Run `hcloud SMN CreateNotifyPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN CreateNotifyPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "polling": [
      {
        "order": 1,
        "subscription_urns": [
          {}
        ]
      }
    ],
    "protocol": "value"
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

```bash
hcloud SMN CreateNotifyPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the unique request ID.
  id
    string    Specifies the notification policy ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "7824d9c2f4e94fdfabd9fcdd4da0d564",
  "request_id": "f6832d5dd17f4090b0e29c6f9a026b17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
