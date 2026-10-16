# BatchDeleteSubscriptionsByTopic

This API is used to batch delete subscriptions from a specified topic. The deletion result of each subscription endpoint is displayed in the response body.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Unique resource identifier of a topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --subscription_urns.[N].subscription_urn
    required    string    body    Unique resource identifier of a subscriber.
```

## Examples

```bash
hcloud SMN BatchDeleteSubscriptionsByTopic --cli-profile=profileName --project_id=value --topic_urn=value --subscription_urns.[N].subscription_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  subscriptions_result.[N].request_id
    string    Unique request ID.
  subscriptions_result.[N].http_code
    integer    Response code.
  subscriptions_result.[N].code
    string    Service error code.
  subscriptions_result.[N].message
    string    Service error description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subscriptions_result": [
    {
      "http_code": 200,
      "request_id": "0751f55b56ca4138a09737884a1fbeac"
    },
    {
      "http_code": 200,
      "request_id": "0751f55b56ca4138a09737884a1fbeac"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
