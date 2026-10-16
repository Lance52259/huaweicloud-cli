# SetWebHookConfig

This API is used by an administrator to configure event subscription in the enterprise.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/mmc/management/webhook/link-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --subscriberId
    required    string    body    Subscriber ID.
  --subscriberKey
    required    string    body    Subscriber password.
  --url
    required    string    body    Subscription URL. HTTPS is recommended.
  --corpId
    optional    string    body    Enterprise ID. This parameter is mandatory for enterprise registration callback.
  --spId
    optional    string    body    SP ID. In the multi-tenant scenario, this parameter is mandatory for SP registration callback.
```

## Examples

1. Run `hcloud Meeting SetWebHookConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetWebHookConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "corpId": "value",
    "spId": "value",
    "subscriberId": "value",
    "subscriberKey": "value",
    "url": "value"
  }
}
```

```bash
hcloud Meeting SetWebHookConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
