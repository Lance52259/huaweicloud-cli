# ShowTaskDetail

获取任务信息

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/task-center-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --workflow_id
    required    string    body    任务流ID
  --workflow_name
    required    string    body    任务名
```

## 请求示例

```bash
hcloud RDS ShowTaskDetail --cli-profile=profileName --project_id=value --instance_id=value --workflow_id=value --workflow_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    string    工作流创建时间。
  instance_id
    string    实例ID。
  instance_name
    string    实例名。
  job_id
    string    工作流ID。
  job_name
    string    工作流名称。
  process
    string    工作流进度。
  status
    string    工作流状态。
  sub_task_list
    array    子任务进度信息
  sub_task_list.executed_time
    string    子任务执行时间
  sub_task_list.percent
    string    子任务进度
  sub_task_list.remaining_time
    string    子任务剩余预估时长
  sub_task_list.show_detail
    boolean    是否展示已恢复库表
  sub_task_list.status
    string    子任务状态
  sub_task_list.sub_task_name
    string    子任务名
  update_at
    string    工作流更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "string",
  "instance_id": "string",
  "instance_name": "string",
  "job_id": "string",
  "job_name": "string",
  "process": "string",
  "status": "string",
  "sub_task_list": [
    {
      "executed_time": "string",
      "percent": "string",
      "remaining_time": "string",
      "show_detail": true,
      "status": "string",
      "sub_task_name": "string"
    }
  ],
  "update_at": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
