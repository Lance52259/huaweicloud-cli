# RetryScriptExecution

重试脚本或执行脚本失败的任务。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/script-executions/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_id
    optional    string    body    脚本执行记录ID。
  --task_id
    optional    string    body    脚本执行任务ID。
```

## 请求示例

```bash
hcloud Workspace RetryScriptExecution --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    执行脚本的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "0000000059071dbc01591661d3990019"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
