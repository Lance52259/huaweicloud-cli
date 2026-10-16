# ShowKillProcessTask

查询Kill进程任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auto-flow/query-kill-process-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DAS ShowKillProcessTask --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_killing_task_resp_list.[N].user
    string    用户名
  sql_killing_task_resp_list.[N].host
    string    host地址
  sql_killing_task_resp_list.[N].db
    string    数据库
  sql_killing_task_resp_list.[N].info
    string    信息
  sql_killing_task_resp_list.[N].command
    string    命令行
  sql_killing_task_resp_list.[N].time
    integer    次数
  sql_killing_task_resp_list.[N].task_id
    integer    任务ID
  sql_killing_task_resp_list.[N].task_type
    string    任务类型
  sql_killing_task_resp_list.[N].task_duration
    integer    任务耗时
  sql_killing_task_resp_list.[N].task_state
    integer    任务状态
  sql_killing_task_resp_list.[N].start_time
    integer    开始时间
  sql_killing_task_resp_list.[N].end_time
    integer    结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
