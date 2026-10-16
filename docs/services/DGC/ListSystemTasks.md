# ListSystemTasks

查询系统任务详情

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --task_id
    required    string    path    系统任务id.
```

## 请求示例

```bash
hcloud DGC ListSystemTasks --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    作业ID
  name
    string    作业名称
  startTime
    integer    作业开始日期 13位时间戳
  endTime
    integer    作业结束日期 13位时间戳
  lastUpdate
    integer    作业最后更新日期 13位时间戳
  status
    string    作业运行状态 RUNNING：运行中 SUCCESSFUL：运行成功 FAILED：运行失败 WARNING：告警
  message
    string    作业消息
  subtasks.[N].id
    string    作业ID
  subtasks.[N].name
    string    作业名称
  subtasks.[N].lastUpdate
    integer    作业最后更新日期
  subtasks.[N].status
    string    作业运行状态 RUNNING：运行中 SUCCESSFUL：运行成功 FAILED：运行失败 WARNING：告警
  subtasks.[N].message
    string    作业消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
