# ListTracedEvents

查询事件追踪列表。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/traced-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    required    string    query    通道ID
  --end_time
    required    integer    query    查询数据结束时间
  --start_time
    required    integer    query    查询数据起始时间
  --event_id
    optional    string    query    指定查询事件的Id
  --event_type
    optional    string    query    指定查询的事件类型，精准匹配
  --limit
    optional    string    query    每页显示的条目数量，不能小于0
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --source_name
    optional    string    query    事件源名称
  --subscription_name
    optional    string    query    事件订阅名称
```

## 请求示例

1. 执行 `hcloud EG ListTracedEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListTracedEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "channel_id": "value",
    "end_time": 1,
    "event_id": "value",
    "event_type": "value",
    "limit": "value",
    "offset": 1,
    "source_name": "value",
    "start_time": 1,
    "subscription_name": "value"
  }
}
```

```bash
hcloud EG ListTracedEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  result.[N].subscription_name
    string    -
  result.[N].source_name
    string    -
  result.[N].source_provider
    string    -
  result.[N].event_type
    string    -
  result.[N].event_id
    string    -
  result.[N].event_received_time
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    "string"
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
