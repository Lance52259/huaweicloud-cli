# CreateInstanceByEngine

创建实例[，该接口支持创建按需和包周期两种计费方式的实例](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,cmcc,ax)。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  --available_zones.[N]
    required    array<string>    body    **参数解释**：
    可用区ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --broker_num
    required    integer    body    **参数解释**：
    代理个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --engine
    required    string    body    **参数解释**：
    消息引擎类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  --engine_version
    required    string    body    **参数解释**：
    消息引擎的版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- 4.8.0](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- 5.x](tag:hws,hws_eu,hws_hk,ctc,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    实例名称。
    **约束限制**：
    由英文字符开头，只能由英文字母、数字、中划线、下划线组成，长度为4~64的字符。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --product_id
    required    string    body    **参数解释**：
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
  --security_group_id
    required    string    body    **参数解释**：
    指定实例所属的安全组。获取方法如下：参考《虚拟私有云 API参考》，调用“查询安全组列表”接口，从响应体中获取安全组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --storage_space
    required    integer    body    **参数解释**：
    存储空间，单位：GB。
    **取值范围**：
    不同的实例规格支持不同的存储配置。
    [- RocketMQ 5.x 单机存储取值范围：100-30000。](tag:dt)
    [- RocketMQ 5.x 集群存储取值范围：200-60000。](tag:dt)
  --storage_spec_code
    required    string    body    **参数解释**：
    存储IO规格。
    **约束限制**：
    不涉及。
    **取值范围**：
    - dms.physical.storage.high.v2：高IO类型磁盘
    - dms.physical.storage.ultra.v2：超高IO类型磁盘
    [- dms.physical.storage.general：使用通用型SSD的磁盘类型。](tag:hws,hws_hk,dt,ctc,ax)
    [- dms.physical.storage.extreme：使用极速型SSD的磁盘类型。](tag:hws,hws_hk,dt,ctc,ax)
    **默认取值**：
    不涉及。
  --subnet_id
    required    string    body    **参数解释**：
    子网信息。获取方法如下：参考《虚拟私有云 API参考》，调用“查询子网列表”接口，从响应体中获取子网ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --vpc_id
    required    string    body    **参数解释**：
    虚拟私有云ID。获取方法如下：参考《虚拟私有云 API参考》，调用“查询VPC列表”接口，从响应体中获取VPC ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --arch_type
    optional    string    body    **参数解释**：
    架构类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - X86：复杂指令集计算。
    - ARM：精简指令集计算。
    **默认取值**：
    不涉及。
  --bss_param.charging_mode
    optional    string    body    **参数解释**：
    计费模式。功能说明：付费方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - prePaid：预付费，即包年包月；
    - postPaid：后付费，即按需付费；
    **默认取值**：
    postPaid。
  --bss_param.is_auto_pay
    optional    boolean    body    **参数解释**：
    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是（自动支付）
    - false：否（需要客户手动支付）
    **默认取值**：
    不涉及。
  --bss_param.is_auto_renew
    optional    boolean    body    **参数解释**：
    是否自动续订。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：自动续订。
    - false：不自动续订。
    **默认取值**：
    false。
  --bss_param.order_id
    optional    string    body    **参数解释**：
    可以用于指定创建的包周期实例的订单号，该订单号从cbc获取。如果不传则自动创建一个订单号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --bss_param.period_num
    optional    integer    body    **参数解释**：
    订购周期数。
    **约束限制**：
    chargingMode为prePaid时生效且为必选值。
    **取值范围**：
    - periodType=month（周期类型为月）时，取值为[1，9]；
    - periodType=year（周期类型为年）时，取值为[1，3]；
    **默认取值**：
    不涉及。
  --bss_param.period_type
    optional    string    body    **参数解释**：
    订购周期类型。
    **约束限制**：
    chargingMode为prePaid时生效且为必选值。
    **取值范围**：
    - month：月
    - year：年
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    实例的描述信息。
    **约束限制**：
    长度不超过1024的字符串。[且字符串不能包含">"与"<"，字符串首字符不能为"=","+","-","@"的全角和半角字符。](tag:hcs)
    
    \与"在json报文中属于特殊字符，如果参数值中需要显示\或者"字符，请在字符前增加转义字符\，比如\\\\或者\\"。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --disk_encrypted_enable
    optional    boolean    body    **参数解释**：
    是否开启磁盘加密。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    false。
  --disk_encrypted_key
    optional    string    body    **参数解释**：
    磁盘加密key，未开启磁盘加密时为空。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --enable_acl
    optional    boolean    body    **参数解释**：
    是否开启访问控制列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --enable_publicip
    optional    boolean    body    **参数解释**：
    是否开启公网访问功能。默认不开启公网。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启
    - false：不开启
    **默认取值**：
    false。
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID。若为企业项目账号，该参数必填。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --ipv6_broker_address
    optional    string    body    **参数解释**：
    业务数据IPv6的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --ipv6_enable
    optional    boolean    body    **参数解释**：
    是否支持IPv6。[华为云Stack不支持此参数。](tag:hcs,hcs_oemout)
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：支持
    - false：不支持
    **默认取值**：
    false。
  --ipv6_namesrv_address
    optional    string    body    **参数解释**：
    元数据IPv6的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --proxy_enable
    optional    boolean    body    **参数解释**：
    是否开启Proxy功能。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：支持
    - false：不支持
    **默认取值**：
    false。
  --publicip_id
    optional    string    body    **参数解释**：
    实例绑定的弹性IP地址的ID。
    **约束限制**：
    以英文逗号隔开多个弹性IP地址的ID。
    
    如果开启了公网访问功能（即enable_publicip为true），该字段为必选。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --ssl_enable
    optional    boolean    body    **参数解释**：
    是否打开SSL加密访问。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：打开SSL加密访问。
    - false：不打开SSL加密访问。
    **默认取值**：
    false。
  --tls_mode
    optional    string    body    **参数解释**：
    实例使用的安全协议。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ CreateInstanceByEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ CreateInstanceByEngine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arch_type": "value",
    "available_zones": [
      {}
    ],
    "broker_num": 1,
    "bss_param": {
      "charging_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "order_id": "value",
      "period_num": 1,
      "period_type": "value"
    },
    "description": "value",
    "disk_encrypted_enable": true,
    "disk_encrypted_key": "value",
    "enable_acl": true,
    "enable_publicip": true,
    "engine": "value",
    "engine_version": "value",
    "enterprise_project_id": "value",
    "ipv6_broker_address": "value",
    "ipv6_enable": true,
    "ipv6_namesrv_address": "value",
    "name": "value",
    "product_id": "value",
    "proxy_enable": true,
    "publicip_id": "value",
    "security_group_id": "value",
    "ssl_enable": true,
    "storage_space": 1,
    "storage_spec_code": "value",
    "subnet_id": "value",
    "tls_mode": "value",
    "vpc_id": "value"
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ CreateInstanceByEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**：
    实例ID。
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
  "instance_id": "8959ab1c-7n1a-yyb1-a05t-93dfc361b32d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
