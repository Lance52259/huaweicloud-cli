# UpdateLoginProtect

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号操作保护。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-USER/users/{{user_id}}/login-protect`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    待修改登录保护状态信息的IAM用户ID。
  --login_protect.enabled
    required    boolean    body    IAM用户是否开启登录保护，开启为"true"，未开启为"false"。
  --login_protect.verification_method
    required    string    body    IAM用户登录验证方式。手机验证为“sms”,邮箱验证为“email”,MFA验证为“vmfa”。
```

## 请求示例

```bash
hcloud IAM UpdateLoginProtect/v3 --cli-profile=profileName --user_id=value --login_protect.enabled=true --login_protect.verification_method=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  login_protect.user_id
    string    待修改信息的IAM用户ID。
  login_protect.enabled
    boolean    IAM用户是否开启登录保护，开启为"true"，不开启为"false"。
  login_protect.verification_method
    string    IAM用户登录验证方式。手机验证为“sms”,邮箱验证为“email”,MFA验证为“vmfa”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
