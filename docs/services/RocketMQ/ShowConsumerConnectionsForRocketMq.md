# ShowConsumerConnectionsForRocketMq

查询消费组内消费者列表

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/groups/{{group}}/clients`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
  --is_detail
    optional    boolean    query    **参数解释**：
    是否查询消费者详细列表，参数为“true”则表示查询详细列表，否则表示查询简易列表。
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
    1~50。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询， offset大于等于0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ShowConsumerConnectionsForRocketMq --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ShowConsumerConnectionsForRocketMq --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_detail": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RocketMQ ShowConsumerConnectionsForRocketMq --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  online
    boolean    **参数解释**：
    消费组是否在线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：在线。
    - false：不在线。
    **默认取值**：
    不涉及。
  subscription_consistency
    boolean    **参数解释**：
    订阅关系是否一致。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：一致。
    - false：不一致。
    **默认取值**：
    不涉及。
  total
    integer    **参数解释**：
    消费者总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  next_offset
    integer    **参数解释**：
    下个分页的offset。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  previous_offset
    integer    **参数解释**：
    上个分页的offset。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  clients.[N].language
    string    **参数解释**：
    客户端语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  clients.[N].version
    string    **参数解释**：
    客户端版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  clients.[N].client_id
    string    **参数解释**：
    客户端ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  clients.[N].client_addr
    string    **参数解释**：
    客户端地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  clients.[N].consume_type
    string    **参数解释**：
    消费类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - CONSUME_POP：POP消费模式
    - CONSUME_PASSIVELY：推消费模式
    - CONSUME_ACTIVELY：拉消费模式
    **默认取值**：
    不涉及。
  clients.[N].subscriptions.[N].topic
    string    **参数解释**：
    订阅的Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  clients.[N].subscriptions.[N].type
    string    **参数解释**：
    订阅类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - TAG：基于TAG进行订阅。
    - SQL92：基于消息属性进行复杂条件过滤的订阅。
    **默认取值**：
    不涉及。
  clients.[N].subscriptions.[N].expression
    string    订阅tag字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clients": [
    {
      "client_addr": "192.168.0.1:65233",
      "client_id": "192.168.0.1@consumer1",
      "language": "JAVA",
      "subscriptions": [
        {
          "expression": "tagA",
          "topic": "topicA",
          "type": "TAG"
        }
      ],
      "version": "V4_8_0"
    }
  ],
  "group_name": "test",
  "next_offset": -1,
  "online": true,
  "previous_offset": -1,
  "subscription_consistency": true,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
