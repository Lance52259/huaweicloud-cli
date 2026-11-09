# BatchCreateJobs

根据请求参数不同，可以批量创建实时迁移、实时同步、实时灾备任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-creation`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --jobs.[N].customize_sutnet_id
    required    string    body    **参数解释**：
    
    DRS实例所在子网ID，对应目标库相同VPC下已创建的子网（subnet）的网络ID。
    
    **约束限制**：
    
    UUID格式。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].db_use_type
    required    string    body    **参数解释**：
    
    迁移任务的业务场景类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  --jobs.[N].engine_type
    required    string    body    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - mysql：MySQL到MySQL迁移，MySQL到MySQL同步
    - mongodb：MongoDB到DDS迁移与同步
    - cloudDataGuard-mysql：MySQL到MySQL灾备
    - gaussdbv5：GaussDB同步
    - postgresql：PostgreSQL到PostgreSQL同步
    - mysql-to-kafka：MySQL到Kafka同步
    - taurus-to-kafka：TaurusDB到Kafka同步
    - gaussdbv5ha-to-kafka：GaussDB集中式版到Kafka同步
    - oracle-to-gaussdbv5：Oracle-GaussDB分布式版
    - oracle-to-gaussdbv5ha：Oracle-GaussDB集中式版
    - gaussdbv5-to-oracle：GaussDB分布式版-Oracle
    - gaussdbv5ha-to-oracle：GaussDB集中式版-Oracle
    - gaussdbv5-to-kafka：GaussDB分布式版-Kafka
    
    详细取值可参考引擎类型说明。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job_direction
    required    string    body    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  --jobs.[N].name
    required    string    body    **参数解释**：
    
    任务名称。
    
    **约束限制**：
    
    - 必须以字母开头，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    
    **取值范围**：
    
    长度为4-50个字符。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].net_type
    required    string    body    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    灾备场景不支持选择VPC网络。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  --jobs.[N].node_type
    required    string    body    **参数解释**：
    
    DRS任务实例规格编码，决定迁移实例的计算资源大小。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - micro：极小规格
    - small：小规格
    - medium：中规格
    - high：大规格
    - xlarge：超大规格
    - 2xlarge：极大规格
    
    具体某种场景支持的取值可以通过查询可用的Node规格接口获取。
    
    **默认取值**：
    
    high
  --jobs.[N].task_type
    required    string    body    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    单主灾备场景仅支持选择全量加增量（FULL_INCR_TRANS）。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    FULL_INCR_TRANS
  --jobs.[N].bind_eip
    optional    boolean    body    **参数解释**：
    
    是否绑定EIP（弹性公网IP）。
    
    **约束限制**：
    
    网络类型为EIP时必填且为true。
    
    **取值范围**：
    
    - true：绑定EIP
    - false：不绑定EIP
    
    **默认取值**：
    
    不涉及
  --jobs.[N].charging_mode
    optional    string    body    **参数解释**：
    
    任务的计费模式，指定数据复制任务的付费方式。
    
    **约束限制**：
    
    - db_use_type为migration时不支持包年包月。
    - 支持的engine_type为：mysql，cloudDataGuard-mysql，postgresql，gaussdbv5ha-to-kafka。
    
    **取值范围**：
    
    - period：包年包月
    - on_demand：按需计费
    
    **默认取值**：
    
    on_demand
  --jobs.[N].description
    optional    string    body    **参数解释**：
    
    任务描述。
    
    **约束限制**：
    
    不能超过256位，且不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].expired_days
    optional    string    body    **参数解释**：
    
    任务处于异常状态一段时间后自动结束的天数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    14-100
    
    **默认取值**：
    
    14
  --jobs.[N].is_open_fast_clean
    optional    boolean    body    **参数解释**：
    
    是否开启云数据库RDS for MySQL或MariaDB的Binlog快速清理。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启Binlog快速清理
    - false：不开启Binlog快速清理
    
    **默认取值**：
    
    false
  --jobs.[N].is_target_readonly
    optional    boolean    body    **参数解释**：
    
    指定目标实例是否限制为只读。
    
    **约束限制**：
    
    - MySQL迁移和灾备，且job_direction为up时设置有效。
    - 灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true。
    
    **取值范围**：
    
    - true：目标实例限制为只读
    - false：目标实例不限制为只读
    
    **默认取值**：
    
    不涉及
  --jobs.[N].master_az
    optional    string    body    **参数解释**：
    
    主备任务主任务所在可用区编码，可以通过查询规格未售罄的可用区接口获取。
    
    **约束限制**：
    
    - master_az和slave_az同时填写时生效。
    - 目前支持mysql，gaussdbv5ha-to-kafka。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].multi_write
    optional    boolean    body    **参数解释**：
    
    是否为双主灾备模式。
    
    **约束限制**：
    
    - db_use_type为cloudDataGuard时必填。
    - db_use_type为其他类型时为非必选参数。
    
    **取值范围**：
    
    - true：双主灾备
    - false：非双主灾备
    
    **默认取值**：
    
    false
  --jobs.[N].node_num
    optional    integer    body    **参数解释**：
    
    节点个数。MongoDB数据库时对应源端分片个数，源库为集群时必填。MySQL双主灾备时会默认设置为2。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-32
    
    **默认取值**：
    
    不涉及
  --jobs.[N].period_order.is_auto_renew
    optional    integer    body    **参数解释**：
    
    是否自动续订。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：不自动续订
    - 1：自动续订
    
    **默认取值**：
    
    不涉及
  --jobs.[N].period_order.period_num
    optional    integer    body    **参数解释**：
    
    订购周期数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - period_type为2（月）时，取值为1-9
    - period_type为3（年）时，取值为1-3
    
    **默认取值**：
    
    不涉及
  --jobs.[N].period_order.period_type
    optional    integer    body    **参数解释**：
    
    订购周期类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 2：周期类型为月
    - 3：周期类型为年
    
    **默认取值**：
    
    不涉及
  --jobs.[N].product_id
    optional    string    body    **参数解释**：
    
    产品ID，用于标识包年包月任务对应的产品。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].public_ip_list.[N].id
    optional    string    body    **参数解释**：
    
    指定公网IP的ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].public_ip_list.[N].public_ip
    optional    string    body    **参数解释**：
    
    指定公网IP地址。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].public_ip_list.[N].type
    optional    string    body    **参数解释**：
    
    指定公网IP绑定任务的类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - master：主任务或单任务的公网IP
    - slave：备任务的公网IP
    
    **默认取值**：
    
    不涉及
  --jobs.[N].slave_az
    optional    string    body    **参数解释**：
    
    主备任务备任务所在可用区编码，可以通过查询规格未售罄的可用区接口获取。
    
    **约束限制**：
    
    - master_az和slave_az同时填写时生效。
    - 目前支持mysql，gaussdbv5ha-to-kafka。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.az_code
    optional    string    body    **参数解释**：
    
    数据库所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.cluster_mode
    optional    string    body    **参数解释**：
    
    MongoDB集群模式。当集群实例无法获取到分片节点的IP时，source_endpoint中需要填写。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sharding4.0+：MongoDB集群4.0及以上版本
    
    **默认取值**：
    
    Sharding4.0+
  --jobs.[N].source_endpoint.db_name
    optional    string    body    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    - 不能超过128位。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.db_password
    optional    string    body    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    除不需要密码的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.db_port
    optional    integer    body    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    输入范围为1-65535之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.db_type
    optional    string    body    **参数解释**：
    
    数据库类型，标识源库或目标库的数据库引擎种类。
    
    **约束限制**：
    
    测试连接之后修改调用时必填。
    
    **取值范围**：
    
    - mysql：MySQL
    - mongodb：MongoDB
    - gaussdbv5：GaussDB分布式版
    - postgresql：PostgreSQL
    - kafka：Kafka
    - gaussdbv5ha：GaussDB集中式版
    - taurus：TaurusDB
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.db_user
    optional    string    body    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    除不需要用户名的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.inst_id
    optional    string    body    **参数解释**：
    
    数据库实例ID，用于标识华为云RDS数据库实例。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.inst_name
    optional    string    body    **参数解释**：
    
    RDS实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.ip
    optional    string    body    **参数解释**：
    
    数据库IP地址。测试连接之后修改调用时必填。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.delegation_tokens
    optional    boolean    body    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.enable_key_store
    optional    boolean    body    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.endpoint_algorithm
    optional    string    body    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  --jobs.[N].source_endpoint.kafka_security_config.key_password
    optional    string    body    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.key_store_key
    optional    string    body    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.key_store_key_name
    optional    string    body    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.key_store_password
    optional    string    body    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.sasl_mechanism
    optional    string    body    **参数解释**：
    
    SASL机制，用于客户端连接的SASL机制，对应Kafka字段：sasl.mechanism。
    
    **约束限制**：
    
    - 认证类型为SASL_PLAINTEXT、SASL_SSL时必填。
    
    **取值范围**：
    
    - GSSAPI：GSSAPI机制
    - PLAIN：PLAIN机制
    - SCRAM-SHA-256：SCRAM-SHA-256机制
    - SCRAM-SHA-512：SCRAM-SHA-512机制
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.set_private_key_password
    optional    boolean    body    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  --jobs.[N].source_endpoint.kafka_security_config.trust_store_key
    optional    string    body    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.trust_store_key_name
    optional    string    body    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.trust_store_password
    optional    string    body    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.kafka_security_config.type
    optional    string    body    **参数解释**：
    
    安全协议类型，安全认证时必填，对应Kafka字段：security.protocol。
    
    **约束限制**：
    
    - 安全认证时必填。
    
    **取值范围**：
    
    - PLAINTEXT：无安全认证方式，仅需输入IP和端口进行连接
    - SASL_PLAINTEXT：使用SASL机制连接Kafka，需要设置SASL相关配置
    - SSL：使用SSL加密方式连接Kafka，需要设置SSL相关配置
    - SASL_SSL：使用SASL及SSL加密认证方式，需要设置SSL及SASL相关参数配置信息
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.mongo_ha_mode
    optional    string    body    **参数解释**：
    
    MongoDB高可用模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.project_id
    optional    string    body    **参数解释**：
    
    数据库实例所在Region下的项目ID。如果数据库为云上实例时，填写数据库实例所在Region下的Project ID；否则，填写当前任务所在Region下的Project ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.region
    optional    string    body    **参数解释**：
    
    数据库实例所在区域。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.safe_mode
    optional    integer    body    **参数解释**：
    
    MRS集群运行模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：普通集群
    - 1：安全集群
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.security_group_id
    optional    string    body    **参数解释**：
    
    数据库所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.ssl_cert_check_sum
    optional    string    body    **参数解释**：
    
    SSL证书内容checksum值，后端校验，源库安全连接必选。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.ssl_cert_key
    optional    string    body    **参数解释**：
    
    SSL证书内容，用base64加密。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.ssl_cert_name
    optional    string    body    **参数解释**：
    
    SSL证书名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.ssl_cert_password
    optional    string    body    **参数解释**：
    
    SSL证书密码，证书文件后缀为.p12。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.ssl_link
    optional    boolean    body    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.subnet_id
    optional    string    body    **参数解释**：
    
    数据库所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.topic
    optional    string    body    **参数解释**：
    
    Kafka Topic名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].source_endpoint.vpc_id
    optional    string    body    **参数解释**：
    
    数据库所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].sys_tags.[N].key
    optional    string    body    **参数解释**：
    
    标签键。
    
    **约束限制**：
    
    - 最大长度36个字符。
    - 只能包含字母、数字、下划线、中划线和中文。
    - 需要修改标签时填写。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].sys_tags.[N].value
    optional    string    body    **参数解释**：
    
    标签值。
    
    **约束限制**：
    
    - 最大长度43个字符。
    - 只能包含字母、数字、下划线、中划线和中文。
    - 需要修改标签时填写。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].tags.[N].key
    optional    string    body    **参数解释**：
    
    标签键。
    
    **约束限制**：
    
    - 最大长度36个字符。
    - 只能包含字母、数字、下划线、中划线和中文。
    - 需要修改标签时填写。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].tags.[N].value
    optional    string    body    **参数解释**：
    
    标签值。
    
    **约束限制**：
    
    - 最大长度43个字符。
    - 只能包含字母、数字、下划线、中划线和中文。
    - 需要修改标签时填写。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.az_code
    optional    string    body    **参数解释**：
    
    数据库所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.cluster_mode
    optional    string    body    **参数解释**：
    
    MongoDB集群模式。当集群实例无法获取到分片节点的IP时，source_endpoint中需要填写。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sharding4.0+：MongoDB集群4.0及以上版本
    
    **默认取值**：
    
    Sharding4.0+
  --jobs.[N].target_endpoint.db_name
    optional    string    body    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    - 不能超过128位。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.db_password
    optional    string    body    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    除不需要密码的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.db_port
    optional    integer    body    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    输入范围为1-65535之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.db_type
    optional    string    body    **参数解释**：
    
    数据库类型，标识源库或目标库的数据库引擎种类。
    
    **约束限制**：
    
    测试连接之后修改调用时必填。
    
    **取值范围**：
    
    - mysql：MySQL
    - mongodb：MongoDB
    - gaussdbv5：GaussDB分布式版
    - postgresql：PostgreSQL
    - kafka：Kafka
    - gaussdbv5ha：GaussDB集中式版
    - taurus：TaurusDB
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.db_user
    optional    string    body    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    除不需要用户名的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.inst_id
    optional    string    body    **参数解释**：
    
    数据库实例ID，用于标识华为云RDS数据库实例。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.inst_name
    optional    string    body    **参数解释**：
    
    RDS实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.ip
    optional    string    body    **参数解释**：
    
    数据库IP地址。测试连接之后修改调用时必填。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.delegation_tokens
    optional    boolean    body    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.enable_key_store
    optional    boolean    body    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.endpoint_algorithm
    optional    string    body    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  --jobs.[N].target_endpoint.kafka_security_config.key_password
    optional    string    body    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.key_store_key
    optional    string    body    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.key_store_key_name
    optional    string    body    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.key_store_password
    optional    string    body    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.sasl_mechanism
    optional    string    body    **参数解释**：
    
    SASL机制，用于客户端连接的SASL机制，对应Kafka字段：sasl.mechanism。
    
    **约束限制**：
    
    - 认证类型为SASL_PLAINTEXT、SASL_SSL时必填。
    
    **取值范围**：
    
    - GSSAPI：GSSAPI机制
    - PLAIN：PLAIN机制
    - SCRAM-SHA-256：SCRAM-SHA-256机制
    - SCRAM-SHA-512：SCRAM-SHA-512机制
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.set_private_key_password
    optional    boolean    body    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  --jobs.[N].target_endpoint.kafka_security_config.trust_store_key
    optional    string    body    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.trust_store_key_name
    optional    string    body    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.trust_store_password
    optional    string    body    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.kafka_security_config.type
    optional    string    body    **参数解释**：
    
    安全协议类型，安全认证时必填，对应Kafka字段：security.protocol。
    
    **约束限制**：
    
    - 安全认证时必填。
    
    **取值范围**：
    
    - PLAINTEXT：无安全认证方式，仅需输入IP和端口进行连接
    - SASL_PLAINTEXT：使用SASL机制连接Kafka，需要设置SASL相关配置
    - SSL：使用SSL加密方式连接Kafka，需要设置SSL相关配置
    - SASL_SSL：使用SASL及SSL加密认证方式，需要设置SSL及SASL相关参数配置信息
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.mongo_ha_mode
    optional    string    body    **参数解释**：
    
    MongoDB高可用模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.project_id
    optional    string    body    **参数解释**：
    
    数据库实例所在Region下的项目ID。如果数据库为云上实例时，填写数据库实例所在Region下的Project ID；否则，填写当前任务所在Region下的Project ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.region
    optional    string    body    **参数解释**：
    
    数据库实例所在区域。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.safe_mode
    optional    integer    body    **参数解释**：
    
    MRS集群运行模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：普通集群
    - 1：安全集群
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.security_group_id
    optional    string    body    **参数解释**：
    
    数据库所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.ssl_cert_check_sum
    optional    string    body    **参数解释**：
    
    SSL证书内容checksum值，后端校验，源库安全连接必选。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.ssl_cert_key
    optional    string    body    **参数解释**：
    
    SSL证书内容，用base64加密。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.ssl_cert_name
    optional    string    body    **参数解释**：
    
    SSL证书名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.ssl_cert_password
    optional    string    body    **参数解释**：
    
    SSL证书密码，证书文件后缀为.p12。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.ssl_link
    optional    boolean    body    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.subnet_id
    optional    string    body    **参数解释**：
    
    数据库所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.topic
    optional    string    body    **参数解释**：
    
    Kafka Topic名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].target_endpoint.vpc_id
    optional    string    body    **参数解释**：
    
    数据库所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchCreateJobs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchCreateJobs/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "bind_eip": true,
        "charging_mode": "period",
        "customize_sutnet_id": "352ad828-3467-4f03-987a-c55a5a9dd417",
        "db_use_type": "migration",
        "description": "string",
        "engine_type": "mysql",
        "expired_days": "14",
        "is_open_fast_clean": true,
        "is_target_readonly": true,
        "job_direction": "up",
        "master_az": "az2xahz",
        "multi_write": false,
        "name": "DRS-9228",
        "net_type": "eip",
        "node_num": 0,
        "node_type": "high",
        "period_order": {
          "is_auto_renew": 0,
          "period_num": 0,
          "period_type": 2
        },
        "product_id": "string",
        "public_ip_list": [
          {
            "id": "string",
            "public_ip": "string",
            "type": "master"
          }
        ],
        "slave_az": "az2xahz",
        "source_endpoint": {
          "az_code": "string",
          "cluster_mode": "Sharding4.0+",
          "db_name": "string",
          "db_password": "string",
          "db_port": 0,
          "db_type": "mysql",
          "db_user": "string",
          "inst_id": "e05a3679efe241d8b5dee80b17c1a863in01",
          "inst_name": "string",
          "ip": "string",
          "kafka_security_config": {
            "delegation_tokens": true,
            "enable_key_store": true,
            "endpoint_algorithm": "string",
            "key_password": "string",
            "key_store_key": "string",
            "key_store_key_name": "string",
            "key_store_password": "string",
            "sasl_mechanism": "string",
            "set_private_key_password": true,
            "trust_store_key": "string",
            "trust_store_key_name": "string",
            "trust_store_password": "string",
            "type": "PLAINTEXT"
          },
          "mongo_ha_mode": "string",
          "project_id": "string",
          "region": "cn-xianhz-1",
          "safe_mode": 0,
          "security_group_id": "string",
          "ssl_cert_check_sum": "string",
          "ssl_cert_key": "string",
          "ssl_cert_name": "string",
          "ssl_cert_password": "string",
          "ssl_link": true,
          "subnet_id": "string",
          "topic": "string",
          "vpc_id": "string"
        },
        "sys_tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "target_endpoint": {
          "az_code": "string",
          "cluster_mode": "Sharding4.0+",
          "db_name": "string",
          "db_password": "string",
          "db_port": 0,
          "db_type": "mysql",
          "db_user": "string",
          "inst_id": "e05a3679efe241d8b5dee80b17c1a863in01",
          "inst_name": "string",
          "ip": "string",
          "kafka_security_config": {
            "delegation_tokens": true,
            "enable_key_store": true,
            "endpoint_algorithm": "string",
            "key_password": "string",
            "key_store_key": "string",
            "key_store_key_name": "string",
            "key_store_password": "string",
            "sasl_mechanism": "string",
            "set_private_key_password": true,
            "trust_store_key": "string",
            "trust_store_key_name": "string",
            "trust_store_password": "string",
            "type": "PLAINTEXT"
          },
          "mongo_ha_mode": "string",
          "project_id": "string",
          "region": "cn-xianhz-1",
          "safe_mode": 0,
          "security_group_id": "string",
          "ssl_cert_check_sum": "string",
          "ssl_cert_key": "string",
          "ssl_cert_name": "string",
          "ssl_cert_password": "string",
          "ssl_link": true,
          "subnet_id": "string",
          "topic": "string",
          "vpc_id": "string"
        },
        "task_type": "FULL_INCR_TRANS"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS BatchCreateJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].name
    string    **参数解释**：
    
    任务名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    任务当前运行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - WAITING_FOR_START：等待启动中
    - RELEASE_RESOURCE_COMPLETE：已结束
    - DELETED：已删除
    - INCRE_TRANSFER_STARTED：增量迁移中
    - INCRE_TRANSFER_FAILED：增量迁移失败
    - FULL_TRANSFER_STARTED：全量迁移中
    - FULL_TRANSFER_COMPLETE：全量迁移完成
    - PAUSING：暂停中
    - FULL_TRANSFER_FAILED：全量迁移失败
    
    **默认取值**：
    
    不涉及
  results.[N].create_time
    string    **参数解释**：
    
    任务的创建时间，时间戳格式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].child_ids.[N]
    array<string>    **参数解释**：
    
    子任务ID列表，有子任务时返回该字段。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "count": 1,
  "results": [
    {
      "create_time": "1599188556112",
      "id": "e11eaf8f-71ef-4fad-8890-aed7572ajb11",
      "name": "DRS-9228",
      "status": "CREATING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
