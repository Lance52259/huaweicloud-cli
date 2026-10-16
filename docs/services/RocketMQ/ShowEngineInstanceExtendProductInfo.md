# ShowEngineInstanceExtendProductInfo

查询实例的扩容规格列表。

- 云服务：RocketMQ（RocketMQ）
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
    required    string    path    **参数解释**：
    消息引擎的类型。支持的类型为rocketmq。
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
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询，offset大于等于0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0。
  --type
    optional    string    query    **参数解释**：
    产品的类型。 advanced：专享版。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ShowEngineInstanceExtendProductInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ShowEngineInstanceExtendProductInfo --skeleton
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
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud RocketMQ ShowEngineInstanceExtendProductInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    **参数解释**：
    总数。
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
  engine
    string    **参数解释**：
    消息引擎类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  versions.[N]
    array<string>    **参数解释**：
    消息引擎支持的版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].type
    string    **参数解释**：
    实例类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- single：4.8.0单机。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- cluster：4.8.0集群。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- single.basic：5.x单机基础版。](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- cluster.basic：5.x集群基础版。](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- cluster.professional：5.x集群专业版。](tag:hws,hws_eu,hws_hk,ctc,srg)
    **默认取值**：
    不涉及。
  products.[N].product_id
    string    **参数解释**：
    RocketMQ实例规格。 [x86环境后缀为.x86，arm环境为.arm。single表示单机，cluster表示集群。](tag:hcs,fcs,hcs_oemout)
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    [当“type”为“single.basic”选择单机规格；当“type”为“cluster.basic”选择集群规格。](tag:dt)
    [- c6.2u8g.cluster.x86或c6.2u8g.cluster.arm：单个代理最大分区数50，单个代理最大消费组数100](tag:fcs)
    [- c6.4u8g.cluster.small：单个代理最大Topic数2000，单个代理最大消费组数2000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- c6.4u8g.cluster：单个代理最大Topic数4000，单个代理最大消费组数4000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- c6.4u16g.cluster.x86或c6.4u16g.cluster.arm：单个代理最大分区数100，单个代理最大消费组数200](tag:hcs,hcs_oemout)
    [- c6.8u16g.cluster：单个代理最大Topic数8000，单个代理最大消费组数8000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- c6.8u32g.cluster.x86或c6.8u32g.cluster.arm：单个代理最大Topic数200，单个代理最大消费组数400](tag:hcs,fcs,hcs_oemout)
    [- c6.12u24g.cluster：单个代理最大Topic数12000，单个代理最大消费组数12000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- c6.16u64g.cluster.x86或c6.16u64g.cluster.arm：单个代理最大Topic数300，单个代理最大消费组数600](tag:hcs,fcs,hcs_oemout)
    [- c6.16u32g.cluster：单个代理最大Topic数16000，单个代理最大消费组数16000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- c6.32u128g.cluster.x86或c6.32u128g.cluster.arm：单个代理最大Topic数400，单个代理最大消费组数800](tag:hcs,fcs,hcs_oemout)
    [- rocketmq.b1.large.1：RocketMQ 5.x 基础版单机规格，实例TPS 500](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- rocketmq.b2.large.4：RocketMQ 5.x 基础版集群规格，实例TPS 2000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- rocketmq.b2.large.8：RocketMQ 5.x 基础版集群规格，实例TPS 4000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- rocketmq.b2.large.12：RocketMQ 5.x 基础版集群规格，实例TPS 6000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- rocketmq.p1.large.1：RocketMQ 5.x 专业版单机规格，实例TPS 500](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.8：RocketMQ 5.x 专业版集群规格，实例TPS 4000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.12：RocketMQ 5.x 专业版集群规格，实例TPS 6000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.20：RocketMQ 5.x 专业版集群规格，实例TPS 10000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.40：RocketMQ 5.x 专业版集群规格，实例TPS 20000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.100：RocketMQ 5.x 专业版集群规格，实例TPS 50000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.150：RocketMQ 5.x 专业版集群规格，实例TPS 75000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.200：RocketMQ 5.x 专业版集群规格，实例TPS 100000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- rocketmq.p2.large.300：RocketMQ 5.x 专业版集群规格，实例TPS 150000](tag:hws,hws_eu,hws_hk,ctc,srg)
    
    **默认取值**：
    不涉及。
  products.[N].ecs_flavor_id
    string    **参数解释**：
    ECS的Flavor ID。[可参考ECS服务实例规格中的规格清单，DMS服务可适配，取通用计算增强型C6系列及上，RocketMQ 5.x CPU/内存配比为1:4。](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].billing_code
    string    **参数解释**：
    账单计费类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- dms.platinum.c6：华为云账单计费类型。](tag:hws,hws_hk)[账单计费类型。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,hcs_oemout,ax,srg)
    [- dms.rocketmq.basic.single.tps：RocketMQ 5.x基础版单机计费类型。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    [- dms.rocketmq.basic.cluster.tps：RocketMQ 5.x基础版集群计费类型。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    [- dms.rocketmq.pro.single.tps：RocketMQ 5.x专业版单机计费类型。](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- dms.rocketmq.pro.cluster.tps：RocketMQ 5.x专业版集群计费类型。](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- dms.platinum.c6.dec：专属云账单计费类型。](tag:hws,hws_hk)
    **默认取值**：
    不涉及。
  products.[N].arch_types.[N]
    array<string>    **参数解释**：
    架构类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - X86：复杂指令集计算。
    - ARM：精简指令集计算。
    **默认取值**：
    不涉及。
  products.[N].charging_mode.[N]
    array<string>    **参数解释**：
    计费模式类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - monthly：包周期。
    - hourly：按需计费。
    **默认取值**：
    不涉及。
  products.[N].ios.[N].io_spec
    string    **参数解释**：
    存储IO规格。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].ios.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用分区列表。[RocketMQ 5.X基础版部署架构为单机时，请选择1个可用区，为集群时可选择1个或2个可用区。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].ios.[N].type
    string    **参数解释**：
    IO类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - evs：[华为云磁盘类型。](tag:hws,hws_hk)[磁盘类型。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,dt,hcs_oemout,ax,srg)
    [- dss：专属云磁盘类型。](tag:hws,hws_hk)
    **默认取值**：
    不涉及。
  products.[N].ios.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    不可用分区列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_broker
    string    **参数解释**：
    Broker的最大个数（仅RocketMQ 4.8.0版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_topic_per_broker
    string    **参数解释**：
    每个节点最多能创建的Topic个数（仅RocketMQ 4.8.0版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_consumer_per_broker
    string    **参数解释**：
    每个节点的最大消费者数（仅RocketMQ 4.8.0版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.min_broker
    string    **参数解释**：
    Broker的最小个数（仅RocketMQ 4.8.0版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.engine_versions
    string    **参数解释**：
    消息引擎版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- 4.8.0](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- 5.x](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    **默认取值**：
    不涉及。
  products.[N].properties.max_storage_per_node
    string    **参数解释**：
    每个节点的最大存储。单位为GB 
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.min_storage_per_node
    string    **参数解释**：
    每个节点的最小存储。单位为GB。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.product_alias
    string    **参数解释**：
    product_id的别名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.feature
    string    **参数解释**：
    该规格对应特性开关。（仅RocketMQ 5.x版本会显示此字段）
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_topic
    string    **参数解释**：
    实例Topic的最大数（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.broker_num
    string    **参数解释**：
    broker数量（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.core
    string    **参数解释**：
    整个实例的计费核数（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_consumer
    string    **参数解释**：
    实例消费者的最大数（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.rcu
    string    **参数解释**：
    流量单元，rcu * max_tpc_per_rcu = 规格最大TPS（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_storage
    string    **参数解释**：
    最大存储空间（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.min_storage
    string    **参数解释**：
    最小存储空间（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.max_tps_per_rcu
    string    **参数解释**：
    单个rcu最大TPS（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].properties.elastic_tps
    string    **参数解释**：
    弹性TPS（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用分区列表。[RocketMQ 5.X基础版部署架构为单机时，请选择1个可用区，为集群时可选择1个或2个可用区。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].unavailable_zones.[N]
    array<string>    **参数解释**：
    不可用区列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].support_features.[N].name
    string    **参数解释**：
    特性名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].support_features.[N].properties.{*}
    string    **参数解释**：
    功能特性的键值对。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  products.[N].qingtian_incompatible
    boolean    **参数解释**：
    是否为擎天实例。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是擎天实例。
    - false：不是擎天实例。
    **默认取值**：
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
        "broker_num": "string",
        "core": "string",
        "elastic_tps": "string",
        "engine_versions": "string",
        "feature": "string",
        "max_broker": "string",
        "max_consumer": "string",
        "max_consumer_per_broker": "string",
        "max_storage": "string",
        "max_storage_per_node": "string",
        "max_topic": "string",
        "max_topic_per_broker": "string",
        "max_tps_per_rcu": "string",
        "min_broker": "string",
        "min_storage": "string",
        "min_storage_per_node": "string",
        "product_alias": "string",
        "rcu": "string"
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
