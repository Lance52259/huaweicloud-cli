# ListPostgresProcesses

PostgreSQL查询进程列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/pg/query-process-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --command
    optional    string    query    命令
  --cur_page
    optional    string    query    页码
  --db
    optional    string    query    数据库
  --hide_sys
    optional    boolean    query    是否过滤系统会话
  --host
    optional    string    query    访问来源IP
  --keywords
    optional    string    query    模糊搜索条件
  --node_id
    optional    string    query    节点ID
  --node_role
    optional    string    query    节点类型
  --order
    optional    string    query    排序方式（asc/desc）
  --order_by
    optional    string    query    排序字段
  --per_page
    optional    string    query    每页记录数
  --show_all
    optional    boolean    query    是否显示全部
  --show_no_pid
    optional    boolean    query    是否显示没有后台进程的会话
  --state
    optional    string    query    状态
  --time
    optional    string    query    指定慢sql阈值
  --user
    optional    string    query    用户名
```

## 请求示例

1. 执行 `hcloud DAS ListPostgresProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListPostgresProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "command": "value",
    "cur_page": "value",
    "db": "value",
    "hide_sys": true,
    "host": "value",
    "keywords": "value",
    "node_id": "value",
    "node_role": "value",
    "order": "value",
    "order_by": "value",
    "per_page": "value",
    "show_all": true,
    "show_no_pid": true,
    "state": "value",
    "time": "value",
    "user": "value"
  }
}
```

```bash
hcloud DAS ListPostgresProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  process_info_list.[N].id
    string    会话ID
  process_info_list.[N].user
    string    用户
  process_info_list.[N].host
    string    连接库的IP和port
  process_info_list.[N].db
    string    数据库
  process_info_list.[N].command
    string    当前执行的命令
  process_info_list.[N].time
    string    会话运行时间
  process_info_list.[N].state
    string    执行状态
  process_info_list.[N].info
    string    执行的SQL
  process_info_list.[N].trx_duration
    string    事务持续时间
  total
    integer    总数
  user_info_list.[N]
    array<string>    用户信息列表
  db_info_list.[N]
    array<string>    数据库信息列表
  host_info_list.[N]
    array<string>    主机信息列表
  state_info_list.[N]
    array<string>    状态信息列表
  command_info_list.[N]
    array<string>    命令信息列表
  session_exec_time
    object    会话执行时间比例
  idle_session
    integer    空闲会话数
  active_session
    integer    运行会话数
  summary.[N].key
    string    参数名
  summary.[N].value
    integer    参数值
  user_stats.[N].key
    string    参数名
  user_stats.[N].value
    string    参数值
  user_stats.[N].active_count
    integer    活跃数
  user_stats.[N].total_count
    integer    总数
  host_stats.[N].key
    string    参数名
  host_stats.[N].value
    string    参数值
  host_stats.[N].active_count
    integer    活跃数
  host_stats.[N].total_count
    integer    总数
  db_stats.[N].key
    string    参数名
  db_stats.[N].value
    string    参数值
  db_stats.[N].active_count
    integer    活跃数
  db_stats.[N].total_count
    integer    总数
  show_version_support_message
    boolean    是否显示版本支持信息
  show_warn_message
    boolean    是否显示告警信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
