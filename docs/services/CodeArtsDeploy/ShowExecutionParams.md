# ShowExecutionParams

查询部署记录的执行参数。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/history/tasks/{{task_id}}/params`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务id
  --record_id
    optional    string    query    执行记录id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowExecutionParams --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    参数名
  [N].type
    string    参数类型
  [N].value
    string    参数值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "name": "service_port",
    "type": "text",
    "value": 8080
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
