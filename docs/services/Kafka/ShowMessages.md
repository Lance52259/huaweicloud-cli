# ShowMessages

查询分区指定时间段的消息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic
    required    string    path    **参数解释**：
    Topic名称。
    **约束限制**：
    Topic名称必须以字母开头且只支持大小写字母、中横线、下划线以及数字。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --end_time
    optional    string    query    **参数解释**：
    查询结束时间，为Unix时间戳格式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    系统当前时间。
  --limit
    optional    integer    query    **参数解释**：
    单页返回消息数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
  --partition
    optional    string    query    **参数解释**：
    分区编号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    默认值为-1，若传入值为-1，则查询所有分区。
  --start_time
    optional    string    query    **参数解释**：
    查询起始时间，为Unix时间戳格式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0。
```

## 请求示例

1. 执行 `hcloud Kafka ShowMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ShowMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "partition": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud Kafka ShowMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  messages.[N].topic
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  messages.[N].partition
    integer    **参数解释**：
    分区编号。
    **取值范围**：
    不涉及。
  messages.[N].message_offset
    integer    **参数解释**：
    消息编号。
    **取值范围**：
    不涉及。
  messages.[N].size
    integer    **参数解释**：
    消息大小，单位字节。
    **取值范围**：
    不涉及。
  messages.[N].timestamp
    integer    **参数解释**：
    生产消息的时间。
    格式为Unix时间戳。单位为毫秒。
    **取值范围**：
    不涉及。
  messages_count
    integer    **参数解释**：
    消息总数。
    **取值范围**：
    不涉及。
  offsets_count
    integer    **参数解释**：
    总页数。
    **取值范围**：
    不涉及。
  offset
    integer    **参数解释**：
    当前页数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "messages": [
    {
      "message_offset": 7,
      "partition": 0,
      "size": 6,
      "timestamp": 1568125036045,
      "topic": "mytest"
    }
  ],
  "messages_count": 1,
  "offset": 1,
  "offsets_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
