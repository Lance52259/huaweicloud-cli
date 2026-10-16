# AddSubscriptionFromSubscriptionUser

This API is used to add a subscriber to a specified topic. The subscriber is already in the subscriber list.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/from-subscription-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the unique resource identifier of the topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --ids.[N]
    required    array<string>    body    Specifies the ID list of subscribers.
```

## Examples

1. Run `hcloud SMN AddSubscriptionFromSubscriptionUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN AddSubscriptionFromSubscriptionUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

```bash
hcloud SMN AddSubscriptionFromSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  subscriptions_result.[N].http_code
    integer    Specifies the HTTP code.
  subscriptions_result.[N].request_id
    string    Specifies the unique request ID.
  subscriptions_result.[N].subscription_urn
    string    Specifies the resource identifier of a subscription, which is unique.
  subscriptions_result.[N].error_code
    string    Specifies the error code.
  subscriptions_result.[N].error_msg
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "subscriptions_result": [
    {
      "http_code": 201,
      "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
      "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
