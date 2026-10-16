# CreateSmsApp

该接口用于用户创建短信应用。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/sms/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_name
    required    string    body    应用名称。
  --up_link_addr
    optional    string    body    上行回调地址。支持通信协议HTTPS/HTTP。
```

## 请求示例

```bash
hcloud KooMessage CreateSmsApp --cli-profile=profileName --app_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_name
    string    应用名称。
  app_id
    string    应用ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "1f3*****-0873-4555-8778-24704ddf6c07",
  "app_name": "Huawei_12888"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
