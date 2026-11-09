# CreateInstanceByEngine

创建实例。

[该接口支持创建按需和包周期两种计费方式的实例。](tag:hws,hws_eu,hws_hk,ctc)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    消息引擎。
  --available_zones.[N]
    required    array<string>    body    可用区ID。
  --broker_num
    required    integer    body    **参数解释**：
    代理个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    [- Kafka实例规格为kafka.2u4g.cluster.small时，代理数取值范围3-30。](tag:hws,hws_hk,hws_eu,dt,ax)
    - Kafka实例规格为kafka.2u4g.cluster时，代理数取值范围3-30。
    - Kafka实例规格为kafka.4u8g.cluster时，代理数取值范围3-30。
    - Kafka实例规格为kafka.8u16g.cluster时，代理数取值范围3-50。
    - Kafka实例规格为kafka.12u24g.cluster时，代理数取值范围3-50。
    - Kafka实例规格为kafka.16u32g.cluster时，代理数取值范围3-50。
    **默认取值**：
    不涉及。
  --engine
    required    string    body    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及
    **取值范围**：
    kafka
    **默认取值**：
    不涉及。
  --engine_version
    required    string    body    **参数解释**：
    消息引擎的版本。
    **约束限制**：
    不涉及
    **取值范围**：
    [- 1.1.0](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
    [- 2.3.0](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
    - 2.7
    [- 3.x](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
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
    产品ID。产品ID可以从[查询产品规格列表](ListEngineProducts.xml)获取。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --security_group_id
    required    string    body    **参数解释**：
    指定实例所属的安全组。获取方法如下：参考[[《虚拟私有云 API参考》](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[《虚拟私有云 API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询安全组列表”接口，从响应体中获取安全组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --storage_space
    required    integer    body    **参数解释**：
    消息存储空间，单位GB。
    **约束限制**：
    磁盘容量仅支持设置为100的整数倍。
    **取值范围**：
    [- Kafka实例规格为c6.2u4g.cluster时，存储空间取值范围300GB ~ 300000GB。
    - Kafka实例规格为c6.4u8g.cluster时，存储空间取值范围300GB ~ 600000GB。
    - Kafka实例规格为c6.8u16g.cluster时，存储空间取值范围300GB ~ 1500000GB。
    - Kafka实例规格为c6.12u24g.cluster时，存储空间取值范围300GB ~ 1500000GB。
    - Kafka实例规格为c6.16u32g.cluster时，存储空间取值范围300GB ~ 1500000GB。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,cmcc,sbc,hk_sbc,srg)
    [- Kafka实例规格为s6.2u4g.cluster.small时，存储空间取值范围300GB~300000GB。](tag:hws,hws_hk,hws_eu,dt,ax)
    [- Kafka实例规格为kafka.2u8g.cluster时，存储空间取值范围300GB~300000GB。](tag:fcs)
    [- Kafka实例规格为kafka.4u16g.cluster时，存储空间取值范围300GB~600000GB。
    - Kafka实例规格为kafka.8u32g.cluster时，存储空间取值范围300GB~1500000GB。
    - Kafka实例规格为kafka.16u64g.cluster时，存储空间取值范围300GB~1500000GB。
    - Kafka实例规格为kafka.32u128g.cluster时，存储空间取值范围300GB~1500000GB。](tag:hcs,fcs)
    **默认取值**：
    不涉及。
  --storage_spec_code
    required    string    body    **参数解释**：
    云硬盘类型。[如何选择磁盘类型请参考[[《云硬盘 产品介绍》](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0014580744.html)](tag:hws)[[《云硬盘 产品介绍》](https://support.huaweicloud.com/intl/zh-cn/productdesc-evs/zh-cn_topic_0014580744.html)](tag:hws_hk)[[《云硬盘 产品介绍》](https://support.huaweicloud.com/eu/productdesc-evs/en-us_topic_0014580744.html)](tag:hws_eu)[《云硬盘 产品介绍》](tag:cmcc)[《云硬盘 用户指南》](tag:dt,g42,hk_g42,ctc,tm,hk_tm,sbc,ocb,hws_ocb,ax,hk_sbc,srg)的“磁盘类型及性能介绍”。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,cmcc,sbc,hk_sbc,srg)
    **约束限制**：
    不涉及。
    **取值范围**：
    - dms.physical.storage.high.v2：高IO云硬盘。
    - dms.physical.storage.ultra.v2：超高IO云硬盘。
    [- dms.physical.storage.general：通用型SSD云硬盘。](tag:hws,hws_hk,dt,ax)
    [- dms.physical.storage.extreme：极速型SSD云硬盘。](tag:hws,hws_hk,dt,ax)
    **默认取值**：
    不涉及。
  --subnet_id
    required    string    body    **参数解释**：
    子网信息。获取方法如下：参考[[《虚拟私有云 API参考》](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/eu/api-vpc/vpc_subnet01_0003.html)](tag:hws_eu)[《虚拟私有云 API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询子网列表”接口，从响应体中获取子网ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --vpc_id
    required    string    body    **参数解释**：
     虚拟私有云ID。获取方法如下：参考[[《虚拟私有云 API参考》](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)](tag:hws)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_apiv3_0003.html)](tag:hws_hk)[[《虚拟私有云 API参考》](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0003.html)](tag:hws_eu)[《虚拟私有云 API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询VPC列表”接口，从响应体中获取VPC ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --access_user
    optional    string    body    **参数解释**：
     认证用户名。
    **约束限制**：
    只能由英文字母开头且由英文字母、数字、中划线、下划线组成，长度为4~64的字符。当ssl_enable为true时，该参数必选，ssl_enable为false时，该参数无效。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --arch_type
    optional    string    body    **参数解释**：
    CPU架构。
    **约束限制**：
    不涉及。
    **取值范围**：
    - X86
    [- ARM](tag:hcs,fcs,ctc)
    **默认取值**：
    不涉及。
  --bss_param.charging_mode
    optional    string    body    **参数解释**：
    计费模式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - prePaid：预付费，即包年包月。
    - postPaid：后付费，即按需付费。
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
    false
  --bss_param.is_auto_renew
    optional    boolean    body    **参数解释**：
    是否自动续订。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：自动续订。
    - false：不自动续订。
    **默认取值**：
    false
  --bss_param.order_id
    optional    string    body    **参数解释**：
    可以用于指定创建的包周期实例的订单号，该订单号从cbc获取。
    
    如果不传则自动创建一个订单号。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    false
  --bss_param.period_num
    optional    integer    body    **参数解释**：
    订购周期数。
    **约束限制**：
    chargingMode为prePaid时生效且为必选值。
    **取值范围**：
    - periodType=month（周期类型为月）时，取值为[1，9]。
    - periodType=year（周期类型为年）时，取值为[1，3]。
    **默认取值**：
    不涉及。
  --bss_param.period_type
    optional    string    body    **参数解释**：
    订购周期类型。
    **约束限制**：
    chargingMode为prePaid时生效且为必选值。
    **取值范围**：
    - month：月。
    - year：年。
    **默认取值**：
    不涉及。
  --connector_enable
    optional    boolean    body    **参数解释**：
    是否开启Smart Connect功能。Smart Connect用于Kafka实例和其他云服务之间的数据同步，或者两个Kafka实例之间的数据同步，实现数据的备份或迁移。
    **约束限制**：
    [不涉及。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    false。
  --description
    optional    string    body    **参数解释**：
    实例的描述信息。
    **约束限制**：
    长度不超过1024的字符串。[且字符串不能包含">"与"<"，字符串首字符不能为"=","+","-","@"的全角和半角字符。](tag:hcs,fcs)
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
  --enable_auto_topic
    optional    boolean    body    **参数解释**：
    是否开启kafka自动创建Topic功能。当您选择开启，向一个未创建的Topic生产或消费消息时，系统会自动创建此Topic。
    **约束限制**：
    [不涉及。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    false。
  --enable_publicip
    optional    boolean    body    **参数解释**：
    是否开启公网访问功能。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    false。
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID。
    **约束限制**：
    若为企业项目账号，该参数必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --ipv6_enable
    optional    boolean    body    **参数解释**：
    是否开启IPv6。
    **约束限制**：
    仅在虚拟私有云支持IPv6时生效。[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    - true：开启。
    - false：不开启。
    **默认取值**：
    false。
  --kafka_security_protocol
    optional    string    body    **参数解释**：
    开启SASL后使用的安全协议。
    **约束限制**：
    若该字段值为空，默认开启SASL_SSL认证机制。实例创建后，此参数不支持动态修改。
    若创建实例时，使用了port_protocol参数，则Kafka的内网访问安全协议以及公网访问安全协议会使用port_protocol中的值，则此参数无效。
    **取值范围**：
    - SASL_SSL：使用SSL证书加密传输，支持账号密码认证，安全性更高。
    [- SASL_PLAINTEXT：通过明文传输，支持账号密码认证，性能更好。](tag:cmcc,ctc,dt,fcs,g42,hk_g42,sbc,hk_sbc,hws,hws_hk,hws_eu,ax,tm,hk_tm,srg)
    **默认取值**：
    不涉及。
  --maintain_begin
    optional    string    body    **参数解释**：
    维护时间窗开始时间。
    **约束限制**：
    格式为HH:mm。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --maintain_end
    optional    string    body    **参数解释**：
    维护时间窗结束时间。
    **约束限制**：
    格式为HH:mm。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --password
    optional    string    body    **参数解释**：
    实例的认证密码。
    **约束限制**：
    - 当ssl_enable为true时，该参数必选，ssl_enable为false时，该参数无效。
    - 输入长度为8到32位的字符串。
    - 必须包含如下四种字符中的三种组合：
      - 小写字母。
      - 大写字母。
      - 数字。
      - 特殊字符包括（`~!@#$%^&*()-_=+\|[{}]:'",<.>/?）和空格，并且不能以-开头。
      
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --port_protocol.private_plain_enable
    optional    boolean    body    **参数解释**：
    是否开启内网明文访问连接方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启内网明文访问连接方式，连接地址：ip:9092，访问协议PLAINTEXT。
    - false：关闭内网明文访问。
    **默认取值**：
    false。
  --port_protocol.private_sasl_plaintext_enable
    optional    boolean    body    **参数解释**：
    是否开启安全协议为SASL_PLAINTEXT的内网密文接入方式。
    **约束限制**：
    [private_sasl_plaintext_enable和private_sasl_ssl_enable不能同时为true。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
    **取值范围**：
    - true：开启安全协议为SASL_PLAINTEXT的内网密文接入方式，连接地址：ip:9093，访问协议SASL_PLAINTEXT。    
    - false：关闭安全协议为SASL_PLAINTEXT的内网密文接入方式。
    **默认取值**：
    false。
  --port_protocol.private_sasl_ssl_enable
    optional    boolean    body    **参数解释**：
    是否开启安全协议为SASL_SSL的内网密文接入方式。
    **约束限制**：
    [private_sasl_ssl_enable和private_sasl_plaintext_enable不能同时为true。](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[不涉及。](tag:hcs,ocb,hws_ocb)
    **取值范围**：
    - true：开启安全协议为SASL_SSL的内网密文接入方式。         
    - false：关闭安全协议为SASL_SSL的内网接入方式。
    **默认取值**：
    false。
  --port_protocol.public_plain_enable
    optional    boolean    body    **参数解释**：
    是否开启公网明文访问连接方式。
    **约束限制**：
    开启公网明文接入前，需要先开启公网访问功能。
    **取值范围**：
    - true：开启公网明文访问连接方式，连接地址：ip:9094，访问协议PLAINTEXT。    
    - false：关闭公网明文接入方式。
    **默认取值**：
    false。
  --port_protocol.public_sasl_plaintext_enable
    optional    boolean    body    **参数解释**：
    是否开启安全协议为SASL_PLAINTEXT的公网密文接入方式。
    **约束限制**：
    [public_sasl_plaintext_enable和public_sasl_ssl_enable不能同时为true。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[华为云Stack不支持此参数。](tag:hcs)
    为true时，需要实例开启公网。
    **取值范围**：
    - true：开启安全协议为SASL_PLAINTEXT的公网密文接入方式，连接地址：ip:9095，访问协议：SASL_PLAINTEXT。          
    - false：关闭安全协议为SASL_PLAINTEXT的公网密文接入方式。
    **默认取值**：
    false。
  --port_protocol.public_sasl_ssl_enable
    optional    boolean    body    **参数解释**：
    是否开启安全协议为SASL_SSL的公网密文接入。
    **约束限制**：
    [public_sasl_ssl_enable和public_sasl_plaintext_enable不能同时为true。](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[不涉及。](tag:hcs)
    为true时，需要实例开启公网。
    **取值范围**：
    - true：开启安全协议为SASL_SSL的公网密文接入方式，连接地址：ip:9095，访问协议：SASL_SSL。
    - false：关闭安全协议为SASL_SSL的公网密文接入方式。
    **默认取值**：
    false。
  --publicip_id
    optional    string    body    **参数解释**：
    实例绑定的弹性IP地址的ID。[获取方法：参考[[《弹性公网IP API参考》](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[《弹性公网IP API参考》](https://support.huaweicloud.com/intl/zh-cn/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[《弹性公网IP API参考》](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[《弹性公网IP API参考》](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs)，调用“查询弹性公网IP列表”接口，从响应体中获取弹性公网IP的ID。](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    **约束限制**：
    以英文逗号隔开多个弹性IP地址的ID。
    
    如果开启了公网访问功能（即enable_publicip为true），该字段为必选。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --retention_policy
    optional    string    body    **参数解释**：
    磁盘的容量到达容量阈值后，对于消息的处理策略。
    **约束限制**：
    不涉及。
    **取值范围**：
    - produce_reject：表示拒绝消息写入。
    - time_base：表示自动删除最老消息。
    **默认取值**：
    不涉及。
  --sasl_enabled_mechanisms.[N]
    optional    array<string>    body    **参数解释**：
    开启SASL后使用的认证机制。
    **约束限制**：
    如果开启了SASL认证功能（即ssl_enable=true），该字段为必选。若该字段值为空，默认开启PLAIN认证机制。
  --ssl_enable
    optional    boolean    body    **参数解释**：
    是否开启SASL加密访问。
    
    [实例创建后将不支持动态开启和关闭。](tag:ocb,hws_ocb,hcs)
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启SASL加密访问。
    - false：关闭SASL加密访问。
    **默认取值**：
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：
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
  --tags.[N].value
    optional    string    body    **参数解释**：
    标签值。
    **约束限制**：
    - 长度为0~255个字符（中文也可以输入255个字符）。
    
    - 由任意语种字母、数字、空格和字符组成，字符仅支持_ . : = + - @
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --tenant_ips.[N]
    optional    array<string>    body    内网IP地址。
  --vpc_client_plain
    optional    boolean    body    **参数解释**：
    VPC内网明文访问。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Kafka CreateInstanceByEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateInstanceByEngine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_user": "string",
    "arch_type": "string",
    "available_zones": [
      {}
    ],
    "broker_num": 0,
    "bss_param": {
      "charging_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "order_id": "string",
      "period_num": 0,
      "period_type": "month"
    },
    "connector_enable": true,
    "description": "string",
    "disk_encrypted_enable": true,
    "disk_encrypted_key": "string",
    "enable_auto_topic": true,
    "enable_publicip": true,
    "engine": "kafka",
    "engine_version": "string",
    "enterprise_project_id": "string",
    "ipv6_enable": true,
    "kafka_security_protocol": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "name": "string",
    "password": "string",
    "port_protocol": {
      "private_plain_enable": true,
      "private_sasl_plaintext_enable": true,
      "private_sasl_ssl_enable": true,
      "public_plain_enable": true,
      "public_sasl_plaintext_enable": true,
      "public_sasl_ssl_enable": true
    },
    "product_id": "string",
    "publicip_id": "string",
    "retention_policy": "time_base",
    "sasl_enabled_mechanisms": [
      {}
    ],
    "security_group_id": "string",
    "ssl_enable": true,
    "storage_space": 0,
    "storage_spec_code": "dms.physical.storage.high.v2",
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tenant_ips": [
      {}
    ],
    "vpc_client_plain": true,
    "vpc_id": "string"
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Kafka CreateInstanceByEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及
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
