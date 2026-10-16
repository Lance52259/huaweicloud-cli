# BatchDeleteSubscriptionsFilterPolices

This API is used to delete message filter policies of subscribers.

- Service: SMN (SMN)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/notifications/subscriptions/filter_polices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_urns.[N]
    required    array<string>    body    Specifies the resource identifier of the subscriber, which is unique. To obtain the resource identifier, see [Querying Subscribers](ListSubscriptions.xml).
```

## Examples

1. Run `hcloud SMN BatchDeleteSubscriptionsFilterPolices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN BatchDeleteSubscriptionsFilterPolices --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud SMN BatchDeleteSubscriptionsFilterPolices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
