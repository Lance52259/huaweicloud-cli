# ListTasksByTaskId

按任务ID查询全量SQL任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/task/query-by-task-id`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
  --cur_page
    optional    integer    query    页码
  --per_page
    optional    integer    query    每页记录数
```

## 请求示例

```bash
hcloud DAS ListTasksByTaskId --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    integer    任务ID
  tasks.[N].instance_id
    string    实例ID
  tasks.[N].instance_name
    string    实例名
  tasks.[N].node_id
    string    节点ID
  tasks.[N].domain_id
    string    租户ID
  tasks.[N].start_at
    integer    开始时间（Unix timestamp），单位：毫秒
  tasks.[N].end_at
    integer    结束时间（Unix timestamp），单位：毫秒
  tasks.[N].batch_id
    string    批次ID
  tasks.[N].user_list.[N]
    array<string>    用户名
  tasks.[N].keyword.[N]
    array<string>    关键字
  tasks.[N].db_list.[N]
    array<string>    数据库
  tasks.[N].operation_list.[N]
    array<string>    操作类型
  tasks.[N].thread_id_list.[N]
    array<string>    线程ID
  tasks.[N].trx_id_list.[N]
    array<string>    事务ID
  tasks.[N].status_list.[N]
    array<string>    执行状态
  tasks.[N].sql_template_ids.[N]
    array<string>    SQL模板ID
  tasks.[N].status
    integer    任务状态
  tasks.[N].create_at
    integer    创建时间（Unix timestamp），单位：毫秒
  tasks.[N].update_at
    integer    更新时间（Unix timestamp），单位：毫秒
  tasks.[N].progress
    number    任务进度
  tasks.[N].reason
    string    失败原因
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
