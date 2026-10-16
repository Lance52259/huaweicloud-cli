# ListEvents

查询事件列表接口用于获取系统中记录的事件信息。该接口适用于以下场景：当用户需要监控系统状态、排查问题或进行审计时，可通过此接口查询系统中发生的事件记录。使用该接口的前提条件是用户具有相应的权限，并且系统中已存在事件记录。查询操作完成后，接口将返回事件列表，包含事件ID、类型、时间、描述等信息。若用户无权限、事件记录不存在或查询参数有误，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    query    **参数解释**：事件所属资源名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --resource
    required    string    query    **参数解释**：事件所属资源类型。可选值为pools，表示资源池。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --continue
    optional    string    query    **参数解释**：分页查询的上一页标记，内容为UUID字符串，查询第一页时为空。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：单页查询最大数量，该值为空或者0时默认返回500条记录，单页最大允许查询500条记录。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --since
    optional    integer    query    **参数解释**：事件开始时间戳。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    query    **参数解释**：事件类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Normal：正常
    - Warning：异常
    **默认取值**：不涉及。
  --until
    optional    integer    query    **参数解释**：事件结束时间戳。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "continue": "value",
    "limit": 1,
    "name": "value",
    "resource": "value",
    "since": 1,
    "type": "value",
    "until": 1
  }
}
```

```bash
hcloud ModelArts ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数描述**：API版本。
    **取值范围**：可选值如下：
    - v1
  kind
    string    **参数描述**：资源类型。
    **取值范围**：可选值如下：
    - EventList：事件列表
  metadata.continue
    string    **参数描述**：分页标记。
    **取值范围**：不涉及。
  metadata.remainingItemCount
    integer    **参数描述**：分页剩余数量。
    **取值范围**：不涉及。
  items.[N].apiVersion
    string    **参数描述**：API版本。
    **取值范围**：可选值如下：
    - v1
  items.[N].kind
    string    **参数描述**：资源类型。
    **取值范围**：可选值如下：
    - Event：事件
  items.[N].type
    string    **参数描述**：事件类型。
    **取值范围**：可选值如下：
    - Normal：正常
    - Warning：异常
  items.[N].firstTimestamp
    string    **参数描述**：事件第一次出现时间。
    **取值范围**：不涉及。
  items.[N].lastTimestamp
    string    **参数描述**：事件最后一次出现时间。
    **取值范围**：不涉及。
  items.[N].count
    integer    **参数描述**：事件连续出现次数。
    **取值范围**：不涉及。
  items.[N].reason
    string    **参数描述**：事件产生的原因。
    **取值范围**：不涉及。
  items.[N].message
    string    **参数描述**：事件详细信息。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2022-12-30T02:16:19Z",
      "kind": "Event",
      "lastTimestamp": "2022-12-30T02:16:19Z",
      "message": "Pool resources status changed, available/abnormal/creating/deleting count from 1/0/0/0 to 0/1/0/0, timestamp: 1672366579.",
      "reason": "PoolResourcesStatusChange",
      "type": "Warning"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-02T09:02:45Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-02T09:02:45Z",
      "message": "Pool resources status changed, available/abnormal/creating/deleting count from 0/1/0/0 to 1/0/0/0, timestamp: 1672650165.",
      "reason": "PoolResourcesStatusChange",
      "type": "Normal"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-16T06:55:35Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-16T06:55:35Z",
      "message": "Pool status changed, from Running to Abnormal, details: .",
      "reason": "PoolStatusChange",
      "type": "Warning"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-16T06:57:51Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-16T06:57:51Z",
      "message": "Pool resources status changed, available/abnormal/creating/deleting count from 1/0/0/0 to 0/1/0/0, timestamp: 1673852271.",
      "reason": "PoolResourcesStatusChange",
      "type": "Warning"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-29T02:29:04Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-29T02:29:04Z",
      "message": "Pool status changed, from Abnormal to Running.",
      "reason": "PoolStatusChange",
      "type": "Normal"
    }
  ],
  "kind": "EventList",
  "metadata": {
    "continue": "52eddc13-cfad-42d3-aee4-92fea5813e7f"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Pool {name} not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
