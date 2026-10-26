# DeleteSubscriptionsByTopic

This API is used to delete a subscription from a specified topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/{{subscription_urn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_urn
    required    string    path    Unique resource identifier of the subscriber. To obtain the resource identifier, see [Querying Subscribers](ListSubscriptions.xml).
  --topic_urn
    required    string    path    Unique resource identifier of a topic. To obtain the resource identifier, see [Querying Topics] (smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN DeleteSubscriptionsByTopic --cli-profile=profileName --project_id=value --subscription_urn=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "513e617e04394978a8f146d45906b5aa"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
