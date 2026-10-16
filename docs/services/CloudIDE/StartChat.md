# StartChat

开启对话
:param data: example: {"user_type": "IDE"}
:return:

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/codebreezetsbot/devmind/tsbot/start-chat`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    optional    string    body    user id
  --user_type
    optional    string    body    user type
```

## 请求示例

```bash
hcloud CloudIDE StartChat --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    status
  chat_id
    string    chat id
  error_message
    string    error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "chat_id": "12345",
  "error_message": "error",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
