# ListQueues

查询所属Vhost下Queue的列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用[查询所有实例列表](ListInstancesDetails.xml)接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --vhost
    required    string    path    **参数解释**：
     Vhost名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页查询单页数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
     分页查询偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0。
```

## 请求示例

1. 执行 `hcloud RabbitMQ ListQueues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ ListQueues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RabbitMQ ListQueues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    **参数解释**：
    当前显示数量。
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    查询结果总数。
    **取值范围**：
    不涉及。
  items.[N].vhost
    string    **参数解释**：
    Queue所属Vhost名称。
    **取值范围**：
    不涉及。
  items.[N].name
    string    **参数解释**：
    Queue名称。
    **取值范围**：
    不涉及。
  items.[N].durable
    boolean    **参数解释**：
    Queue是否开启持久化。
    **取值范围**：
    - true：开启持久化。
    - false：未开启持久化。
  items.[N].auto_delete
    boolean    **参数解释**：
    Queue是否开启自动删除。
    **取值范围**：
    - true：开启自动删除。
    - false：未开启自动删除。
  items.[N].messages
    integer    **参数解释**：
    待消费消息数。
    **取值范围**：
    不涉及。
  items.[N].consumers
    integer    **参数解释**：
    连接的消费者数。
    **取值范围**：
    不涉及。
  items.[N].policy
    string    **参数解释**：
    策略[（AMQP版本不支持policy，不涉及此参数）](tag:hws,hws_hk,,hws_eu,srg)。
    **取值范围**：
    不涉及。
  items.[N].arguments.x-message-ttl
    integer    **参数解释**：
    消息过期时间，发布到Queue的消息在被丢弃之前可以存活多长时间。
    **取值范围**：
    不涉及。
  items.[N].arguments.x-dead-letter-exchange
    string    **参数解释**：
    死信Exchange名称，消息被拒绝或过期时将重新发布到该Exchange。
    **取值范围**：
    不涉及。
  items.[N].arguments.x-dead-letter-routing-key
    string    **参数解释**：
    死信的RoutingKey，死信Exchange会发送死信消息到绑定对应RoutingKey的Queue上。
    **取值范围**：
    不涉及。
  items.[N].arguments.x-queue-mode
    string    **参数解释**：
    惰性队列[（AMQP版本默认持久化所有消息，不涉及此参数）](tag:hws,hws_hk,hws_eu,srg)。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "arguments": {
        "x-dead-letter-exchange": "dead-exchange-deal",
        "x-dead-letter-routing-key": "dead-ex-routing-key",
        "x-message-ttl": 60000
      },
      "auto_delete": false,
      "consumers": 0,
      "durable": true,
      "messages": 0,
      "name": "queue10",
      "vhost": "test"
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
