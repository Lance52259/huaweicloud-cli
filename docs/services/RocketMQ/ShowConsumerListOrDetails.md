# ShowConsumerListOrDetails

查询消费列表或详情。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/topics`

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
  --limit
    optional    integer    query    **参数解释**：
    当次查询返回Topic的最大个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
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
    0。
  --topic
    optional    string    query    **参数解释**：
    待查询的Topic，不指定时查询Topic列表，指定时查询详情。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ShowConsumerListOrDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ShowConsumerListOrDetails --skeleton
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
    "limit": 1,
    "offset": 1,
    "topic": "value"
  }
}
```

```bash
hcloud RocketMQ ShowConsumerListOrDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N]
    array<string>    **参数解释**：
    Topic列表（当查询Topic消费“列表”时才显示此参数）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  total
    integer    **参数解释**：
    Topic总数（当查询Topic消费“列表”时才显示此参数）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  lag
    integer    **参数解释**：
    消费堆积总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  max_offset
    integer    **参数解释**：
    消息总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  consumer_offset
    integer    **参数解释**：
    已消费消息数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].broker_name
    string    **参数解释**：
    Topic关联代理名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].queues.[N].id
    integer    **参数解释**：
    队列ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].queues.[N].lag
    integer    **参数解释**：
    队列消费堆积总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].queues.[N].broker_offset
    integer    **参数解释**：
    队列消息总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].queues.[N].consumer_offset
    integer    **参数解释**：
    已消费消息数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].queues.[N].last_message_time
    integer    **参数解释**：
    最新消费消息的存储时间，Unix毫秒时间戳格式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].queues.[N].client_id
    string    **参数解释**：
    客户端ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "brokers": [
    {
      "broker_name": "string",
      "queues": [
        {
          "broker_offset": 0,
          "client_id": "string",
          "consumer_offset": 0,
          "id": 0,
          "lag": 0,
          "last_message_time": 1679398537088
        }
      ]
    }
  ],
  "consumer_offset": 0,
  "lag": 0,
  "max_offset": 0,
  "topics": [
    "topic01",
    "topic02"
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
