# CreateRocketMqMigrationTask

新建元数据迁移任务。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/metadata`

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
  --name
    required    string    query    **参数解释**：
    迁移任务名称，名称规则参考创建实例。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --overwrite
    required    string    query    **参数解释**：
    true开启同名覆盖，会对已有的同名元数据的配置进行修改，false时当Topic或group已存在则会报错。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    required    string    query    **参数解释**：
    迁移任务类型，分为自建RocketMQ上云(rocketmq)、自建RabbitMQ上云(rabbitToRocket)
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --bindings.[N].destination
    optional    string    body    **参数解释**：
    消息的目标。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --bindings.[N].destination_type
    optional    string    body    **参数解释**：
    目标的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - exchange：交换机。
    - queue：队列。[RabbitMQ AMQP版本只支持绑定queue。](tag:hws,hws_hk)
    **默认取值**：
    不涉及。
  --bindings.[N].routing_key
    optional    string    body    **参数解释**：
    路由键。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --bindings.[N].source
    optional    string    body    **参数解释**：
    消息的来源。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --bindings.[N].vhost
    optional    string    body    **参数解释**：
    vhost名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --exchanges.[N].durable
    optional    boolean    body    **参数解释**：
    是否持久化。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：持久化。
    - false：不进行持久化。
    **默认取值**：
    不涉及。
  --exchanges.[N].name
    optional    string    body    **参数解释**：
    交换机名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --exchanges.[N].type
    optional    string    body    **参数解释**：
    交换机类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - topic：支持routing key的模糊匹配。
    - direct：按routing key精确匹配进行消息路由。
    - fanout：广播模式，消息会发送到所有绑定的队列，忽略routing key。
    - headers：根据消息头（headers）中的键值对进行路由，而不是routing key。
    **默认取值**：
    不涉及。
  --exchanges.[N].vhost
    optional    string    body    **参数解释**：
    vhost名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --queues.[N].durable
    optional    boolean    body    **参数解释**：
    是否持久化。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：持久化。
    - false：不进行持久化。
    **默认取值**：
    不涉及。
  --queues.[N].name
    optional    string    body    **参数解释**：
    队列名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --queues.[N].vhost
    optional    string    body    **参数解释**：
    vhost名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --subscription_group_table.{*}.consume_broadcast_enable
    optional    boolean    body    **参数解释**：
    是否允许以广播模式消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：允许以广播模式消费。
    - false：不允许以广播模式消费。
    **默认取值**：
    不涉及。
  --subscription_group_table.{*}.consume_enable
    optional    boolean    body    **参数解释**：
    是否允许消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：允许消费。
    - false：不允许消费。
    **默认取值**：
    true。
  --subscription_group_table.{*}.consume_from_min_enable
    optional    boolean    body    **参数解释**：
    是否从最小偏移量开始消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是。
    - false：不是。
    **默认取值**：
    true。
  --subscription_group_table.{*}.group_name
    optional    string    body    **参数解释**：
    消费组名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --subscription_group_table.{*}.notify_consumer_ids_changed_enable
    optional    boolean    body    **参数解释**：
    消费者ID变化时是否通知。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是。
    - false：不是。
    **默认取值**：
    true。
  --subscription_group_table.{*}.retry_max_times
    optional    integer    body    **参数解释**：
    消费最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    16。
  --subscription_group_table.{*}.retry_queue_nums
    optional    integer    body    **参数解释**：
    消费最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    1。
  --subscription_group_table.{*}.which_broker_when_consume_slow
    optional    integer    body    **参数解释**：
    慢消费时选择的broker节点ID
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    1。
  --topic_config_table.{*}.order
    optional    boolean    body    **参数解释**：
    是否有序消息。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：有序消息。
    - false：无序消息。
    **默认取值**：
    false。
  --topic_config_table.{*}.perm
    optional    integer    body    **参数解释**：
    Topic权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - PUB：拥有发布权限。
    - SUB：拥有订阅权限。
    - PUB|SUB：拥有发布订阅权限。
    - DENY：无权限。
    **默认取值**：
    6。
  --topic_config_table.{*}.read_queue_nums
    optional    integer    body    **参数解释**：
    读队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    16。
  --topic_config_table.{*}.topic_filter_type
    optional    string    body    **参数解释**：
    Topic过滤类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SINGLE_TAG：单标签
      - MULTI_TAG：多标签
    **默认取值**：
    不涉及。
  --topic_config_table.{*}.topic_name
    optional    string    body    **参数解释**：
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic_config_table.{*}.topic_sys_flag
    optional    integer    body    **参数解释**：
    Topic系统标志位。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0。
  --topic_config_table.{*}.write_queue_nums
    optional    integer    body    **参数解释**：
    写队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    16。
  --vhosts.[N].name
    optional    string    body    **参数解释**：
    vhost名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ CreateRocketMqMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ CreateRocketMqMigrationTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bindings": [
      {
        "destination": "value",
        "destination_type": "value",
        "routing_key": "value",
        "source": "value",
        "vhost": "value"
      }
    ],
    "exchanges": [
      {
        "durable": true,
        "name": "value",
        "type": "value",
        "vhost": "value"
      }
    ],
    "queues": [
      {
        "durable": true,
        "name": "value",
        "vhost": "value"
      }
    ],
    "subscription_group_table": {
      "{*}": {
        "consume_broadcast_enable": true,
        "consume_enable": true,
        "consume_from_min_enable": true,
        "group_name": "value",
        "notify_consumer_ids_changed_enable": true,
        "retry_max_times": 1,
        "retry_queue_nums": 1,
        "which_broker_when_consume_slow": 1
      }
    },
    "topic_config_table": {
      "{*}": {
        "order": true,
        "perm": 1,
        "read_queue_nums": 1,
        "topic_filter_type": "value",
        "topic_name": "value",
        "topic_sys_flag": 1,
        "write_queue_nums": 1
      }
    },
    "vhosts": [
      {
        "name": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "name": "value",
    "overwrite": "value",
    "type": "value"
  }
}
```

```bash
hcloud RocketMQ CreateRocketMqMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    任务ID。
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
  "task_id": "6cf4dcd3-8471-4139-8b5b-8a3a71f704c7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
