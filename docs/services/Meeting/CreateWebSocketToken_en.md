# CreateWebSocketToken

This API is used to obtain a temporary token for establishing a WebSocket connection using the meeting control token.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/control/conferences/wsToken`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Conference-Authorization
    required    string    header    Meeting control token, which is obtained through the API for [[obtaining a meeting control token](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0027.html)].
  --conferenceID
    required    string    query    Meeting ID.
```

## Examples

```bash
hcloud Meeting CreateWebSocketToken --cli-profile=profileName --X-Conference-Authorization=value --conferenceID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  webSocketToken
    string    Token for establishing a WebSocket connection (valid for one minute and valid only once).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "webSocketToken": "cnre4ef5d7b84ed3480c2027c0d0521307452557db15df3e343"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
