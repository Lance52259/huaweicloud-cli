# ConfirmSubscription

确认订阅主题消息。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /rest/v2/notifications/subscription/confirm`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --token
    required    string    query    确认订阅Token信息。（订阅链接中携带的token信息）
  --endpoint
    optional    string    query    订阅终端地址。仅当订阅类型为短信或邮件时可设置，与token、topic_urn参数组合使用，三个参数中设置任意两个或全部设置均可确认订阅成功。
  --topic_urn
    optional    string    query    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。当订阅类型为短信或邮件时，与token、endpoint参数组合使用，三个参数中设置任意两个或全部设置均可确认订阅成功；当订阅类型为其他时，该参数必填，需与token同时设置。
```

## 请求示例

```bash
hcloud SMN ConfirmSubscription --cli-profile=profileName --token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  subscription_urn
    string    订阅者的唯一的资源标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "a10468986ae745f0b3b17683d872f2ef",
  "subscription_urn": "urn:smn:regionId:240489644ad14ace8e022869d34411a4:test11:b46ac8ad72104818bab55fe5f361e5ca"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
