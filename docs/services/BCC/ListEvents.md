# ListEvents

查询事件数据

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/events`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    查询范围结束时间，例如：2025-03-20T09:31:45Z。
  --event_level
    optional    string    query    事件等级，取值范围：Critical,Major,Minor,Info
  --event_name
    optional    string    query    事件名称，长度范围4-64个字符。
  --event_source
    optional    string    query    事件源，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为10，用于限制结果数据条数。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --region_id
    optional    string    query    区域ID
  --resource_id
    optional    string    query    资源ID，长度范围16-64个字符。
  --start_time
    optional    string    query    查询范围起始时间，例如：2025-03-20T09:31:45Z。
```

## 请求示例

1. 执行 `hcloud BCC ListEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "event_level": "value",
    "event_name": "value",
    "event_source": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "resource_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud BCC ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    本次分页查询响应的事件条数
  next_marker
    string    下一页的marker
  events.[N].event_id
    string    事件ID
  events.[N].event_name
    string    事件名称
  events.[N].event_type
    string    事件类型
  events.[N].event_source
    string    事件来源，取值范围：SYS.CBR,SYS.RDS,SYS.GaussDB
  events.[N].time
    string    事件产生时间
  events.[N].detail.content
    string    事件内容
  events.[N].detail.group_id
    string    组ID
  events.[N].detail.resource_id
    string    资源ID
  events.[N].detail.resource_name
    string    资源名
  events.[N].detail.event_state
    string    事件状态，取值范围：normal,warning,incident
  events.[N].detail.event_level
    string    事件级别，取值范围：Critical,Major,Minor,Info
  events.[N].detail.event_user
    string    事件用户
  events.[N].detail.event_type
    string    事件类型
  events.[N].detail.dimensions
    string    事件维度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 49,
  "events": [
    {
      "detail": {
        "content": "{\"request_id\": \"req-09921ee57b244e52e370a588f27c8e28\", \"vault_id\": \"f943ef69-1071-4a46-9c45-962c7f826da5\", \"vault_spec_code\": \"vault.backup.server.normal\", \"vault_status\": \"available\", \"vault_used\": 65864, \"vault_size\": 160}",
        "dimensions": "[]",
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "6fdb9474162e4661bc39e41a718cf3f9",
        "group_id": "",
        "resource_id": "f943ef69-1071-4a46-9c45-962c7f826da5",
        "resource_name": "vault-bcc-01"
      },
      "event_id": "ev1746664615957eyzRmoyL0",
      "event_name": "backupDeletionSucceeded",
      "event_source": "SYS.CBR",
      "event_type": "EVENT.SYS",
      "time": "2025-05-08T00:36:55Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
