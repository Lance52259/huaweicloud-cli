# BatchDeleteSubscriptionsFilterPolices

This API is used to delete message filter policies of subscribers.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/subscriptions/filter_polices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_urns.[N]
    required    array<string>    body    Specifies the resource identifier of the subscriber, which is unique. To obtain the resource identifier, see [Querying Subscribers](ListSubscriptions.xml).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN BatchDeleteSubscriptionsFilterPolices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN BatchDeleteSubscriptionsFilterPolices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subscription_urns": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN BatchDeleteSubscriptionsFilterPolices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  batch_result.[N].code
    string    Specifies the returned code.
  batch_result.[N].message
    string    Specifies the code message.
  batch_result.[N].subscription_urn
    string    Specifies the subscriber URN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batch_result": [
    {
      "code": "SMN.00000000",
      "message": "success",
      "subscription_urn": "urn:smn:regionId:98386b0630aa41d990d4729497fcd7ba:test:90b22be1efab4cd6924703c5b228e59f"
    },
    {
      "code": "SMN.00000000",
      "message": "success",
      "subscription_urn": "urn:smn:regionId:98386b0630aa41d990d4729497fcd7ba:test:c872b769e60d45f682f1da44eb4dbee3"
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
