# ConfirmSubscription

This API is used to confirm the subscription of messages published to the topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /rest/v2/notifications/subscription/confirm`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --token
    required    string    query    Specifies a token for subscription confirmation. (token information carried in a subscription link)
  --endpoint
    optional    string    query    Specifies the subscription endpoint address. This parameter is available only when the subscription type is SMS or email. It is used together with the **token** and **topic_urn** parameters. You can set any two or all of the three parameters to confirm a subscription.
  --topic_urn
    optional    string    query    Specifies the unique resource identifier of a topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml). When the subscription type is SMS or email, this parameter is used together with the **token** and **endpoint** parameters. You can set any two or all of the three parameters to confirm a subscription. For other subscription types, this parameter is mandatory and must be used together with the **token** parameter.
```

## Examples

```bash
hcloud SMN ConfirmSubscription --cli-profile=profileName --token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique request ID.
  subscription_urn
    string    Unique resource identifier of a subscriber.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "a10468986ae745f0b3b17683d872f2ef",
  "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:test11:b46ac8ad72104818bab55fe5f361e5ca"
}
```
### Error response example (HTTP 400)

```json
{
  "message": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "message": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "message": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "message": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
