# ListEngineProducts

查询产品规格列表。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --engine
    required    string    path    **参数解释**：
    消息引擎的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    rabbitmq：RabbitMQ引擎。
    **默认取值**：
    不涉及。
  --product_id
    optional    string    query    **参数解释**：
    产品ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    - c6.2u4g.single：对应规格rabbitmq.2u4g.single。
    - c6.4u8g.single：对应规格rabbitmq.4u8g.single。
    - c6.8u16g.single：对应规格rabbitmq.8u16g.single。
    - c6.16u32g.single：对应规格rabbitmq.16u32g.single。
    - c6.24u48g.single：对应规格rabbitmq.24u48g.single。
    - c6.2u4g.cluster：对应规格rabbitmq.2u4g.cluster。
    - c6.4u8g.cluster：对应规格rabbitmq.4u8g.cluster。
    - c6.8u16g.cluster：对应规格rabbitmq.8u16g.cluster。
    - c6.12u24g.cluster：对应规格rabbitmq.12u24g.cluster。
    - c6.16u32g.cluster：对应规格rabbitmq.16u32g.cluster。
    - c6.24u48g.cluster：对应规格rabbitmq.24u48g.cluster。
    - c6.32u64g.cluster：对应规格rabbitmq.32u64g.cluster。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RabbitMQ ListEngineProducts --cli-profile=profileName --engine=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  engine
    string    **参数解释**：
    消息引擎类型。
    **取值范围**：
    rabbitmq：RabbitMQ引擎。
  total
    integer    **参数解释**：
    查询结果总数。
    **取值范围**：
    不涉及。
  next_offset
    integer    **参数解释**：
    下一个偏移量。
    **取值范围**：
    不涉及。
  previous_offset
    integer    **参数解释**：
    前一个偏移量。
    **取值范围**：
    不涉及。
  versions.[N]
    array<string>    **参数解释**：
    支持的产品版本类型。
  products.[N].type
    string    **参数解释**：
    产品类型。
    **取值范围**：
    - single：单机。   
    - cluster：集群。
    [- single.professional：单机专业版，AMQP版本产品类型。](tag:hws,hws_hk,hws_eu,srg)
    [- cluster.professional：集群专业版，AMQP版本产品类型。](tag:hws,hws_hk,hws_eu,srg)
  products.[N].product_id
    string    **参数解释**：
    产品ID。
    **取值范围**：
    不涉及。
  products.[N].ecs_flavor_id
    string    **参数解释**：
    底层资源类型。
    **取值范围**：
    不涉及。
  products.[N].billing_code
    string    **参数解释**：
    账单计费类型。
    **取值范围**：
    不涉及。
  products.[N].arch_types.[N]
    array<string>    **参数解释**：
    CPU架构。
  products.[N].charging_mode.[N]
    array<string>    **参数解释**：
    计费模式。
  products.[N].ios.[N].io_spec
    string    **参数解释**：
    存储类型规格编码。
    **取值范围**：
    - dms.physical.storage.high.v2：高IO类型磁盘。
    - dms.physical.storage.ultra.v2：超高IO类型磁盘。
    [- dms.physical.storage.general：使用通用型SSD的磁盘类型。](tag:hws,hws_hk,ax,dt)
    [- dms.physical.storage.extreme：使用极速型SSD的磁盘类型。](tag:hws,hws_hk,ax,dt)
  products.[N].ios.[N].type
    string    **参数解释**：
    服务类型。
    **取值范围**：
    evs。
  products.[N].ios.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区。
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    不可用区。
  products.[N].support_features.[N]
    array<object>    **参数解释**：
    当前规格实例支持的功能特性列表。
  products.[N].properties.step_length
    string    **参数解释**：
    节点增长步长。
    **取值范围**：
    不涉及。
  products.[N].properties.max_queue_per_broker
    string    **参数解释**：
    每个Broker的最大队列。
    **取值范围**：
    不涉及。
  products.[N].properties.max_connection_per_broker
    string    **参数解释**：
    每个Broker的最大连接数。
    **取值范围**：
    不涉及。
  products.[N].properties.max_broker
    string    **参数解释**：
    Broker的最大个数。
    **取值范围**：
    不涉及。
  products.[N].properties.max_storage_per_node
    string    **参数解释**：
    每个节点的最大存储。单位为GB。
    **取值范围**：
    不涉及。
  products.[N].properties.max_consumer_per_broker
    string    **参数解释**：
    每个Broker的最大消费者数。
    **取值范围**：
    不涉及。
  products.[N].properties.min_broker
    string    **参数解释**：
    Broker的最小个数。
    **取值范围**：
    不涉及。
  products.[N].properties.max_bandwidth_per_broker
    string    **参数解释**：
    每个Broker的最大带宽。
    **取值范围**：
    不涉及。
  products.[N].properties.min_storage_per_node
    string    **参数解释**：
    每个节点的最小存储。单位为GB。
    **取值范围**：
    不涉及。
  products.[N].properties.max_tps_per_broker
    string    **参数解释**：
    每个Broker的最大TPS。
    **取值范围**：
    不涉及。
  products.[N].properties.engine_versions
    string    **参数解释**：
    消息引擎版本。
    **取值范围**：
    不涉及。
  products.[N].properties.product_alias
    string    **参数解释**：
    product_id的别名。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "engine": "string",
  "next_offset": 0,
  "previous_offset": 0,
  "products": [
    {
      "arch_types": [
        "string"
      ],
      "billing_code": "string",
      "charging_mode": [
        "string"
      ],
      "ecs_flavor_id": "string",
      "ios": [
        {
          "available_zones": [
            "string"
          ],
          "io_spec": "string",
          "type": "string",
          "unavailable_zones": [
            "string"
          ]
        }
      ],
      "product_id": "string",
      "properties": {
        "engine_versions": "string",
        "max_bandwidth_per_broker": "string",
        "max_broker": "string",
        "max_connection_per_broker": "string",
        "max_consumer_per_broker": "string",
        "max_queue_per_broker": "string",
        "max_storage_per_node": "string",
        "max_tps_per_broker": "string",
        "min_broker": "string",
        "min_storage_per_node": "string",
        "product_alias": "string",
        "step_length": "string"
      },
      "support_features": [
        {}
      ],
      "type": "string"
    }
  ],
  "total": 0,
  "versions": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
