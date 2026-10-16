# SetSsoConfig

该接口用于设置SSO登录的鉴权配置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/acs/authorizeconfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting SetSsoConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetSsoConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud Meeting SetSsoConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
