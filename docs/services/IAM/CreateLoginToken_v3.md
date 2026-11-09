# CreateLoginToken

该接口用于用于获取自定义代理登录票据logintoken。logintoken是系统颁发给自定义代理用户的登录票据，承载用户的身份、session等信息。调用自定义代理URL登录云服务控制台时，可以使用本接口获取的logintoken进行认证。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

> - logintoken的有效期为10分钟。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-AUTH/securitytoken/logintokens`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --auth.securitytoken.access
    required    string    body    AK。
  --auth.securitytoken.id
    required    string    body    securitytoken，即临时身份的安全token。
    
    支持使用自定义代理用户或普通用户获取的securitytoken换取logintoken，详情请参见：[通过token获取临时访问密钥和securitytoken](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=CreateTemporaryAccessKeyByToken)。
    
    支持委托的方式，但获取securitytoken时，请求体中必须填写session_user.name参数，详情请参见：[通过委托获取临时访问密钥和securitytoken](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=CreateTemporaryAccessKeyByAgency)。
  --auth.securitytoken.secret
    required    string    body    SK。
  --auth.securitytoken.duration_seconds
    optional    integer    body    自定义代理登录票据logintoken的有效时间，时间单位为秒。默认10分钟，取值范围10min~12h，且取值不能大于临时安全凭证securitytoken的过期时间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM CreateLoginToken/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateLoginToken/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth": {
      "securitytoken": {
        "access": "LUJHNN4WB569PGAPBDFT",
        "duration_seconds": 600,
        "id": "gQpjbi1ub3J0a..",
        "secret": "7qtrm2cku0XubixiVkBOcvMfpnu7H2mLNCUsuFR8"
      }
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM CreateLoginToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  logintoken.domain_id
    string    账号ID。
  logintoken.expires_at
    string    logintoken的过期时间，默认10min。
  logintoken.method
    string    认证方法。当认证用户为华为云用户时，该字段内容为“token”，当认证用户为自定义代理用户时，该字段内容为“federation_proxy”。
  logintoken.user_id
    string    用户ID。
  logintoken.user_name
    string    用户名。
  logintoken.session_id
    string    会话ID。
  logintoken.session_user_id
    string    自定义代理用户ID。
  logintoken.session_name
    string    自定义代理用户名。
    > - [通过委托获取临时访问密钥和securitytoken](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=CreateTemporaryAccessKeyByAgency)且请求体中填写session_user.name参数时，会返回该字段。该字段的值即为session_user.name所填写的值。
  logintoken.assumed_by.user.domain.name
    string    被委托方用户所属账号名称。
  logintoken.assumed_by.user.domain.id
    string    被委托方用户所属账号ID。
  logintoken.assumed_by.user.name
    string    被委托方用户名。
  logintoken.assumed_by.user.password_expires_at
    string    被委托方用户的密码过期时间。
  logintoken.assumed_by.user.id
    string    被委托方用户ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "logintoken": {
    "domain_id": "05262121fb00d5c30fbec013bc17a4a0",
    "expires_at": "2020-01-20T08:18:36.447000Z",
    "method": "token",
    "session_id": "40b328b6683a41b9bf8e7185e9523425",
    "user_id": "0526213b8a80d38a1f31c013edef9a3e",
    "user_name": "IAMUser"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
