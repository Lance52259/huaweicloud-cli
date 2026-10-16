# AddCorpAdmin

This API is used by the default enterprise administrator to add a common enterprise administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/admin`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --accountType
    optional    integer    query    Account type.
    * 0: Huawei Cloud Meeting account, which is used for account and password authentication.
    * 1: third-party user ID, which is used for app ID authentication.
    Default value: 0.
  --account
    required    string    body    User account.
    * If the account and password authentication mode is used, the value is a Huawei Cloud Meeting account.
    * If the app ID authentication mode is used, the value is a third-party user ID.
    maxLength：64
    minLength：1
```

## Examples

```bash
hcloud Meeting AddCorpAdmin --cli-profile=profileName --X-Access-Token=value --account=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201040003",
  "error_msg": "only support normal users to upgrade to enterprise administrator.",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
