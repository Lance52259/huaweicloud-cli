# ListEvents

该 API 用于查询服务器事件列表

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --from
    required    string    query    查询开始时间，格式为时间戳（毫秒），from 必须小于 to，且查询时间范围最大不超过30天。
  --to
    required    string    query    查询截止时间，格式为时间戳（毫秒），from 必须小于 to，且查询时间范围最大不超过30天。
  --event_level
    optional    string    query    事件级别，值为critical为紧急，major为重要，minor为次要，info为提示
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    分页游标
  --resource_id
    optional    string    query    告警资源ID
```

## 请求示例

1. 执行 `hcloud CloudDC ListEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ListEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_level": "value",
    "from": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "to": "value"
  }
}
```

```bash
hcloud CloudDC ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].event_id
    string    事件ID
  events.[N].message_id
    string    描述ID
  events.[N].event_message
    string    事件描述
  events.[N].event_level
    string    事件级别，枚举类型：critical, major, minor, info
  events.[N].status
    string    事件状态
  events.[N].resource_id
    string    资源ID，最大长度128
  events.[N].time
    integer    事件发生时间，UNIX时间戳，单位毫秒
  events.[N].origin_event
    string    原始事件，最大长度4096
  count
    integer    事件列表总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "events": [
    {
      "event_id": "string",
      "event_level": "critical",
      "event_message": "string",
      "message_id": "string",
      "origin_event": "string",
      "resource_id": "string",
      "status": "string",
      "time": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
