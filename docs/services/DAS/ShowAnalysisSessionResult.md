# ShowAnalysisSessionResult

查询会话分析结果

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/session-analysis-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --node_id
    required    string    path    节点ID
  --job_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud DAS ShowAnalysisSessionResult --cli-profile=profileName --project_id=value --instance_id=value --node_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].total_count
    integer    分析的会话总数
  [N].top_state_duration.[N].session_id
    string    会话ID
  [N].top_state_duration.[N].user
    string    用户名
  [N].top_state_duration.[N].host
    string    主机IP
  [N].top_state_duration.[N].database_name
    string    数据库名
  [N].top_state_duration.[N].execution_status
    string    执行状态
  [N].top_state_duration.[N].command
    string    命令类型
  [N].top_state_duration.[N].sql_statement
    string    SQL语句
  [N].top_state_duration.[N].state_duration
    string    状态持续时间（秒）
  [N].top_state_duration.[N].transaction_duration
    string    事务持续时间（秒）
  [N].top_state_duration.[N].transaction_id
    string    事务ID
  [N].top_state_duration.[N].transaction_lock_wait_time
    string    事务锁等待时长（秒）
  [N].top_state_duration.[N].transaction_status
    string    事务状态
  [N].top_state_duration.[N].rows_locked_by_transactions
    string    事务锁定行数
  [N].top_state_duration.[N].tables_locked_by_transactions
    string    事务锁定表数量
  [N].top_state_duration.[N].rows_updated_by_transactions
    string    事务更新行数
  [N].top_transaction_duration.[N].session_id
    string    会话ID
  [N].top_transaction_duration.[N].user
    string    用户名
  [N].top_transaction_duration.[N].host
    string    主机IP
  [N].top_transaction_duration.[N].database_name
    string    数据库名
  [N].top_transaction_duration.[N].execution_status
    string    执行状态
  [N].top_transaction_duration.[N].command
    string    命令类型
  [N].top_transaction_duration.[N].sql_statement
    string    SQL语句
  [N].top_transaction_duration.[N].state_duration
    string    状态持续时间（秒）
  [N].top_transaction_duration.[N].transaction_duration
    string    事务持续时间（秒）
  [N].top_transaction_duration.[N].transaction_id
    string    事务ID
  [N].top_transaction_duration.[N].transaction_lock_wait_time
    string    事务锁等待时长（秒）
  [N].top_transaction_duration.[N].transaction_status
    string    事务状态
  [N].top_transaction_duration.[N].rows_locked_by_transactions
    string    事务锁定行数
  [N].top_transaction_duration.[N].tables_locked_by_transactions
    string    事务锁定表数量
  [N].top_transaction_duration.[N].rows_updated_by_transactions
    string    事务更新行数
  [N].sql_templates.[N].sql_template
    string    SQL模板
  [N].sql_templates.[N].database_name
    string    数据库名
  [N].sql_templates.[N].total_count
    integer    总执行次数
  [N].sql_templates.[N].avg_execute_time
    number    平均执行耗时（秒）
  [N].sql_templates.[N].total_execute_time
    number    总执行耗时（秒）
  [N].sql_templates.[N].top_state_duration_list.[N].session_id
    string    会话ID
  [N].sql_templates.[N].top_state_duration_list.[N].user
    string    用户名
  [N].sql_templates.[N].top_state_duration_list.[N].host
    string    主机IP
  [N].sql_templates.[N].top_state_duration_list.[N].database_name
    string    数据库名
  [N].sql_templates.[N].top_state_duration_list.[N].execution_status
    string    执行状态
  [N].sql_templates.[N].top_state_duration_list.[N].command
    string    命令类型
  [N].sql_templates.[N].top_state_duration_list.[N].sql_statement
    string    SQL语句
  [N].sql_templates.[N].top_state_duration_list.[N].state_duration
    string    状态持续时间（秒）
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_duration
    string    事务持续时间（秒）
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_id
    string    事务ID
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_lock_wait_time
    string    事务锁等待时长（秒）
  [N].sql_templates.[N].top_state_duration_list.[N].transaction_status
    string    事务状态
  [N].sql_templates.[N].top_state_duration_list.[N].rows_locked_by_transactions
    string    事务锁定行数
  [N].sql_templates.[N].top_state_duration_list.[N].tables_locked_by_transactions
    string    事务锁定表数量
  [N].sql_templates.[N].top_state_duration_list.[N].rows_updated_by_transactions
    string    事务更新行数
  [N].sql_templates.[N].top_transaction_duration_list.[N].session_id
    string    会话ID
  [N].sql_templates.[N].top_transaction_duration_list.[N].user
    string    用户名
  [N].sql_templates.[N].top_transaction_duration_list.[N].host
    string    主机IP
  [N].sql_templates.[N].top_transaction_duration_list.[N].database_name
    string    数据库名
  [N].sql_templates.[N].top_transaction_duration_list.[N].execution_status
    string    执行状态
  [N].sql_templates.[N].top_transaction_duration_list.[N].command
    string    命令类型
  [N].sql_templates.[N].top_transaction_duration_list.[N].sql_statement
    string    SQL语句
  [N].sql_templates.[N].top_transaction_duration_list.[N].state_duration
    string    状态持续时间（秒）
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_duration
    string    事务持续时间（秒）
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_id
    string    事务ID
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_lock_wait_time
    string    事务锁等待时长（秒）
  [N].sql_templates.[N].top_transaction_duration_list.[N].transaction_status
    string    事务状态
  [N].sql_templates.[N].top_transaction_duration_list.[N].rows_locked_by_transactions
    string    事务锁定行数
  [N].sql_templates.[N].top_transaction_duration_list.[N].tables_locked_by_transactions
    string    事务锁定表数量
  [N].sql_templates.[N].top_transaction_duration_list.[N].rows_updated_by_transactions
    string    事务更新行数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "sql_templates": [
      "string"
    ],
    "top_state_duration": [
      "string"
    ],
    "top_transaction_duration": [
      "string"
    ],
    "total_count": 1250
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
