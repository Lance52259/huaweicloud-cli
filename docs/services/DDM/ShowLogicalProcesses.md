# ShowLogicalProcesses

查询逻辑会话列表

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/logical-processes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --keyword
    optional    string    query    会话结果筛选关键字，支持返回结果全字段模糊匹配，长度最大255
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~128。不传该参数时，默认值为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ShowLogicalProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ShowLogicalProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDM ShowLogicalProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logical_processes.[N].id
    string    会话id
  logical_processes.[N].user
    string    当前连接用户
  logical_processes.[N].host
    string    所属的 IP 和端口
  logical_processes.[N].db
    string    数据库名
  logical_processes.[N].command
    string    连接状态，一般是休眠（sleep），查询（query），连接（connect）
  logical_processes.[N].time
    string    连接状态持续的时间，单位是秒（s）
  logical_processes.[N].state
    string    当前 SQL 语句的状态
  logical_processes.[N].info
    string    当前所执行的 SQL 语句
  total_count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logical_processes": [
    {
      "command": "Query",
      "db": "None",
      "host": "127.0.0.1:54486",
      "id": "4564224",
      "info": "show processlist",
      "state": "starting",
      "time": "0",
      "user": "drdsagent"
    }
  ],
  "total_count": 125
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
