# ListConnectionProcesses

查询实例会话

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-process-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --command
    optional    string    query    指定命令
  --cur_page
    optional    string    query    页码
  --db
    optional    string    query    指定数据库
  --hide_sys
    optional    boolean    query    是否过滤系统会话
  --host
    optional    string    query    指定访问来源
  --keywords
    optional    string    query    模糊搜索条件
  --node_id
    optional    string    query    节点ID
  --node_role
    optional    string    query    节点类型
  --order
    optional    string    query    排序顺序
  --order_by
    optional    string    query    选择排序列
  --per_page
    optional    string    query    每页记录数
  --show_all
    optional    boolean    query    是否显示全部
  --show_no_pid
    optional    boolean    query    是否显示没有后台进程的会话
  --state
    optional    string    query    指定状态
  --time
    optional    string    query    指定慢sql阈值
  --user
    optional    string    query    指定用户
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListConnectionProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListConnectionProcesses --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "connection_id": "value",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListConnectionProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    integer    根据条件筛选的总会话数
  user_info_list.[N]
    array<string>    用户列表
  db_info_list.[N]
    array<string>    数据库列表
  host_info_list.[N]
    array<string>    来源IP列表
  state_info_list.[N]
    array<string>    状态列表
  command_info_list.[N]
    array<string>    命令列表
  session_exec_time
    object    会话执行时间比例
  idle_session
    integer    空闲会话数
  active_session
    integer    运行会话数
  summary.[N].key
    string    概要参数名
  summary.[N].value
    integer    概要参数值
  user_stats.[N].key
    string    统计项名称
  user_stats.[N].value
    string    统计项值
  user_stats.[N].active_count
    integer    活跃数
  user_stats.[N].total_count
    integer    总数
  host_stats.[N].key
    string    统计项名称
  host_stats.[N].value
    string    统计项值
  host_stats.[N].active_count
    integer    活跃数
  host_stats.[N].total_count
    integer    总数
  db_stats.[N].key
    string    统计项名称
  db_stats.[N].value
    string    统计项值
  db_stats.[N].active_count
    integer    活跃数
  db_stats.[N].total_count
    integer    总数
  show_version_support_message
    boolean    是否显示版本支持信息
  show_warn_message
    boolean    是否告警信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
