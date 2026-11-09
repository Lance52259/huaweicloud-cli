# BatchUpdateJob

批量修改任务名称或描述，设置异常通知信息。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/jobs/batch-modification`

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
  --jobs.[N].job_id
    required    string    body    **参数解释**：
    
    迁移任务ID，用于唯一标识一个数据复制任务，在修改任务时作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].alarm_notify.alarm_to_user
    optional    boolean    body    **参数解释**：
    
    异常告警是否通知用户。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：通知用户
    - false：不通知用户
    
    **默认取值**：
    
    false
  --jobs.[N].alarm_notify.delay_time
    optional    integer    body    **参数解释**：
    
    订阅延迟时间，即异常告警通知的延迟时间，单位为秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-3600。
    
    **默认取值**：
    
    0
  --jobs.[N].alarm_notify.rpo_delay
    optional    integer    body    **参数解释**：
    
    RPO（Recovery Point Objective，恢复点目标）延迟时间，即容灾恢复点目标的延迟阈值，单位为秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-3600。
    
    **默认取值**：
    
    0
  --jobs.[N].alarm_notify.rto_delay
    optional    integer    body    **参数解释**：
    
    RTO（Recovery Time Objective，恢复时间目标）延迟时间，即容灾恢复时间目标的延迟阈值，单位为秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-3600。
    
    **默认取值**：
    
    0
  --jobs.[N].alarm_notify.subscriptions.[N].endpoints.[N]
    optional    array<string>    body    **参数解释**：
    
    手机号或者邮箱列表，用于接收异常告警通知的联系方式。
    
    **约束限制**：
    
    - 最多支持10个。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].alarm_notify.subscriptions.[N].protocol
    optional    string    body    **参数解释**：
    
    收件方式，指定异常告警的通知渠道。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - sms：短信
    - email：邮件
    
    **默认取值**：
    
    不涉及
  --jobs.[N].db_use_type
    optional    string    body    **参数解释**：
    
    迁移任务的业务场景类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  --jobs.[N].description
    optional    string    body    **参数解释**：
    
    任务描述，用于补充说明任务的用途或备注信息。
    
    **约束限制**：
    
    - 修改任务描述时必填。
    - 长度为0-256个字符。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].engine_type
    optional    string    body    **参数解释**：
    
    DRS任务引擎类型，测试连接之后修改调用时必填。
    
    **约束限制**：
    
    - 测试连接之后修改调用时必填。
    - 详细取值可参考引擎类型说明。
    
    **取值范围**：
    
    - mysql：MySQL到MySQL迁移，MySQL到MySQL同步
    - mongodb：MongoDB到DDS迁移与同步
    - cloudDataGuard-mysql：MySQL到MySQL灾备
    - gaussdbv5：GaussDB同步
    - mysql-to-kafka：MySQL到Kafka同步
    - taurus-to-kafka：TaurusDB到Kafka同步
    - gaussdbv5ha-to-kafka：GaussDB集中式版到Kafka同步
    - postgresql：PostgreSQL到PostgreSQL同步
    - oracle-to-gaussdbv5：Oracle-GaussDB分布式版
    - oracle-to-gaussdbv5ha：Oracle-GaussDB集中式版
    - gaussdbv5-to-oracle：GaussDB分布式版-Oracle
    - gaussdbv5ha-to-oracle：GaussDB集中式版-Oracle
    - gaussdbv5-to-kafka：GaussDB分布式版-Kafka
    
    **默认取值**：
    
    不涉及
  --jobs.[N].is_recreate
    optional    boolean    body    **参数解释**：
    
    是否为重建任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：重建任务
    - false：非重建任务
    
    **默认取值**：
    
    不涉及
  --jobs.[N].is_target_readonly
    optional    boolean    body    **参数解释**：
    
    指定目标数据库实例在迁移过程中是否限制为只读状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：目标实例限制为只读
    - false：目标实例不限制为只读
    
    **默认取值**：
    
    不涉及
  --jobs.[N].job_direction
    optional    string    body    **参数解释**：
    
    任务的迁移方向，测试连接之后调用必填。
    
    **约束限制**：
    
    - 测试连接之后调用必填。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  --jobs.[N].name
    optional    string    body    **参数解释**：
    
    任务名称，用于标识和区分不同的数据复制任务。
    
    **约束限制**：
    
    - 需要修改任务名称时填写。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].net_type
    optional    string    body    **参数解释**：
    
    任务使用的网络类型，测试连接之后调用必填。
    
    **约束限制**：
    
    - 测试连接之后调用必填。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  --jobs.[N].node_type
    optional    string    body    **参数解释**：
    
    DRS任务实例规格编码，决定迁移实例的计算资源大小，测试连接之后修改调用时必填。
    
    **约束限制**：
    
    - 测试连接之后修改调用时必填。
    - 具体某种场景支持的取值可以通过查询可用的Node规格获取。
    
    **取值范围**：
    
    - micro：极小规格
    - small：小规格
    - medium：中规格
    - high：大规格
    - xlarge：超大规格
    - 2xlarge：极大规格
    
    **默认取值**：
    
    high
  --jobs.[N].product_id
    optional    string    body    **参数解释**：
    
    产品ID，用于标识包周期任务的产品信息。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].replace_definer
    optional    boolean    body    **参数解释**：
    
    所有Definer是否迁移到该用户下，MySQL数据库支持该设置，测试连接之后修改调用时必填。
    
    **约束限制**：
    
    - 测试连接之后修改调用时必填。
    
    **取值范围**：
    
    - true：迁移后，所有源数据库对象的Definer都会迁移至该用户下，其他用户需要授权后才具有数据库对象权限
    - false：迁移后，将保持源数据库对象Definer定义不变，选择此选项，需要配合下一步用户权限迁移功能，将源数据库的用户全部迁移，这样才能保持源数据库的权限体系完全不变
    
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
  --jobs.[N].store_db_info
    optional    boolean    body    **参数解释**：
    
    是否保存数据库信息，测试连接之后调用必填。
    
    **约束限制**：
    
    - 测试连接之后调用必填。
    
    **取值范围**：
    
    - true：保存数据库信息
    - false：不保存数据库信息
    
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
  --jobs.[N].task_type
    optional    string    body    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    - 目前仅支持MySQL到TaurusDB同步任务在配置中或者增量中时修改。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchUpdateJob/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchUpdateJob/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "alarm_notify": {
          "alarm_to_user": true,
          "delay_time": 0,
          "rpo_delay": 0,
          "rto_delay": 0,
          "subscriptions": [
            {
              "endpoints": [
                {}
              ],
              "protocol": "sms"
            }
          ]
        },
        "db_use_type": "migration",
        "description": "string",
        "engine_type": "mysql",
        "is_recreate": true,
        "is_target_readonly": true,
        "job_direction": "up",
        "job_id": "string",
        "name": "string",
        "net_type": "vpc",
        "node_type": "high",
        "product_id": "string",
        "replace_definer": true,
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
        "store_db_info": true,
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
hcloud DRS BatchUpdateJob/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次修改成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    任务修改操作的执行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - success：成功
    - failed：失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务修改失败时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务修改失败时返回的具体错误描述。
    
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
      "id": "efa2bd29-8780-494f-a2ee-188b003ejb11",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
