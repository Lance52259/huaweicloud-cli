# ShowWebHookConfig

This API is used by an administrator to query the event subscription configuration in the enterprise.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/mmc/management/webhook/link-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --corpId
    optional    string    query    Enterprise ID. This parameter is mandatory for enterprise registration callback.
  --spId
    optional    string    query    SP ID. In the multi-tenant scenario, this parameter is mandatory for SP registration callback.
```

## Examples

```bash
hcloud Meeting ShowWebHookConfig --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  returnCode
    integer    Result code.
  returnDesc
    string    Result description.
  id
    string    Configuration record ID.
  subscriberId
    string    Subscription ID.
  url
    string    Subscription URL.
  status
    integer    Connection status. 0: enabled; 1: disabled; 2: locked.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "b958adc3639b11ecb310e97279c39e66",
  "status": 1,
  "subscriberId": "12345678",
  "url": "https://meeting.huaweicloud.com"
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
