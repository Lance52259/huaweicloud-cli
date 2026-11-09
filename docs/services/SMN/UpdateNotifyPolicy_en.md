# UpdateNotifyPolicy

This API is used to modify a notification policy. You need to include all parameters required in the request body.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/topics/{{topic_urn}}/notify-policy/{{notify_policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --notify_policy_id
    required    string    path    Specifies the notification policy ID.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN UpdateNotifyPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN UpdateNotifyPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "polling": [
      {
        "order": 0,
        "subscription_urns": [
          {}
        ]
      }
    ],
    "protocol": "callnotify"
  },
  "path": {
    "notify_policy_id": "value",
    "project_id": "value",
    "topic_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN UpdateNotifyPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "f6832d5dd17f4090b0e29c6f9a026b17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
