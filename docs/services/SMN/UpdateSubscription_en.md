# UpdateSubscription

This API is used to update the subscriber remarks.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/{{subscription_urn}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_urn
    required    string    path    Specifies the resource identifier of the subscriber, which is unique. To obtain the resource identifier, see [Query Subscriptions](ListSubscriptions.xml).
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --remark
    optional    string    body    Specifies the subscriber remarks. The subscriber remarks can contain up to 128 bytes.
  --verification_code
    optional    string    body    Specifies the verification code received by the subscription endpoint.
```

## Examples

1. Run `hcloud SMN UpdateSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN UpdateSubscription --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "remark": "value",
    "verification_code": "value"
  },
  "path": {
    "project_id": "value",
    "subscription_urn": "value",
    "topic_urn": "value"
  }
}
```

```bash
hcloud SMN UpdateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  subscription_urn
    string    Specifies the resource identifier of a subscription, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "fdbabe38ead6482b8574f82a3d1168e9",
  "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
