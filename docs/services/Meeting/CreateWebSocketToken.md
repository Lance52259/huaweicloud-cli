# CreateWebSocketToken

该接口用于获取会控WebSocket建链的临时Token。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/control/conferences/wsToken`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
```

## 请求示例

```bash
hcloud Meeting CreateWebSocketToken --cli-profile=profileName --X-Conference-Authorization=value --conferenceID=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  webSocketToken
    string    WebSocket建链Token(有效期1分钟，且一次有效)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "webSocketToken": "cnre4ef5d7b84ed3480c2027c0d0521307452557db15df3e343"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
