# ShowEngineInstanceExtendProductInfo

查询新规格实例可扩容列表

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/extend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎的类型。支持的类型为rabbitmq。
  --instance_id
    required    string    path    实例ID。
  --type
    optional    string    query    **参数解释**：
    产品的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    advanced：专享版
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RabbitMQ ShowEngineInstanceExtendProductInfo --cli-profile=profileName --project_id=value --engine=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数。
  next_offset
    integer    下一个偏移量。
  previous_offset
    integer    前一个偏移量。
  engine
    string    消息引擎类型。
  versions.[N]
    array<string>    消息引擎支持的版本。
  products.[N].type
    string    **参数解释**：
    实例类型。
    **取值范围**：
    - single：单机。
    - cluster：集群。
  products.[N].product_id
    string    产品ID。
  products.[N].billing_code
    string    账单计费类型。
  products.[N].ecs_flavor_id
    string    该产品使用的ECS规格。
  products.[N].arch_types.[N]
    array<string>    支持的CPU架构类型
  products.[N].charging_mode.[N]
    array<string>    支持的计费模式类型。
  products.[N].ios.[N].io_spec
    string    **参数解释**：
    存储IO规格。
    **取值范围**：
    - dms.physical.storage.high.v2：高IO云硬盘。
    - dms.physical.storage.ultra.v2：超高IO云硬盘。
    [- dms.physical.storage.general：通用型SSD云硬盘。](tag:hws,hws_hk,ax,dt)
    [- dms.physical.storage.extreme：极速型SSD云硬盘。](tag:hws,hws_hk,ax,dt)
  products.[N].ios.[N].available_zones.[N]
    array<string>    有可用资源的可用区列表
  products.[N].ios.[N].type
    string    **参数解释**：
    IO类型。
    **取值范围**：
    evs
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    资源售罄的可用区列表。
  products.[N].properties.max_broker
    string    Broker的最大个数。
  products.[N].properties.max_storage_per_node
    string    每个节点的最大存储。单位为GB。
  products.[N].properties.min_broker
    string    Broker的最小个数。
  products.[N].properties.min_storage_per_node
    string    每个节点的最小存储。单位为GB。
  products.[N].properties.max_connection_per_broker
    string    最大连接数
  products.[N].properties.step_length
    string    步长
  products.[N].properties.product_alias
    string    product_id的别名。
  products.[N].properties.max_queue_per_broker
    string    最大队列
  products.[N].available_zones.[N]
    array<string>    有可用资源的可用区列表。
  products.[N].unavailable_zones.[N]
    array<string>    资源售罄的可用区列表
  products.[N].support_features.[N].name
    string    特性名称。
  products.[N].support_features.[N].properties.{*}
    string    功能特性的键值对。
  products.[N].qingtian_incompatible
    boolean    是否兼容擎天。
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
      "available_zones": [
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
        "max_broker": "string",
        "max_connection_per_broker": "string",
        "max_queue_per_broker": "string",
        "max_storage_per_node": "string",
        "min_broker": "string",
        "min_storage_per_node": "string",
        "product_alias": "string",
        "step_length": "string"
      },
      "qingtian_incompatible": true,
      "support_features": [
        {
          "name": "string",
          "properties": {
            "{*}": "string"
          }
        }
      ],
      "type": "string",
      "unavailable_zones": [
        "string"
      ]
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
