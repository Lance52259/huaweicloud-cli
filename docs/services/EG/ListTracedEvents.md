# ListTracedEvents

查询事件追踪列表。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/traced-events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud EG ListTracedEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListTracedEvents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG ListTracedEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
