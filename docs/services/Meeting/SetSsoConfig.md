# SetSsoConfig

该接口用于设置SSO登录的鉴权配置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/acs/authorizeconfig`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --enableSSO
    required    boolean    body    是否开启SSO登录。
  --accFieldName
    optional    string    body    第三方帐号的字段名称。
    > 开启SSO登录时必填
  --androidSchemaUrl
    optional    string    body    拉起安卓端终端的schema。
  --authorizeUrl
    optional    string    body    鉴权中心URL。
    > 开启SSO登录时必填
  --clientId
    optional    string    body    APP ID。
    > 开启SSO登录时必填
  --clientSecret
    optional    string    body    APP秘钥。
    > 开启SSO登录时，当getTokenUrl或者getUserInfoUrl有变更时必填
    > 开启SSO登录时，当getTokenUrl和getUserInfoUrl未变更时，且不修改APP秘钥，则置空即可
  --domain
    optional    string    body    企业域名
    > 开启SSO登录时必填
  --getTokenUrl
    optional    string    body    获取Token URL。
    > 开启SSO登录时必填
  --getUserInfoUrl
    optional    string    body    用户信息查询URL。
  --iosSchemaUrl
    optional    string    body    拉起ios端终端的schema。
  --oauth2ServerType
    optional    integer    body    鉴权类型。
    * 0：OAuth2.0鉴权
  --pcSchemaUrl
    optional    string    body    拉起PC端终端的schema。
  --scope
    optional    string    body    授权范围。
    * openid：OAuth2.0的OIDC
  --thirdAccessToken
    optional    string    body    第三方accessToken的字段名称。
    > 开启SSO登录时必填。
  --thirdEmail
    optional    string    body    第三方邮箱的字段名称。
  --thirdHeadImgUrl
    optional    string    body    第三方头像链接的字段名称。
  --thirdMobile
    optional    string    body    第三方手机号的字段名称。
  --thirdName
    optional    string    body    第三方名称的字段名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting SetSsoConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetSsoConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accFieldName": "openid",
    "androidSchemaUrl": "http://127.0.0.1:8444/schema/android",
    "authorizeUrl": "http://127.0.0.1:8444/sns/userinfo",
    "clientId": "18bc94a643bd4b93aab3179726120943",
    "clientSecret": "fe2774a643ba4b33acf31797256d1320",
    "domain": "clouddragon.huawei.com",
    "enableSSO": true,
    "getTokenUrl": "http://127.0.0.1:8444/sns/oauth2/access_token",
    "getUserInfoUrl": "http://127.0.0.1:8444/sns/userinfo",
    "iosSchemaUrl": "http://127.0.0.1:8444/schema/ios",
    "oauth2ServerType": 0,
    "pcSchemaUrl": "http://127.0.0.1:8444/schema/pc",
    "scope": "string",
    "thirdAccessToken": "access_token",
    "thirdEmail": "string",
    "thirdHeadImgUrl": "string",
    "thirdMobile": "string",
    "thirdName": "openid"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting SetSsoConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
