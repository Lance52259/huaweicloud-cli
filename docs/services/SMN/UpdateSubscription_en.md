# UpdateSubscription

This API is used to update the subscriber remarks.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/subscriptions/{{subscription_urn}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN UpdateSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN UpdateSubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "remark": "test remark",
    "verification_code": "123456"
  },
  "path": {
    "project_id": "value",
    "subscription_urn": "value",
    "topic_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN UpdateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
