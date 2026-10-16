# ListMessages

查询消息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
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
    required    string    query    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --end_time
    optional    string    query    **参数解释**：
    结束时间。
    **约束限制**：
    不通过msg_id精确查询消息时，此参数必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --key
    optional    string    query    **参数解释**：
    消息的key。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --msg_id
    optional    string    query    **参数解释**：
    消息ID。
    **约束限制**：
    不通过时间范围查询消息时，此参数必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
  --queue
    optional    string    query    **参数解释**：
    队列。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --start_time
    optional    string    query    **参数解释**：
    开始时间。
    **约束限制**：
    不通过msg_id精确查询消息时，此参数必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "key": "value",
    "limit": 1,
    "msg_id": "value",
    "offset": 1,
    "queue": "value",
    "start_time": "value",
    "topic": "value"
  }
}
```

```bash
hcloud RocketMQ ListMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  messages.[N].msg_id
    string    **参数解释**：
    消息ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].instance_id
    string    **参数解释**：
    实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].topic
    string    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].store_timestamp
    number    **参数解释**：
    存储消息的时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].born_timestamp
    number    **参数解释**：
    产生消息的时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].reconsume_times
    integer    **参数解释**：
    重试次数。
    **取值范围**：
    不涉及。
  messages.[N].body
    string    **参数解释**：
    消息体。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].body_crc
    number    **参数解释**：
    消息体校验和。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].store_size
    number    **参数解释**：
    存储大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].property_list.[N].name
    string    **参数解释**：
    属性名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].property_list.[N].value
    string    **参数解释**：
    属性值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].born_host
    string    **参数解释**：
    产生消息的主机IP。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].store_host
    string    **参数解释**：
    存储消息的主机IP。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].queue_id
    integer    **参数解释**：
    队列ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  messages.[N].queue_offset
    integer    **参数解释**：
    在队列中的偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  total
    number    **参数解释**：
    消息总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "messages": [
    {
      "body": "xxxx",
      "body_crc": 1932557065,
      "born_host": "192.168.0.66:50098",
      "born_timestamp": 1648888166275,
      "instance_id": "11c45539-xxxx-xxxx-xxxx-812c41f61f30",
      "msg_id": "C0A807C9000027740000000000000030",
      "property_list": [
        {
          "name": "KEYS",
          "value": ""
        },
        {
          "name": "UNIQ_KEY",
          "value": "7F00000123DC6E0BE85808B037820000"
        },
        {
          "name": "CLUSTER",
          "value": "DmsCluster"
        },
        {
          "name": "TAGS",
          "value": ""
        }
      ],
      "queue_id": 2,
      "queue_offset": 0,
      "reconsume_times": 0,
      "store_host": "192.168.7.201:10100",
      "store_size": 175,
      "store_timestamp": 1648888166319,
      "topic": "topic-test"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
