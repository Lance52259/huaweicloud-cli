# ValidateService

CAS 3.0验证票据接口

- 云服务：OrgID（OrgID）
- 接口版本：v1
- 请求方式：`GET /orgid/openapi/v1/cas/p3/serviceValidate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --service
    required    string    query    登录时携带的回调地址
  --ticket
    required    string    query    登录时系统返回的ticket
```

## 请求示例

```bash
hcloud OrgID ValidateService --cli-profile=profileName --service=value --ticket=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  serviceResponse.authenticationFailure.code
    string    响应码
  serviceResponse.authenticationFailure.description
    string    响应描述
  serviceResponse.authenticationSuccess.user
    string    用户标识
  serviceResponse.authenticationSuccess.proxyGrantingTicket
    string    代理授权凭据
  serviceResponse.authenticationSuccess.proxies.[N]
    array<string>    代理
  serviceResponse.authenticationSuccess.attributes.authenticationDate
    string    认证时间
  serviceResponse.authenticationSuccess.attributes.longTermAuthenticationRequestTokenUsed
    boolean    longTermAuthenticationRequestTokenUsed
  serviceResponse.authenticationSuccess.attributes.isFromNewLogin
    boolean    isFromNewLogin
  serviceResponse.authenticationSuccess.attributes.token
    string    用户获取用户信息的token
  serviceResponse.authenticationSuccess.attributes.logo
    string    用户头像URL
  serviceResponse.authenticationSuccess.attributes.displayName
    string    用户显示名
  serviceResponse.authenticationSuccess.attributes.uid
    string    华为账号uid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
