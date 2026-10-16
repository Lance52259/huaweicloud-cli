# ListSlowlog

查询慢日志。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/slowlog`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    string    query    查询结束时间，时间为UTC时间的Unix时间戳。如：1599494399000。
  --start_time
    required    string    query    查询开始时间，时间为UTC时间的Unix时间戳。如：1598803200000。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --role
    optional    string    query    查询节点，分为proxy和server。
  --sort_dir
    optional    string    query    降序或升序（分别对应desc和asc，默认为“desc”）
  --sort_key
    optional    string    query    返回结果按该关键字排序，支持start_time，duration，默认为“start_time”
```

## 请求示例

1. 执行 `hcloud DCS ListSlowlog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListSlowlog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "role": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud DCS ListSlowlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    慢日志总条数
  count
    integer    总数
  slowlogs.[N].id
    integer    慢日志的唯一标识
  slowlogs.[N].command
    string    慢命令
  slowlogs.[N].start_time
    string    执行开始时间,格式为“2020-06-19T07:06:07Z”
  slowlogs.[N].duration
    string    持续时间，单位是ms
  slowlogs.[N].shard_name
    string    慢命令所在的分片名称，仅在实例类型为集群时支持
  slowlogs.[N].database_id
    integer    数据库id，当前只对指定客户开放
  slowlogs.[N].username
    string    操作慢日志的账号名称，当前只对指定客户开放
  slowlogs.[N].node_role
    string    **参数解释**：
    节点类型。
    **取值范围**：
    不涉及。
  slowlogs.[N].client_ip
    string    **参数解释**：
    客户端IP地址。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "slowlogs": [
    {
      "command": "SLOWLOG GET 128",
      "database_id": 1,
      "duration": "17",
      "id": 1,
      "shard_name": "group-0",
      "start_time": "2020-06-19T07:06:07Z",
      "username": "default"
    }
  ],
  "total_num": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid start_time in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
