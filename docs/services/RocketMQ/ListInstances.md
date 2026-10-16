# ListInstances

查询租户的实例列表，支持按照条件查询。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    query    **参数解释**：
    消息引擎类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ引擎。
    - reliability：RocketMQ引擎别称。
    **默认取值**：
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --exact_match_name
    optional    string    query    **参数解释**：
    是否按照实例名称进行精确匹配查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 'true'：表示按照实例名称进行精确匹配查询。
    - 'false'：表示模糊匹配实例名称查询。
    
    **默认取值**：
    'false'。
  --include_failure
    optional    string    query    **参数解释**：
    是否返回创建失败的实例数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 'true'：返回创建失败的实例数。
    - 'false'：不返回创建失败的实例数。
    
    **默认取值**：
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    当次查询返回的实例最大个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
    **默认取值**：
    10。
  --name
    optional    string    query    **参数解释**：
    实例名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
  --status
    optional    string    query    **参数解释**：
    实例状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    [详细状态说明请参考[实例状态说明](hrm-api-0010.xml)。](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,dt,ax,srg)[详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)。](tag:hcs,fcs,hcs_oemout)
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine": "value",
    "enterprise_project_id": "value",
    "exact_match_name": "value",
    "include_failure": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud RocketMQ ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].name
    string    **参数解释**：
    实例名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].engine
    string    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  instances.[N].status
    string    **参数解释**：
    状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    [详细状态说明请参考[实例状态说明](hrm-api-0010.xml)。](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,dt,ax,srg)[详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)。](tag:hcs,fcs,hcs_oemout)
    **默认取值**：
    不涉及。
  instances.[N].description
    string    **参数解释**：
    消息描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].type
    string    **参数解释**：
    实例类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- single：4.8.0单机。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- cluster：4.8.0集群。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- single.basic：5.x单机基础版。](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,hcs,fcs,hcs_oemout,srg)
    [- cluster.basic：5.x集群基础版。](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,hcs,fcs,hcs_oemout,srg)
    [- cluster.professional：5.x集群专业版。](tag:hws,hws_eu,hws_hk,ctc,srg)
    **默认取值**：
    不涉及。
  instances.[N].specification
    string    **参数解释**：
    实例规格。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].engine_version
    string    **参数解释**：
    实例版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- 4.8.0](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- 5.x](tag:hws,hws_hk,ctc,hws_eu,ocb,tm,sbc,hk_sbc,hk_tm,dt,hcs,fcs,srg,hcs_oemout)
    **默认取值**：
    不涉及。
  instances.[N].instance_id
    string    **参数解释**：
    实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].arch_type
    string    **参数解释**：
    架构类型。
    **取值范围**：
    - X86。
    - ARM。
  instances.[N].charging_mode
    integer    **参数解释**：
    付费模式。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1表示按需计费。](tag:hws_eu,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt)[1表示按需计费，0表示包年/包月计费。](tag:hws,hws_eu,hws_hk,ctc,cmcc,ax) [计费模式，参数暂未使用。](tag:ocb,hws_ocb,hcs,fcs,hcs_oemout,srg)
    **默认取值**：
    不涉及。
  instances.[N].vpc_id
    string    **参数解释**：
    私有云ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].vpc_name
    string    **参数解释**：
    私有云名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].created_at
    string    **参数解释**：
    完成创建时间。
    
    格式为时间戳，指从格林威治时间1970年01月01日00时00分00秒起至指定时间的偏差总毫秒数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].product_id
    string    **参数解释**：
    RocketMQ实例规格。[x86环境后缀为.x86，arm环境为.arm。single表示单机，cluster表示集群。](tag:hcs,fcs,hcs_oemout)
    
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
  instances.[N].security_group_id
    string    **参数解释**：
    安全组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].security_group_name
    string    **参数解释**：
    安全组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].subnet_id
    string    **参数解释**：
    子网ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].subnet_cidr
    string    **参数解释**：
    子网路由。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].available_zone_names.[N]
    array<string>    **参数解释**：
    可用区名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].user_id
    string    **参数解释**：
    用户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].user_name
    string    **参数解释**：
    用户名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].maintain_begin
    string    **参数解释**：
    维护时间窗开始时间，格式为HH:mm:ss。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].maintain_end
    string    **参数解释**：
    维护时间窗结束时间，格式为HH:mm:ss。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].enable_log_collection
    boolean    **参数解释**：
    是否开启消息收集功能。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    不涉及。
  instances.[N].storage_space
    integer    **参数解释**：
    存储空间，单位：GB。
    **约束限制**：
    不涉及。
    **取值范围**：
    不同的实例规格支持不同的存储配置。
    [- RocketMQ 5.x 单机存储取值范围：100-30000。](tag:dt)
    [- RocketMQ 5.x 集群存储取值范围：200-60000。](tag:dt)
    **默认取值**：
    不涉及。
  instances.[N].used_storage_space
    integer    **参数解释**：
    已用消息存储空间，单位：GB。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].enable_publicip
    boolean    **参数解释**：
    是否开启公网。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    不涉及。
  instances.[N].publicip_id
    string    **参数解释**：
    实例绑定的弹性IP地址的ID。
    
    以英文逗号隔开多个弹性IP地址的ID。
    
    如果开启了公网访问功能（即enable_publicip为true），该字段为必选。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].publicip_address
    string    **参数解释**：
    公网IP地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].ssl_enable
    boolean    **参数解释**：
    是否开启SSL。
    **取值范围**：
    - true：开启。
    - false：未开启。
  instances.[N].cross_vpc_info
    string    **参数解释**：
    跨VPC访问信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].storage_resource_id
    string    **参数解释**：
    存储资源ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].storage_spec_code
    string    **参数解释**：
    存储规格代码。
    **约束限制**：
    不涉及。
    **取值范围**：
    - dms.physical.storage.high.v2：高IO类型磁盘
    - dms.physical.storage.ultra.v2：超高IO类型磁盘
    [- dms.physical.storage.general：使用通用型SSD的磁盘类型。](tag:hws,hws_hk,dt,ctc,ax)
    [- dms.physical.storage.extreme：使用极速型SSD的磁盘类型。](tag:hws,hws_hk,dt,ctc,ax)
    **默认取值**：
    不涉及。
  instances.[N].service_type
    string    **参数解释**：
    服务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - advanced：[华为云服务类型。](tag:hws,hws_hk)[服务类型。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,dt,hcs_oemout,ax,srg)
    [- dec：专属云服务类型。](tag:hws,hws_hk)
    **默认取值**：
    不涉及。
  instances.[N].storage_type
    string    **参数解释**：
    存储类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - hec：[华为云存储类型。](tag:hws,hws_hk)[存储类型。](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,dt,hcs_oemout,ax,srg)
    [- dss：专属云存储类型。](tag:hws,hws_hk)
    **默认取值**：
    不涉及。
  instances.[N].extend_times
    integer    **参数解释**：
    扩展时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].ipv6_enable
    boolean    **参数解释**：
    是否开启IPv6。[华为云Stack不支持此参数。](tag:hcs,hcs_oemout)
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：未开启。
    **默认取值**：
    不涉及。
  instances.[N].support_features
    string    **参数解释**：
    实例支持的特性功能。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].disk_encrypted
    boolean    **参数解释**：
    是否开启磁盘加密。
    **取值范围**：
    - true：开启。
    - false：不开启。
  instances.[N].disk_encrypted_key
    string    **参数解释**：
    磁盘加密key，未开启磁盘加密时为空。
    **取值范围**：
    不涉及。
  instances.[N].ces_version
    string    **参数解释**：
    云监控版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].node_num
    integer    **参数解释**：
    节点数。（仅RocketMQ 4.8.0版本会显示此字段）
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].new_spec_billing_enable
    boolean    **参数解释**：
    是否启用新规格计费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：未开启。
    **默认取值**：
    不涉及。
  instances.[N].enable_acl
    boolean    **参数解释**：
    是否开启访问控制列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：未开启。
    **默认取值**：
    不涉及。
  instances.[N].broker_num
    integer    **参数解释**：
    Broker节点数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].dns_enable
    boolean    **参数解释**：
    实例是否开启域名访问功能。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：未开启。
    **默认取值**：
    不涉及。
  instances.[N].namesrv_address
    string    **参数解释**：
    元数据地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].namesrv_domain_name
    string    **参数解释**：
    元数据域名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].broker_address
    string    **参数解释**：
    业务数据地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].ipv6_broker_address
    string    **参数解释**：
    业务数据IPv6的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].public_namesrv_address
    string    **参数解释**：
    公网元数据地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].ipv6_namesrv_address
    string    **参数解释**：
    元数据IPv6的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].public_namesrv_domain_name
    string    **参数解释**：
    公网元数据域名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].public_broker_address
    string    **参数解释**：
    公网业务数据地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].grpc_address
    string    **参数解释**：
    grpc连接地址（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].grpc_domain_name
    string    **参数解释**：
    grpc连接域名（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].public_grpc_address
    string    **参数解释**：
    公网grpc连接地址（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].public_grpc_domain_name
    string    **参数解释**：
    公网grpc连接域名（仅RocketMQ 5.x版本会显示此字段）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].enterprise_project_id
    string    **参数解释**：
    企业项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].tags.[N].key
    string    **参数解释**：
    标签键。
    **约束限制**：
    - 不能为空。
    - 对于同一个实例，Key值唯一。
    - 长度为1~128个字符（中文也可以输入128个字符）。
    - 由任意语种字母、数字、空格和字符组成，字符仅支持_ . : = + - @
    - 首尾字符不能为空格。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].tags.[N].value
    string    **参数解释**：
    标签值。
    **约束限制**：
    - 长度为0~255个字符（中文也可以输入255个字符）。
    - 由任意语种字母、数字、空格和字符组成，字符仅支持_ . : = + - @
    - 首尾字符不能为空格。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].total_storage_space
    integer    **参数解释**：
    总存储空间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].resource_spec_code
    string    **参数解释**：
    资源规格。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].produce_portion
    integer    **参数解释**：
    生产TPS占比。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].consume_portion
    integer    **参数解释**：
    消费TPS占比。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].dr_enable
    boolean    **参数解释**：
    是否为容灾实例。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：容灾实例。
    - false：非容灾实例。
    **默认取值**：
    不涉及。
  instances.[N].quota_address
    string    **参数解释**：
    流控地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].max_msg_process_tps
    integer    **参数解释**：
    最大消息TPS。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].config_ssl_need_restart_process
    boolean    **参数解释**：
    配置SSL是否需要重启。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：需要重启。
    - false：不需要重启。
    **默认取值**：
    不涉及。
  instances.[N].tls_mode
    string    **参数解释**：
    实例使用的安全协议。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].enable_elastic_tps
    boolean    **参数解释**：
    弹性TPS开关状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启弹性TPS。
    - false：不开启弹性TPS。
    **默认取值**：
    不涉及。
  instance_num
    integer    **参数解释**：
    实例数量。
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
  "instance_num": 0,
  "instances": [
    {
      "arch_type": "string",
      "available_zone_names": [
        "string"
      ],
      "available_zones": [
        "string"
      ],
      "broker_address": "string",
      "broker_num": 0,
      "ces_version": "string",
      "charging_mode": 0,
      "config_ssl_need_restart_process": true,
      "consume_portion": 0,
      "created_at": "string",
      "cross_vpc_info": "string",
      "description": "string",
      "disk_encrypted": true,
      "disk_encrypted_key": "string",
      "dns_enable": true,
      "dr_enable": true,
      "enable_acl": true,
      "enable_elastic_tps": true,
      "enable_log_collection": true,
      "enable_publicip": true,
      "engine": "string",
      "engine_version": "string",
      "enterprise_project_id": "string",
      "extend_times": 0,
      "grpc_address": "string",
      "grpc_domain_name": "string",
      "instance_id": "string",
      "ipv6_broker_address": "string",
      "ipv6_enable": true,
      "ipv6_namesrv_address": "string",
      "maintain_begin": "string",
      "maintain_end": "string",
      "max_msg_process_tps": 0,
      "name": "string",
      "namesrv_address": "string",
      "namesrv_domain_name": "string",
      "new_spec_billing_enable": true,
      "node_num": 0,
      "produce_portion": 0,
      "product_id": "string",
      "public_broker_address": "string",
      "public_grpc_address": "string",
      "public_grpc_domain_name": "string",
      "public_namesrv_address": "string",
      "public_namesrv_domain_name": "string",
      "publicip_address": "string",
      "publicip_id": "string",
      "quota_address": "string",
      "resource_spec_code": "string",
      "security_group_id": "string",
      "security_group_name": "string",
      "service_type": "string",
      "specification": "string",
      "ssl_enable": true,
      "status": "string",
      "storage_resource_id": "string",
      "storage_space": 0,
      "storage_spec_code": "string",
      "storage_type": "string",
      "subnet_cidr": "string",
      "subnet_id": "string",
      "support_features": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tls_mode": "string",
      "total_storage_space": 0,
      "type": "string",
      "used_storage_space": 0,
      "user_id": "string",
      "user_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
