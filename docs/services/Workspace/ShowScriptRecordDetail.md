# ShowScriptRecordDetail

查询脚本执行记录详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/script-execution-records/{{record_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_id
    required    string    path    脚本执行记录ID。
```

## 请求示例

```bash
hcloud Workspace ShowScriptRecordDetail --cli-profile=profileName --project_id=value --record_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    脚本执行记录ID。
  script_id
    string    脚本ID。
  script_name
    string    脚本名称。
  script_task_id
    string    脚本执行的任务ID。
  resource_id
    string    执行脚本的资源ID，如桌面ID。
  resource_name
    string    执行脚本的资源名称，如桌面名称。
  resource_type
    string    资源类型，如桌面(DESKTOP)。
  start_time
    string    脚本执行开始时间。
  end_time
    string    脚本执行结束时间。
  status
    string    脚本执行状态。
  execute_order
    integer    执行批次（默认：0，灰度：1，非灰度：2）。
  result_code
    string    错误码。
  reason
    string    原因。
  output
    string    脚本执行的输出。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2024-12-25T07:10:36.054Z",
  "execute_order": 0,
  "id": "sawafaw12414214awfa",
  "output": "string",
  "reason": "string",
  "resource_id": "string",
  "resource_name": "string",
  "resource_type": "string",
  "result_code": "string",
  "script_id": "string",
  "script_name": "string",
  "script_task_id": "string",
  "start_time": "2024-12-25T07:10:36.054Z",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
