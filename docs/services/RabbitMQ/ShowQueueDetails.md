# ShowQueueDetails

查询指定Queue详情。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues/{{queue}}`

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
  --queue
    required    string    path    **参数解释**：
    Queue名称。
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
```

## 请求示例

```bash
hcloud RabbitMQ ShowQueueDetails --cli-profile=profileName --project_id=value --instance_id=value --queue=value --vhost=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vhost
    string    **参数解释**：
    Queue所属Vhost名称。
    **取值范围**：
    不涉及。
  name
    string    **参数解释**：
    Queue名称。
    **取值范围**：
    不涉及。
  durable
    boolean    **参数解释**：
    Queue是否开启持久化。
    **取值范围**：
    - true：开启持久化。
    - false：未开启持久化。
  auto_delete
    boolean    **参数解释**：
    Queue是否开启自动删除。
    **取值范围**：
    - true：开启自动删除。
    - false：未开启自动删除。
  messages
    integer    **参数解释**：
    待消费消息数。
    **取值范围**：
    不涉及。
  consumers
    integer    **参数解释**：
    连接的消费者数。
    **取值范围**：
    不涉及。
  policy
    string    **参数解释**：
    策略[（AMQP版本不支持policy，不涉及此参数）](tag:hws,hws_hk,hws_eu,srg)。
    **取值范围**：
    不涉及。
  arguments.x-message-ttl
    integer    **参数解释**：
    消息过期时间，发布到Queue的消息在被丢弃之前可以存活多长时间。
    **取值范围**：
    不涉及。
  arguments.x-dead-letter-exchange
    string    **参数解释**：
    死信Exchange名称，消息被拒绝或过期时将重新发布到该Exchange。
    **取值范围**：
    不涉及。
  arguments.x-dead-letter-routing-key
    string    **参数解释**：
    死信的RoutingKey，死信Exchange会发送死信消息到绑定对应RoutingKey的Queue上。
    **取值范围**：
    不涉及。
  arguments.x-queue-mode
    string    **参数解释**：
    惰性队列[（AMQP版本默认持久化所有消息，不涉及此参数）](tag:hws,hws_hk,hws_eu,srg)。
    **取值范围**：
    不涉及。
  consumer_details.[N].consumer_tag
    string    **参数解释**：
    消费者标识。
    **取值范围**：
    不涉及。
  consumer_details.[N].channel_details.name
    string    **参数解释**：
    channel信息，包括客户端IP:Port到服务端IP:Port(channel_id)。
    **取值范围**：
    不涉及。
  consumer_details.[N].channel_details.number
    integer    **参数解释**：
    channel数量。
    **取值范围**：
    不涉及。
  consumer_details.[N].channel_details.user
    string    **参数解释**：
    消费者用户名，在开启ACL访问控制后返回真实用户名，未开启ACL时返回null。
    **取值范围**：
    不涉及。
  consumer_details.[N].channel_details.connection_name
    string    **参数解释**：
    connection信息，包括客户端IP:Port到服务端IP:Port。
    **取值范围**：
    不涉及。
  consumer_details.[N].channel_details.peer_host
    string    **参数解释**：
    连接的消费者IP。
    **取值范围**：
    不涉及。
  consumer_details.[N].channel_details.peer_port
    integer    **参数解释**：
    连接的消费者进程端口号。
    **取值范围**：
    不涉及。
  consumer_details.[N].ack_required
    boolean    **参数解释**：
    消费者客户端是否设置手动ack。
    **取值范围**：
    - true：设置手动ack。
    - false：不设置手动ack。
  consumer_details.[N].prefetch_count
    integer    **参数解释**：
    消费者客户端预取值。
    **取值范围**：
    不涉及。
  queue_bindings.[N].source
    string    **参数解释**：
    Exchange名称。
    **取值范围**：
    不涉及。
  queue_bindings.[N].destination_type
    string    **参数解释**：
    绑定目标的类型。
    **取值范围**：
    - exchange：交换机。
    - queue：队列。
  queue_bindings.[N].destination
    string    **参数解释**：
    绑定目标。
    **取值范围**：
    不涉及。
  queue_bindings.[N].routing_key
    string    **参数解释**：
    绑定键值。
    **取值范围**：
    不涉及。
  queue_bindings.[N].properties_key
    string    **参数解释**：
    经过URL转译后routing_key。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arguments": {
    "x-dead-letter-exchange": "dead-exchange-deal",
    "x-dead-letter-routing-key": "dead-ex-routing-key",
    "x-message-ttl": 60000,
    "x-queue-mode": "lazy"
  },
  "auto_delete": false,
  "consumer_details": [
    {
      "ack_required": true,
      "channel_details": {
        "connection_name": "connection_name",
        "name": "channel_name",
        "number": 1,
        "peer_host": "192.128.1.254",
        "peer_port": 12345,
        "user": "root"
      },
      "consumer_tag": "tag",
      "prefetch_count": 200
    }
  ],
  "consumers": 10,
  "durable": true,
  "messages": 100,
  "name": "testQueue",
  "policy": "ttl",
  "queue_bindings": [
    {
      "destination": "testQueue",
      "destination_type": "queue",
      "properties_key": "info",
      "routing_key": "info",
      "source": "amq.direct"
    }
  ],
  "vhost": "default"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
