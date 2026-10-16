# BatchStartOrStopTasks

批量启动\停止任务

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/batch-operation/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --action_id
    required    string    body    操作类型
    - start (启动)
    - stop (停止)
  --list.[N].task_id
    optional    string    body    任务ID, 可为空
```

## 请求示例

```bash
hcloud ROMA BatchStartOrStopTasks --cli-profile=profileName --project_id=value --instance_id=value --action_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_count
    integer    成功的个数
  failure_count
    integer    失败的个数
  failure.[N].task_id
    string    任务ID
  failure.[N].task_name
    string    任务名称
  failure.[N].error_code
    string    失败的错误码
  failure.[N].error_msg
    string    错误详情
  success.[N].task_id
    string    任务ID
  success.[N].task_name
    string    任务名称
  success.[N].error_code
    string    失败的错误码
  success.[N].error_msg
    string    错误详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FDI.3150",
  "error_msg": "The task list is empty."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FDI.3083",
  "error_msg": "One or more scheduled tasks are not configured with scheduled plans."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
