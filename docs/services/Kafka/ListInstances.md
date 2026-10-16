# ListInstances

查询租户的实例列表，支持按照条件查询。

- 云服务：Kafka（Kafka）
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
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    kafka。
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
    optional    string    query    **参数解释**：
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
    optional    string    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
  --status
    optional    string    query    **参数解释**：
    实例状态，详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListInstances --skeleton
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
    "limit": "value",
    "name": "value",
    "offset": "value",
    "status": "value"
  }
}
```

```bash
hcloud Kafka ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  instances.[N].engine
    string    **参数解释**：
    引擎。
    **取值范围**：
    kafka
  instances.[N].engine_version
    string    **参数解释**：
    Kafka的版本。
    **取值范围**：
    [- 1.1.0](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
    [- 2.3.0](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
    - 2.7
    [- 3.x](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
  instances.[N].description
    string    **参数解释**：
    实例描述。
    **取值范围**：
    不涉及。
  instances.[N].specification
    string    **参数解释**：
    实例规格。
    **取值范围**：
    不涉及。
  instances.[N].storage_space
    integer    **参数解释**：
    消息存储空间，单位：GB。
    **取值范围**：
    [- Kafka实例规格为c6.2u4g.cluster时，存储空间取值范围300GB ~ 300000GB。
    - Kafka实例规格为c6.4u8g.cluster时，存储空间取值范围300GB ~ 600000GB。
    - Kafka实例规格为c6.8u16g.cluster时，存储空间取值范围300GB ~ 1500000GB。
    - Kafka实例规格为c6.12u24g.cluster时，存储空间取值范围300GB ~ 1500000GB。
    - Kafka实例规格为c6.16u32g.cluster时，存储空间取值范围300GB ~ 1500000GB。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,cmcc,sbc,hk_sbc,srg)
    [- Kafka实例规格为kafka.2u4g.cluster.small时，存储空间取值范围300GB~300000GB。](tag:hws,hws_hk,hws_eu,dt,ax)
    [- Kafka实例规格为kafka.2u8g.cluster时，存储空间取值范围300GB~300000GB。](tag:fcs)
    [- Kafka实例规格为kafka.4u16g.cluster时，存储空间取值范围300GB~600000GB。
    - Kafka实例规格为kafka.8u32g.cluster时，存储空间取值范围300GB~1500000GB。
    - Kafka实例规格为kafka.16u64g.cluster时，存储空间取值范围300GB~1500000GB。
    - Kafka实例规格为kafka.32u128g.cluster时，存储空间取值范围300GB~1500000GB。](tag:hcs,fcs)
  instances.[N].partition_num
    string    **参数解释**：
    Kafka实例的分区数量。
    **取值范围**：
    不涉及。
  instances.[N].used_storage_space
    integer    **参数解释**：
    已使用的消息存储空间，单位：GB。
    **取值范围**：
    不涉及。
  instances.[N].dns_enable
    boolean    **参数解释**：
    实例是否开启域名访问功能。
    **取值范围**：
    - true：开启
    - false：未开启
  instances.[N].connect_address
    string    **参数解释**：
    实例连接IP地址。
    **取值范围**：
    不涉及。
  instances.[N].port
    integer    **参数解释**：
    实例连接端口。
    **取值范围**：
    不涉及。
  instances.[N].status
    string    **参数解释**：
    实例的状态。详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)。
    **取值范围**：
    不涉及。
  instances.[N].instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  instances.[N].resource_spec_code
    string    **参数解释**：
    资源规格标识。
    **取值范围**：
    不涉及。
  instances.[N].charging_mode
    integer    **参数解释**：
    付费模式。
    **取值范围**：
    [- 1表示按需计费。
    - 0表示包年/包月计费。](tag:hws,hws_hk,ctc,cmcc,ax,hws_eu)[付费模式，暂未使用。](tag:hws_ocb,ocb)
    [- 1表示按需计费。](tag:dt,g42,tm,hk_g42,hk_tm,hcs,fcs,sbc,hk_sbc)
  instances.[N].vpc_id
    string    **参数解释**：
    VPC ID。
    **取值范围**：
    不涉及。
  instances.[N].vpc_name
    string    **参数解释**：
    VPC的名称。
    **取值范围**：
    不涉及。
  instances.[N].created_at
    string    **参数解释**：
    完成创建时间。
    
    格式为时间戳，指从格林威治时间 1970年01月01日00时00分00秒起至指定时间的偏差总毫秒数。
    **取值范围**：
    不涉及。
  instances.[N].subnet_name
    string    **参数解释**：
    子网名称。
    **取值范围**：
    不涉及。
  instances.[N].subnet_cidr
    string    **参数解释**：
    子网网段。
    **取值范围**：
    不涉及。
  instances.[N].user_id
    string    **参数解释**：
    用户ID。
    **取值范围**：
    不涉及。
  instances.[N].user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  instances.[N].access_user
    string    **参数解释**：
    实例访问用户名。
    **取值范围**：
    不涉及。
  instances.[N].order_id
    string    **参数解释**：
    订单ID，只有在包周期计费时才会有order_id值，其他计费方式order_id值为空。
    **取值范围**：
    不涉及。
  instances.[N].maintain_begin
    string    **参数解释**：
    维护时间窗开始时间，格式为HH:mm:ss。
    **取值范围**：
    不涉及。
  instances.[N].maintain_end
    string    **参数解释**：
    维护时间窗结束时间，格式为HH:mm:ss。
    **取值范围**：
    不涉及。
  instances.[N].enable_publicip
    boolean    **参数解释**：
    实例是否开启公网访问功能。
    **取值范围**：
    - true：开启
    - false：未开启
  instances.[N].management_connect_address
    string    **参数解释**：
    Kafka实例的Kafka Manager连接地址。
    **取值范围**：
    不涉及。
  instances.[N].ssl_enable
    boolean    **参数解释**：
    是否开启安全认证。
    **取值范围**：
    - true：开启
    - false：未开启
  instances.[N].broker_ssl_enable
    boolean    **参数解释**：
    是否开启broker间副本加密传输。
    **取值范围**：
    - true：开启
    - false：未开启
  instances.[N].kafka_security_protocol
    string    **参数解释**：
    Kafka使用的安全协议。
    若实例详情中不存在port_protocols返回参数，则kafka_security_protocol同时代表内网访问、公网访问以及跨VPC访问的安全协议。
    若实例详情中存在port_protocols返回参数，则kafka_security_protocol仅代表跨VPC访问的安全协议。内网访问公网访问的安全协议请参考port_protocols参数。
    **取值范围**：
    - PLAINTEXT：既未采用SSL证书进行加密传输，也不支持账号密码认证。性能更好，安全性较低，建议在生产环境下公网访问不使用此方式。
    - SASL_SSL：采用SSL证书进行加密传输，支持账号密码认证，安全性更高。
    [- SASL_PLAINTEXT：明文传输，支持账号密码认证，性能更好，建议使用SCRAM-SHA-512机制。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax)
  instances.[N].sasl_enabled_mechanisms.[N]
    array<string>    **参数解释**：
    开启SASL后使用的认证机制。
  instances.[N].ssl_two_way_enable
    boolean    **参数解释**：
    是否开启双向认证。[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    - true：开启
    - false：未开启
  instances.[N].cert_replaced
    boolean    **参数解释**：
    是否开启证书替换。[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    - true：开启
    - false：未开启
  instances.[N].public_management_connect_address
    string    **参数解释**：
    公网访问Kafka Manager连接地址。[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    不涉及。
  instances.[N].enterprise_project_id
    string    **参数解释**：
    企业项目ID。
    **取值范围**：
    不涉及。
  instances.[N].is_logical_volume
    boolean    **参数解释**：
    实例扩容时用于区分老实例与新实例。
    **取值范围**：
    - true：新创建的实例，允许磁盘动态扩容不需要重启。
    - false：老实例。
  instances.[N].extend_times
    integer    **参数解释**：
    实例扩容磁盘次数。
    **取值范围**：
    不涉及。
  instances.[N].enable_auto_topic
    boolean    **参数解释**：
    是否开启自动创建Topic。
    **取值范围**：
    - true：开启
    - false：关闭
  instances.[N].type
    string    **参数解释**：
    实例类型。
    **取值范围**：
    - single：单机。
    - cluster：集群。
  instances.[N].product_id
    string    **参数解释**：
    产品标识。
    **取值范围**：
    不涉及。
  instances.[N].security_group_id
    string    **参数解释**：
    安全组ID。
    **取值范围**：
    不涉及。
  instances.[N].security_group_name
    string    **参数解释**：
    安全组名称。
    **取值范围**：
    不涉及。
  instances.[N].subnet_id
    string    **参数解释**：
    子网ID。
    **取值范围**：
    不涉及。
  instances.[N].available_zones.[N]
    array<string>    **参数解释**：
    可用区ID。
    **取值范围**：
    不涉及。
  instances.[N].available_zone_names.[N]
    array<string>    **参数解释**：
    可用区名称。
    **取值范围**：
    不涉及。
  instances.[N].total_storage_space
    integer    **参数解释**：
    总共消息存储空间，单位：GB。
    **取值范围**：
    不涉及。
  instances.[N].public_connect_address
    string    **参数解释**：
    实例公网连接IP地址。当实例开启了公网访问，实例才包含该参数。
    **取值范围**：
    不涉及。
  instances.[N].public_connect_domain_name
    string    **参数解释**：
    实例公网连接域名。当实例开启了公网访问，实例才包含该参数。
    **取值范围**：
    不涉及。
  instances.[N].storage_resource_id
    string    **参数解释**：
    存储资源ID。
    **取值范围**：
    不涉及。
  instances.[N].storage_spec_code
    string    **参数解释**：
    IO规格。
    **取值范围**：
    不涉及。
  instances.[N].service_type
    string    **参数解释**：
    服务类型。
    **取值范围**：
    advanced：服务类型。
  instances.[N].storage_type
    string    **参数解释**：
    存储类型。
    **取值范围**：
    hec：存储类型。
  instances.[N].retention_policy
    string    **参数解释**：
    消息老化策略。
    **取值范围**：
    - time_base：表示自动删除最老消息。
    - produce_reject：表示拒绝消息写入。
  instances.[N].kafka_public_status
    string    **参数解释**：
    Kafka公网开启状态。
    **取值范围**：
    - true：开启公网。
    - closed：关闭公网。
    - false：未使用公网。
    - freezed：公网冻结。
    - actived：公网解冻。
  instances.[N].public_bandwidth
    integer    **参数解释**：
    kafka公网访问带宽。
    **取值范围**：
    不涉及。
  instances.[N].enable_log_collection
    boolean    **参数解释**：
    是否开启消息收集功能。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].new_auth_cert
    boolean    **参数解释**：
    是否开启新证书。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].cross_vpc_info
    string    **参数解释**：
    跨VPC访问信息。
    **取值范围**：
    不涉及。
  instances.[N].public_cross_vpc_info
    string    **参数解释**：
    公网跨VPC访问信息。
    **取值范围**：
    不涉及。
  instances.[N].ipv6_enable
    boolean    **参数解释**：
    是否开启IPv6。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].ipv6_connect_addresses.[N]
    array<string>    **参数解释**：
    IPv6的连接地址。
  instances.[N].connector_enable
    boolean    **参数解释**：
    是否开启转储。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].connector_node_num
    integer    **参数解释**：
    connector节点数量。
    **取值范围**：
    0-16。
  instances.[N].connector_id
    string    **参数解释**：
    转储任务ID。
    **取值范围**：
    不涉及。
  instances.[N].rest_enable
    boolean    **参数解释**：
    是否开启Kafka rest功能。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].rest_connect_address
    string    **参数解释**：
     Kafka rest连接地址。
    **取值范围**：
    不涉及。
  instances.[N].public_boundwidth
    integer    **参数解释**：
    Kafka公网访问带宽。待删除版本。
    **取值范围**：
    不涉及。
  instances.[N].message_query_inst_enable
    boolean    **参数解释**：
    是否开启消息查询功能。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].vpc_client_plain
    boolean    **参数解释**：
    是否开启VPC明文访问。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].support_features
    string    **参数解释**：
    Kafka实例支持的特性功能。
    **取值范围**：
    不涉及。
  instances.[N].trace_enable
    boolean    **参数解释**：
    是否开启消息轨迹功能。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].agent_enable
    boolean    **参数解释**：
    是否开启代理。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].pod_connect_address
    string    **参数解释**：
    租户侧连接地址。
    **取值范围**：
    不涉及。
  instances.[N].disk_encrypted
    boolean    **参数解释**：
    是否开启磁盘加密。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].disk_encrypted_key
    string    **参数解释**：
    磁盘加密key，未开启磁盘加密时为空。
    **取值范围**：
    不涉及。
  instances.[N].kafka_private_connect_address
    string    **参数解释**：
    Kafka实例内网连接地址。
    **取值范围**：
    不涉及。
  instances.[N].kafka_private_connect_domain_name
    string    **参数解释**：
    Kafka实例内网连接域名。
    **取值范围**：
    不涉及。
  instances.[N].ces_version
    string    **参数解释**：
    云监控版本。
    **取值范围**：
    不涉及。
  instances.[N].public_access_enabled
    string    **参数解释**：
    区分实例什么时候开启的公网访问
    **取值范围**：
    - true：已开启公网访问
    - actived：已开启公网访问
    - closed：已关闭公网访问
    - false：已关闭公网访问
  instances.[N].node_num
    integer    **参数解释**：
    节点数。
    **取值范围**：
    [- 1：Kafka单机实例的节点数。](tag:hws,hws_hk,hws_eu,dt,hcs,ax)
    - 3~50：Kafka集群实例的节点数。
  instances.[N].port_protocols.private_plain_enable
    boolean    **参数解释**：
    实例是否支持内网PLAINTEXT访问接入方式。
    **取值范围**：
    - true：实例支持内网PLAINTEXT访问方式接入方式。
    - false：实例不支持内网PLAINTEXT访问接入方式。
  instances.[N].port_protocols.private_plain_address
    string    **参数解释**：
    Kafka内网PLAINTEXT接入方式连接地址。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.private_plain_domain_name
    string    **参数解释**：
    内网明文连接域名。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.private_sasl_ssl_enable
    boolean    **参数解释**：
    实例是否支持内网SASL_SSL访问接入方式。
    **取值范围**：
    - true：实例支持内网SASL_SSL访问方式接入方式。
    - false：实例不支持内网SASL_SSL访问接入方式。
  instances.[N].port_protocols.private_sasl_ssl_address
    string    **参数解释**：
    Kafka内网SASL_SSL接入方式连接地址。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.private_sasl_ssl_domain_name
    string    **参数解释**：
    内网SASL_SSL连接域名。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.private_sasl_plaintext_enable
    boolean    **参数解释**：
    实例是否支持内网SASL_PLAINTEXT访问接入方式。
    **取值范围**：
    - true：实例支持内网SASL_PLAINTEXT访问方式接入方式。
    - false：实例不支持内网SASL_PLAINTEXT访问接入方式。
  instances.[N].port_protocols.private_sasl_plaintext_address
    string    **参数解释**：
    Kafka内网SASL_PLAINTEXT接入方式连接地址。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.private_sasl_plaintext_domain_name
    string    **参数解释**：
    内网SASL_PLAINTEXT连接域名。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.public_plain_enable
    boolean    **参数解释**：
    实例是否支持公网PLAINTEXT访问接入方式。
    **取值范围**：
    - true：实例支持公网PLAINTEXT访问方式接入方式。
    - false：实例不支持公网PLAINTEXT访问接入方式。
  instances.[N].port_protocols.public_plain_address
    string    **参数解释**：
    Kafka公网PLAINTEXT接入方式连接地址。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.public_plain_domain_name
    string    **参数解释**：
    公网明文连接域名。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.public_sasl_ssl_enable
    boolean    **参数解释**：
    实例是否支持公网SASL_SSL访问接入方式。
    **取值范围**：
    - true：实例支持内网SASL_SSL访问方式接入方式。
    - false：实例不支持公网SASL_SSL访问接入方式。
  instances.[N].port_protocols.public_sasl_ssl_address
    string    **参数解释**：
    Kafka公网SASL_SSL接入方式连接地址。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.public_sasl_ssl_domain_name
    string    **参数解释**：
    公网SASL_SSL连接域名。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.public_sasl_plaintext_enable
    boolean    **参数解释**：
    实例是否支持公网SASL_PLAINTEXT访问接入方式。
    **取值范围**：
    - true：实例支持公网SASL_PLAINTEXT访问方式接入方式。
    - false：实例不支持公网SASL_PLAINTEXT访问接入方式。
  instances.[N].port_protocols.public_sasl_plaintext_address
    string    **参数解释**：
    Kafka公网SASL_PLAINTEXT接入方式连接地址。
    **取值范围**：
    不涉及
  instances.[N].port_protocols.public_sasl_plaintext_domain_name
    string    **参数解释**：
    公网SASL_PLAINTEXT连接域名。
    **取值范围**：
    不涉及
  instances.[N].enable_acl
    boolean    **参数解释**：
    是否开启访问控制。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].new_spec_billing_enable
    boolean    **参数解释**：
    是否启用新规格计费。
    **取值范围**：
    - true：开启
    - false：不开启
  instances.[N].broker_num
    integer    **参数解释**：
    节点数量。
    **取值范围**：
    不涉及。
  instances.[N].tags.[N].key
    string    **参数解释**：
    标签键。
    **约束限制**：
    - 不能为空。
    
    - 对于同一个实例，Key值唯一。
    
    - 长度为1~128个字符（中文也可以输入128个字符）。
    
    - 由任意语种字母、数字、空格和字符组成，字符仅支持_ . : = + - @
    
    - 不能以_sys_开头。
    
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
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  instances.[N].dr_enable
    boolean    **参数解释**：
     是否为容灾实例。
    **取值范围**：
    - true：是容灾实例。
    - false：不是容灾实例。
  instance_num
    integer    **参数解释**：
    实例数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_num": 0,
  "instances": [
    {
      "access_user": "string",
      "agent_enable": true,
      "available_zone_names": [
        "string"
      ],
      "available_zones": [
        "string"
      ],
      "broker_num": 0,
      "broker_ssl_enable": true,
      "cert_replaced": true,
      "ces_version": "string",
      "charging_mode": 0,
      "connect_address": "string",
      "connector_enable": true,
      "connector_id": "string",
      "connector_node_num": 0,
      "created_at": "string",
      "cross_vpc_info": "string",
      "description": "string",
      "disk_encrypted": true,
      "disk_encrypted_key": "string",
      "dns_enable": true,
      "dr_enable": true,
      "enable_acl": true,
      "enable_auto_topic": true,
      "enable_log_collection": true,
      "enable_publicip": true,
      "engine": "string",
      "engine_version": "string",
      "enterprise_project_id": "string",
      "extend_times": 0,
      "instance_id": "string",
      "ipv6_connect_addresses": [
        "string"
      ],
      "ipv6_enable": true,
      "is_logical_volume": true,
      "kafka_private_connect_address": "string",
      "kafka_private_connect_domain_name": "string",
      "kafka_public_status": "string",
      "kafka_security_protocol": "string",
      "maintain_begin": "string",
      "maintain_end": "string",
      "management_connect_address": "string",
      "message_query_inst_enable": true,
      "name": "string",
      "new_auth_cert": true,
      "new_spec_billing_enable": true,
      "node_num": 0,
      "order_id": "string",
      "partition_num": "string",
      "pod_connect_address": "string",
      "port": 0,
      "port_protocols": {
        "private_plain_address": "string",
        "private_plain_domain_name": "string",
        "private_plain_enable": true,
        "private_sasl_plaintext_address": "string",
        "private_sasl_plaintext_domain_name": "string",
        "private_sasl_plaintext_enable": true,
        "private_sasl_ssl_address": "string",
        "private_sasl_ssl_domain_name": "string",
        "private_sasl_ssl_enable": true,
        "public_plain_address": "string",
        "public_plain_domain_name": "string",
        "public_plain_enable": true,
        "public_sasl_plaintext_address": "string",
        "public_sasl_plaintext_domain_name": "string",
        "public_sasl_plaintext_enable": true,
        "public_sasl_ssl_address": "string",
        "public_sasl_ssl_domain_name": "string",
        "public_sasl_ssl_enable": true
      },
      "product_id": "string",
      "public_access_enabled": "string",
      "public_bandwidth": 0,
      "public_boundwidth": 0,
      "public_connect_address": "string",
      "public_connect_domain_name": "string",
      "public_cross_vpc_info": "string",
      "public_management_connect_address": "string",
      "resource_spec_code": "string",
      "rest_connect_address": "string",
      "rest_enable": true,
      "retention_policy": "time_base",
      "sasl_enabled_mechanisms": [
        "PLAIN"
      ],
      "security_group_id": "string",
      "security_group_name": "string",
      "service_type": "string",
      "specification": "string",
      "ssl_enable": true,
      "ssl_two_way_enable": true,
      "status": "string",
      "storage_resource_id": "string",
      "storage_space": 0,
      "storage_spec_code": "string",
      "storage_type": "string",
      "subnet_cidr": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "support_features": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "total_storage_space": 0,
      "trace_enable": true,
      "type": "single",
      "used_storage_space": 0,
      "user_id": "string",
      "user_name": "string",
      "vpc_client_plain": true,
      "vpc_id": "string",
      "vpc_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
