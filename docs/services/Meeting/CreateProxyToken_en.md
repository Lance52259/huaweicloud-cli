# CreateProxyToken

This API is used to authenticate a third-party proxy account. After the authentication is successful, an access token is generated. Currently, the following third-party proxy accounts are supported:
* WeLink accounts and passwords
* Third-party accounts complying with OAuth 2.0


- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/acs/auth/proxy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --authServerType
    required    string    body    Authentication service type.
    * workplace：WeLink proxy authentication.
    * oauth2: OAuth 2.0 authentication.
  --authType
    required    string    body    Authentication mode.
    * AccountAndPwd: WeLink proxy authentication.
    * AuthCode: OAuth 2.0 authentication.
  --clientType
    required    integer    body    Type of the account used for login.
    * 72: API calling.
  --account
    optional    string    body    Authentication account.
    maxLength: 255
    minLength: 0
  --createTokenType
    optional    integer    body    Whether to generate a token.
    * 0: A token is generated for login authentication.
    * 1: No token is generated.
    Default value: 0.
  --credential
    optional    string    body    If OAuth 2.0 is used, set this parameter to the temporary code obtained from the authentication center.
  --domain
    optional    string    body    Enterprise domain name. This parameter is mandatory for OAuth 2.0 authentication.
  --pwd
    optional    string    body    Authentication password. This parameter is mandatory for WeLink proxy authentication.
  --remark
    optional    string    body    Remarks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting CreateProxyToken --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting CreateProxyToken --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account": "01alki06nq413uiaxy60bd3t3sotout1yg2l156axiw4bxg84ako6u9bwvxxv4u5",
    "authServerType": "workplace",
    "authType": "AccountAndPwd",
    "clientType": 5,
    "createTokenType": 1,
    "credential": "b609c27b4a5a440ab1ee5b1b77fcd0bb",
    "domain": "huawei.com",
    "pwd": "Qdjtufjwr4$4",
    "remark": "xxxx"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting CreateProxyToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  accessToken
    string    Access token.
  tokenIp
    string    IP address of the login user.
  validPeriod
    integer    Validity period of a token, in seconds.
  expireTime
    integer    Timestamp when the token expires, in seconds.
  createTime
    integer    Timestamp when the token was created, in milliseconds.
  user.userId
    string    UUID of a user.
  user.ucloginAccount
    string    Huawei Cloud Meeting account.
  user.serviceAccount
    string    SIP number associated with the user.
    The SIP number obtained varies depending on the login type. For example, the number obtained for logging in to a client is different from that obtained for logging in to a hard terminal. If no SIP number is associated, leave this parameter empty.
  user.numberHA1
    string    HA1 corresponding to the SIP number.
  user.alias1
    string    Alias of the user.
  user.companyId
    string    Enterprise ID.
  user.spId
    string    SP ID.
  user.companyDomain
    string    Enterprise domain name.
  user.realm
    string    Local authentication.
  user.userType
    integer    User type.
    * 1: SP administrator.
    * 2: enterprise user.
    * 3: free user.
    * 10: enterprise device user.
    * 11: anonymous user.
    * 12: smart TV user.
    * 13: IdeaHub user.
    * 14: whiteboard user.
  user.adminType
    integer    Administrator type.
    * 0: default administrator.
    * 1: common administrator.
    * 2: non-administrator, that is, common enterprise member. This value is valid only when userType is set to 2.
  user.name
    string    Name of the user.
  user.nameEn
    string    English name of the user.
  user.isBindPhone
    boolean    Whether a mobile number is bound to the account.
  user.freeUser
    boolean    Whether the login user is a free trial user.
  user.thirdAccount
    string    Third-party account of the user.
  user.visionAccount
    string    Smart TV ID.
  user.headPictureUrl
    string    Profile picture link.
  user.password
    string    Password of a free terminal access account, which is used to log in to a smart TV.
  user.status
    integer    User status.
    * 0: normal.
    * 1: disabled.
  user.paidAccount
    string    Paid terminal access account, which is used to log in to a smart TV.
  user.paidPassword
    string    Password of the paid terminal access account, which is used to log in to a smart TV.
  user.weLinkUser
    boolean    Whether the user is a WeLink user.
  user.appId
    string    App ID.
  user.tr069Account
    string    TR069 account.
  user.corpType
    integer    Huawei Cloud Meeting service package edition.
    * 0： enterprise edition.
    * 5: free edition.
    * 6: professional edition.
  user.cloudUserId
    string    Huawei Cloud account ID.
  user.grayUser
    boolean    Whether the login user is a gray user.
  clientType
    integer    Type of the account used for login.
    * 72: API calling.
  forceLoginInd
    integer    Whether preemptive login is enabled.
    * 0: disabled.
    * 1: enabled. (This value is not provided)
  firstLogin
    boolean    Whether the login is the first login.
    > If you log in to the system for the first time, the system prompts you to change the initial password.
  pwdExpired
    boolean    Whether the password has expired.
    Default value: false.
  daysPwdAvailable
    integer    Password validity period.
  proxyToken.accessToken
    string    Short token of the proxy server, a string.
  proxyToken.longAccessToken
    string    Long token of the proxy server, a string.
  proxyToken.validPeriod
    integer    Token validity period, in seconds.
  proxyToken.middleEndUrl
    string    URL of the middle end.
  proxyToken.middleEndInnerUrl
    string    Internal network address of the middle end.
  proxyToken.enableRerouting
    boolean    Whether to enable secondary route.
  delayDelete
    boolean    Whether the token deletion is delayed.
  tokenType
    integer    Token type.
    * 0: user access token.
    * 1: meeting control token.
    * 2: one-off token.
  refreshToken
    string    Refresh token.
  refreshValidPeriod
    integer    Validity period of the refresh token, in seconds.
  refreshExpireTime
    integer    Validity period of the refresh token, in seconds.
  refreshCreateTime
    integer    Timestamp when the refresh token was created, in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accessToken": "stbc3SRoXXZhsuw4XXXXX.....",
  "clientType": 0,
  "createTime": 1599102826754,
  "daysPwdAvailable": -18172,
  "delayDelete": false,
  "expireTime": 1577979513,
  "firstLogin": true,
  "forceLoginInd": null,
  "proxyToken": null,
  "pwdExpired": false,
  "refreshCreateTime": 1599102826754,
  "refreshExpireTime": 1601694826,
  "refreshToken": "stbYaza5VVRr3IGuLSs6ZvF0lMHHvGO0tQ0f",
  "refreshValidPeriod": 2592000,
  "tokenIp": "10.8.0.90",
  "tokenType": 0,
  "user": {
    "adminType": 2,
    "alias1": null,
    "appId": null,
    "cloudUserId": "76aaaba8a12f4c0a8a43192...",
    "companyDomain": null,
    "companyId": "f5968fc4f9c14d50905e8e66672dabc6",
    "corpType": 0,
    "freeUser": false,
    "grayUser": false,
    "headPictureUrl": null,
    "isBindPhone": null,
    "name": "xxxx_name",
    "nameEn": null,
    "numberHA1": "1ead5e5ce44849bc2718d5c....",
    "paidAccount": null,
    "paidPassword": null,
    "password": null,
    "realm": "huaweicloud.com",
    "serviceAccount": "sip:xxxx@huaweicloud.com",
    "spId": "666bd8558e4646e1a7e1a0c99cf898e8",
    "status": 0,
    "thirdAccount": "62fe180o133fd...",
    "tr069Account": "X3M537A6IX4SC...",
    "ucloginAccount": "z8b2vo875ioh54r29ad5e3552vb3gm8np2j167...",
    "userId": "0d5202707123429d876....",
    "userType": 2,
    "visionAccount": null,
    "weLinkUser": false
  },
  "validPeriod": 84616
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
