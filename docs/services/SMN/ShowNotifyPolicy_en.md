# ShowNotifyPolicy

This API is used to query a notification policy.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/notify-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Specifies the resource identifier of the topic, which is unique. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
```

## Examples

```bash
hcloud SMN ShowNotifyPolicy --cli-profile=profileName --project_id=value --topic_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  id
    string    Specifies the notification policy ID.
  protocol
    string    Specifies the notification policy type. Only the voice notification policies are supported.
  polling.[N].order
    integer    Specifies the sequence number of the subscription endpoint being polled.
  polling.[N].subscriptions.[N].subscription_urn
    string    Specifies the sequence number of the subscription endpoint being polled.
  polling.[N].subscriptions.[N].endpoint
    string    Specifies the URN list of subscription endpoints.
  polling.[N].subscriptions.[N].remark
    string    Specifies the remark.
  polling.[N].subscriptions.[N].status
    integer    Specifies the subscription status. 
    **0** indicates the subscription has not been confirmed. 
    **1** indicates that the subscription has been confirmed. 
    **3** indicates that the subscription has been canceled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "9d1ff67d195d44c1aed4edd92cc44cd1",
  "polling": [
    {
      "order": 1,
      "subscriptions": [
        {
          "endpoint": "13612345611",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b521f"
        },
        {
          "endpoint": "13612345622",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b5222"
        }
      ]
    },
    {
      "order": 2,
      "subscriptions": [
        {
          "endpoint": "13612345633",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b521f"
        },
        {
          "endpoint": "13612345644",
          "remark": "",
          "status": 1,
          "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:eee:45c05e14762c478aa2ef6b16153b5222"
        }
      ]
    }
  ],
  "protocol": "callnotify",
  "request_id": "2f97a871015348529bccc070417ef16f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
