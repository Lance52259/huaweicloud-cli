# ListEngineProducts

查询产品规格列表。

- 云服务：Kafka（Kafka）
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
    kafka
    **默认取值**：
    不涉及。
  --product_id
    optional    string    query    **参数解释**：
    产品ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- s6.2u4g.single.small：对应规格kafka.2u4g.single.small。](tag:ax,dt,hws,hws_eu,hws_hk,srg)
    [- c6.2u4g.single：对应规格kafka.2u4g.single。](tag:ax,dt,hws,hws_eu,hws_hk,srg)
    [- s6.2u4g.cluster.small：对应规格kafka.2u4g.cluster.small。](tag:ax,dt,hws,hws_eu,hws_hk,srg)
    - c6.2u4g.cluster：对应规格kafka.2u4g.cluster。
    - c6.4u8g.cluster：对应规格kafka.4u8g.cluster。
    - c6.8u16g.cluster：对应规格kafka.8u16g.cluster。
    - c6.12u24g.cluster：对应规格kafka.12u24g.cluster。
    - c6.16u32g.cluster：对应规格kafka.16u32g.cluster。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ListEngineProducts --cli-profile=profileName --engine=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  engine
    string    **参数解释**：
    分布式消息服务的产品类型。
    **取值范围**：
    kafka。
  versions.[N]
    array<string>    **参数解释**：
    支持的产品版本类型。
  products.[N].type
    string    **参数解释**：
    产品类型。
    **取值范围**：
    - single：单机。
    - cluster：集群。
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
    磁盘IO编码。
    **取值范围**：
    - dms.physical.storage.high.v2：高IO类型磁盘。
    - dms.physical.storage.ultra.v2：超高IO类型磁盘。
    [- dms.physical.storage.general：使用通用型SSD的磁盘类型。](tag:hws,hws_hk,ax,dt)
    [- dms.physical.storage.extreme：使用极速型SSD的磁盘类型。](tag:hws,hws_hk,ax,dt)
  products.[N].ios.[N].type
    string    **参数解释**：
    磁盘类型。
    **取值范围**：
    evs。
  products.[N].ios.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区。
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    不可用区。
  products.[N].support_features.[N].name
    string    **参数解释**：
    功能名称。
    **取值范围**：
    不涉及。
  products.[N].support_features.[N].properties.max_task
    string    **参数解释**：
    Smart Connect的最大任务数。
    **取值范围**：
    不涉及。
  products.[N].support_features.[N].properties.min_task
    string    **参数解释**：
    Smart Connect的最小任务数。
    **取值范围**：
    不涉及。
  products.[N].support_features.[N].properties.max_node
    string    **参数解释**：
    Smart Connect的最大节点数。
    **取值范围**：
    不涉及。
  products.[N].support_features.[N].properties.min_node
    string    **参数解释**：
    Smart Connect的最小节点数。
    **取值范围**：
    不涉及。
  products.[N].properties.max_partition_per_broker
    string    **参数解释**：
    每个Broker的最大分区数。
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
        "max_consumer_per_broker": "string",
        "max_partition_per_broker": "string",
        "max_storage_per_node": "string",
        "max_tps_per_broker": "string",
        "min_broker": "string",
        "min_storage_per_node": "string",
        "product_alias": "string"
      },
      "support_features": [
        {
          "name": "string",
          "properties": {
            "max_node": "string",
            "max_task": "string",
            "min_node": "string",
            "min_task": "string"
          }
        }
      ],
      "type": "string"
    }
  ],
  "versions": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
