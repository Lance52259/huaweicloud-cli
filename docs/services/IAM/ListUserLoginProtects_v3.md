# ListUserLoginProtects

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询IAM用户的登录保护状态列表。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-USER/login-protects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM ListUserLoginProtects/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  login_protects.[N].enabled
    boolean    IAM用户是否开启登录保护，开启为"true"，未开启为"false"。
  login_protects.[N].user_id
    string    IAM用户ID。
  login_protects.[N].verification_method
    string    IAM用户登录验证方式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "login_protects": [
    {
      "enabled": true,
      "user_id": "75226081f43d4c628c4bb88cf32e9f9b",
      "verification_method": "email"
    },
    {
      "enabled": true,
      "user_id": "16b26081f43d4c628c4bb88cf32e9f9b",
      "verification_method": "vmfa"
    },
    {
      "enabled": true,
      "user_id": "56b26081f43d4c628c4bb88cf32e9f9b",
      "verification_method": "sms"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
