# UnsubscribeSubscription

取消订阅主题

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /rest/v2/notifications/subscription/unsubscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subscription_urn
    required    string    query    订阅者的唯一的资源标识，可通过[查询订阅者列表](ListSubscriptions.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN UnsubscribeSubscription --cli-profile=profileName --subscription_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    响应信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "You have successfully canceled your subscription and you will not be able to receive messages published to it. Unsubscribing may also affect your alarm and event notifications. To subscribe to this topic again, please click the following link: ******"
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
