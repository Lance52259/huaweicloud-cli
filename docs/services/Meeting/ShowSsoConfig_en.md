# ShowSsoConfig

This API is used to query the SSO authentication configuration.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/acs/authorizeconfig`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting ShowSsoConfig --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enableSSO
    boolean    Whether SSO is enabled.
  domain
    string    Enterprise domain name.
  authorizeUrl
    string    Authorization center URL.
  getTokenUrl
    string    URL for obtaining a token.
  clientId
    string    App ID.
  clientSecret
    string    App Key.
  scope
    string    Authorization scope. The value of OIDC for OAuth2.0 is openid.
  accFieldName
    string    Account field in the third-party system.
  getUserInfoUrl
    string    URL for querying user details.
  oauth2ServerType
    integer    Authentication mode. Set it to 0 for OAuth 2.0 authentication.
  pcSchemaUrl
    string    Schema of starting the PC client.
  androidSchemaUrl
    string    Schema of starting the Android app.
  iosSchemaUrl
    string    Schema of starting the iOS app.
  thirdName
    string    Name field in the third-party system.
  thirdEmail
    string    Email address field in the third-party system.
  thirdMobile
    string    Mobile number field in the third-party system.
  thirdAccessToken
    string    Access token field in the third-party system.
  thirdHeadImgUrl
    string    Profile picture field in the third-party system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accFieldName": "openid",
  "androidSchemaUrl": "http://127.0.0.1:8444/schema/android",
  "authorizeUrl": "http://127.0.0.1:8444/sns/userinfo",
  "clientId": "18bc94a643bd4b93aab3179726120943",
  "clientSecret": null,
  "domain": "clouddragon.huawei.com",
  "enableSSO": true,
  "getTokenInfoUrl": null,
  "getTokenUrl": "http://127.0.0.1:8444/sns/oauth2/access_token",
  "getUserInfoUrl": "http://127.0.0.1:8444/sns/userinfo",
  "iosSchemaUrl": "http://127.0.0.1:8444/schema/ios",
  "oauth2ServerType": 0,
  "pcSchemaUrl": "http://127.0.0.1:8444/schema/pc",
  "scope": null,
  "thirdAccessToken": "access_token",
  "thirdEmail": null,
  "thirdHeadImgUrl": null,
  "thirdMobile": null,
  "thirdName": "openid"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
