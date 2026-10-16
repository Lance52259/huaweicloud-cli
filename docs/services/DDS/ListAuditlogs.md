# ListAuditlogs

获取审计日志列表。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auditlog`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --end_time
    required    string    query    查询结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间，时间跨度不超过30天。其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
  --start_time
    required    string    query    查询开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --limit
    optional    integer    query    查询记录数。取值范围：1~100。不传该参数时，默认查询前100条实例信息。
  --node_id
    optional    string    query    查询审计日志的节点ID。不传值，默认查询所有的节点,集群实例审计日志分布在mongos节点上。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DDS ListAuditlogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListAuditlogs --skeleton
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
    "node_id": "value",
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud DDS ListAuditlogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_record
    integer    总记录数。
  total_size
    integer    当前实例审计日志使用总量，单位：byte。
  audit_logs.[N].node_id
    string    节点ID。
  audit_logs.[N].id
    string    审计日志ID。
  audit_logs.[N].name
    string    审计日志文件名。
  audit_logs.[N].size
    integer    审计日志大小，单位：byte。
  audit_logs.[N].start_time
    string    审计日志开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
  audit_logs.[N].end_time
    string    审计日志结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_logs": [
    {
      "end_time": "2020-12-11T18:17:25+0800",
      "id": "10190012aae94b38a10269b8ad025fc1no02_1607681849871",
      "name": "0a84b6e97780d3271fd0c00f2db42932_audit_log_65d3fe0c50984b35bc1a36e9b7c7de98in02_10190012aae94b38a10269b8ad025fc1no02_1607681849871",
      "node_id": "10190012aae94b38a10269b8ad025fc1no02",
      "size": "2473",
      "start_time": "2020-12-11T18:14:49+0800"
    }
  ],
  "total_record": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
