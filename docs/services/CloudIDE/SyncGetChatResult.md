# SyncGetChatResult

异步聊天获取结果

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/codebreezetsbot/devmind/tsbot/async-get-chat-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --result_id
    required    string    body    request id
```

## 请求示例

```bash
hcloud CloudIDE SyncGetChatResult --cli-profile=profileName --result_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  text
    string    text
  request_id
    string    request id
  status
    string    status
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "12345",
  "status": "200",
  "text": "aa"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
