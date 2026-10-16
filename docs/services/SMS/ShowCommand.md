# ShowCommand

迁移Agent调用该接口从SMS服务端获取下发给指定源端迁移Agent的命令。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/sources/{{server_id}}/command`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --server_id
    required    string    path    命令对应的服务器ID
```

## 请求示例

```bash
hcloud SMS ShowCommand --cli-profile=profileName --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  command_name
    string    命令名称，分为：START、STOP、SKIP、PREMIGRATE、TASK_NOT_STARTED、TASK_HAS_STOPPED、TASK_HAS_FINISHED
  command_param.task_id
    string    任务ID
  command_param.bucket
    string    桶名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "command_name": "START",
  "command_param": {
    "task_id": "xxxxxxxxxxxxxxxxxxxxxxxx00000001"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
