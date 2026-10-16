# ShowSsoConfig

该接口用于查询SSO登录的鉴权配置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/acs/authorizeconfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
```

## 请求示例

```bash
hcloud Meeting ShowSsoConfig --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enableSSO
    boolean    是否开启SSO登录。
  domain
    string    企业域名。
  authorizeUrl
    string    鉴权中心URL。
  getTokenUrl
    string    获取Token URL。
  clientId
    string    APP ID。
  clientSecret
    string    APP秘钥。
  scope
    string    授权范围。
    * openid：OAuth2.0的OIDC
  accFieldName
    string    第三方帐号的字段名称。
  getUserInfoUrl
    string    用户信息查询URL。
  oauth2ServerType
    integer    鉴权类型。OAuth2.0鉴权时取0。
    * 0：OAuth2.0鉴权
  pcSchemaUrl
    string    拉起PC端终端的schema。
  androidSchemaUrl
    string    拉起安卓端终端的schema。
  iosSchemaUrl
    string    拉起ios端终端的schema。
  thirdName
    string    第三方名称的字段名称。
  thirdEmail
    string    第三方邮箱的字段名称。
  thirdMobile
    string    第三方手机号的字段名称。
  thirdAccessToken
    string    第三方accessToken的字段名称。
  thirdHeadImgUrl
    string    第三方头像链接的字段名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
