# CreateAnonymousAuthRandom

This API is used to authenticate a user when the user joins a meeting anonymously. Based on the meeting ID and password authentication, an authentication random number is returned. The random number can be used to obtain anonymous user details and meeting details.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/conferences/anonymous/auth`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Password
    required    string    header    Meeting password.
  --conferenceID
    required    string    query    Meeting ID.
```

## Examples

```bash
hcloud Meeting CreateAnonymousAuthRandom --cli-profile=profileName --X-Password=value --conferenceID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  siteUrl
    string    Next-hop URL.
  random
    string    Authentication random number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "random": "974235333136972",
  "siteUrl": "https://117.78.2.254:443/conferences"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
