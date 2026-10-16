# ListInstanceProcesses

查询进程列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/query-process-list`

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
    optional    integer    query    页码
  --db
    optional    string    query    数据库
  --engine_type
    optional    string    query    数据库引擎类型
  --host
    optional    string    query    访问来源IP
  --keywords
    optional    string    query    模糊搜索条件
  --network_type
    optional    string    query    数据库来源类型
  --node_id
    optional    string    query    节点ID
  --order
    optional    string    query    排序方式（asc/desc）
  --order_by
    optional    string    query    排序字段
  --per_page
    optional    integer    query    每页记录数
  --state
    optional    string    query    状态
  --user
    optional    string    query    用户名
```

## 请求示例

1. 执行 `hcloud DAS ListInstanceProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListInstanceProcesses --skeleton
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
    "cur_page": 1,
    "db": "value",
    "engine_type": "value",
    "host": "value",
    "keywords": "value",
    "network_type": "value",
    "node_id": "value",
    "order": "value",
    "order_by": "value",
    "per_page": 1,
    "state": "value",
    "user": "value"
  }
}
```

```bash
hcloud DAS ListInstanceProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_sync_time
    integer    同步时间
  total
    integer    总数
  data.[N]
    array<object>    数据列表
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
