# AddSubscriptionFromSubscriptionUser

This API is used to add a subscriber to a specified topic. The subscriber is already in the subscriber list.

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/from-subscription-users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the unique resource identifier of the topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --ids.[N]
    required    array<string>    body    Specifies the ID list of subscribers.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN AddSubscriptionFromSubscriptionUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN AddSubscriptionFromSubscriptionUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN AddSubscriptionFromSubscriptionUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
