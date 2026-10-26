# SetSsoConfig

This API is used to configure SSO authentication.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/acs/authorizeconfig`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --enableSSO
    required    boolean    body    Whether SSO is enabled.
  --accFieldName
    optional    string    body    Account field in the third-party system.
    > This parameter is mandatory when SSO is enabled.
  --androidSchemaUrl
    optional    string    body    Schema of starting the Android app.
  --authorizeUrl
    optional    string    body    Authorization center URL.
    > This parameter is mandatory when SSO is enabled.
  --clientId
    optional    string    body    App ID.
    > This parameter is mandatory when SSO is enabled.
  --clientSecret
    optional    string    body    App Key
    > This parameter is mandatory when SSO is enabled.
  --domain
    optional    string    body    Enterprise domain name.
    > This parameter is mandatory when SSO is enabled.
  --getTokenUrl
    optional    string    body    URL for obtaining a token.
    > This parameter is mandatory when SSO is enabled.
  --getUserInfoUrl
    optional    string    body    URL for querying user details.
  --iosSchemaUrl
    optional    string    body    Schema of starting the iOS app.
  --oauth2ServerType
    optional    integer    body    Authentication mode. Set it to 0 for OAuth 2.0 authentication.
  --pcSchemaUrl
    optional    string    body    Schema of starting the PC client.
  --scope
    optional    string    body    Authorization scope. The value of OIDC for OAuth2.0 is openid.
  --thirdAccessToken
    optional    string    body    Access token field in the third-party system.
    > This parameter is mandatory when SSO is enabled.
  --thirdEmail
    optional    string    body    Email address field in the third-party system.
  --thirdHeadImgUrl
    optional    string    body    Profile picture field in the third-party system.
  --thirdMobile
    optional    string    body    Mobile number field in the third-party system.
  --thirdName
    optional    string    body    Name field in the third-party system.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SetSsoConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SetSsoConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "accFieldName": "value",
    "androidSchemaUrl": "value",
    "authorizeUrl": "value",
    "clientId": "value",
    "clientSecret": "value",
    "domain": "value",
    "enableSSO": true,
    "getTokenUrl": "value",
    "getUserInfoUrl": "value",
    "iosSchemaUrl": "value",
    "oauth2ServerType": 1,
    "pcSchemaUrl": "value",
    "scope": "value",
    "thirdAccessToken": "value",
    "thirdEmail": "value",
    "thirdHeadImgUrl": "value",
    "thirdMobile": "value",
    "thirdName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SetSsoConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
