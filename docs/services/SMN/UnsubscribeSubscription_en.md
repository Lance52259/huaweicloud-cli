# UnsubscribeSubscription

This API is used to unsubscribe from a topic.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /rest/v2/notifications/subscription/unsubscribe`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --subscription_urn
    required    string    query    Unique resource identifier of the subscriber. To obtain the resource identifier, see [Querying Subscribers](ListSubscriptions.xml).
```

## Examples

```bash
hcloud SMN UnsubscribeSubscription --cli-profile=profileName --subscription_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    Response information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "You have successfully canceled your subscription and you will not be able to receive messages published to it. Unsubscribing may also affect your alarm and event notifications. To subscribe to this topic again, please click the following link: ******"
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
