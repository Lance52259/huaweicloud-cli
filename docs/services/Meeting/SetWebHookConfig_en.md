# SetWebHookConfig

This API is used by an administrator to configure event subscription in the enterprise.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/mmc/management/webhook/link-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SetWebHookConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetWebHookConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "corpId": "string",
    "spId": "string",
    "subscriberId": "string",
    "subscriberKey": "string",
    "url": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SetWebHookConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
