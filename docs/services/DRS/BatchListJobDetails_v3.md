# BatchListJobDetails

根据任务ID批量查询任务详情。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --jobs.[N]
    required    array<string>    body    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  --page_req.cur_page
    optional    integer    body    **参数解释**：
    
    当前页码，用于分页查询时指定返回第几页的数据。填0可获取全部数据项。
    
    **约束限制**：
    
    - 当per_page填0时，cur_page只能填0或1。
    - 不能超过传入jobID数量除每页任务数量的最大页。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    1
  --page_req.per_page
    optional    integer    body    **参数解释**：
    
    每页返回的记录数，用于分页查询时控制每页数据量。填0可获取全部数据项。
    
    **约束限制**：
    
    - 填0时，cur_page只能填0或1。
    
    **取值范围**：
    
    0-100。
    
    **默认取值**：
    
    5
```

## 请求示例

1. 执行 `hcloud DRS BatchListJobDetails/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchListJobDetails/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "page_req": {
      "cur_page": 1,
      "per_page": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchListJobDetails/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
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
  results.[N].parent_id
    string    **参数解释**：
    
    父任务ID，多任务场景下子任务所归属的父任务标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].name
    string    **参数解释**：
    
    任务名称，用户创建任务时自定义的名称，用于区分和识别不同的数据复制任务。
    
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
    - STARTJOBING：启动中
    - WAITING_FOR_START：等待启动中
    - START_JOB_FAILED：启动失败
    - PAUSING：已暂停
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - REBUILD_NODE_STARTED：故障恢复中
    - REBUILD_NODE_FAILED：故障恢复失败
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - DELETED：已删除
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束
    - NODE_UPGRADE_START：升级开始
    - NODE_UPGRADE_COMPLETE：升级完成
    - NODE_UPGRADE_FAILED：升级失败
    
    **默认取值**：
    
    不涉及
  results.[N].description
    string    **参数解释**：
    
    任务描述信息，用户创建任务时自定义的备注说明。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].create_time
    string    **参数解释**：
    
    任务的创建时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].task_type
    string    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.db_type
    string    **参数解释**：
    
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
  results.[N].source_endpoint.az_code
    string    **参数解释**：
    
    数据库所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.region
    string    **参数解释**：
    
    数据库实例所在区域。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.inst_id
    string    **参数解释**：
    
    数据库实例ID，用于标识华为云RDS数据库实例。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.vpc_id
    string    **参数解释**：
    
    数据库所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.subnet_id
    string    **参数解释**：
    
    数据库所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.security_group_id
    string    **参数解释**：
    
    数据库所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.project_id
    string    **参数解释**：
    
    数据库实例所在Region下的项目ID。如果数据库为云上实例时，填写数据库实例所在Region下的Project ID；否则，填写当前任务所在Region下的Project ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.db_name
    string    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    - 不能超过128位。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.db_password
    string    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    除不需要密码的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.db_port
    integer    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    输入范围为1-65535之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.db_user
    string    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    除不需要用户名的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.inst_name
    string    **参数解释**：
    
    RDS实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.ip
    string    **参数解释**：
    
    数据库IP地址。测试连接之后修改调用时必填。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.mongo_ha_mode
    string    **参数解释**：
    
    MongoDB高可用模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.safe_mode
    integer    **参数解释**：
    
    MRS集群运行模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：普通集群
    - 1：安全集群
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.ssl_cert_password
    string    **参数解释**：
    
    SSL证书密码，证书文件后缀为.p12。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.ssl_cert_check_sum
    string    **参数解释**：
    
    SSL证书内容checksum值，后端校验，源库安全连接必选。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.ssl_cert_key
    string    **参数解释**：
    
    SSL证书内容，用base64加密。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.ssl_cert_name
    string    **参数解释**：
    
    SSL证书名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.ssl_link
    boolean    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.topic
    string    **参数解释**：
    
    Kafka Topic名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.cluster_mode
    string    **参数解释**：
    
    MongoDB集群模式。当集群实例无法获取到分片节点的IP时，source_endpoint中需要填写。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sharding4.0+：MongoDB集群4.0及以上版本
    
    **默认取值**：
    
    Sharding4.0+
  results.[N].source_endpoint.kafka_security_config.type
    string    **参数解释**：
    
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
  results.[N].source_endpoint.kafka_security_config.trust_store_key_name
    string    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.trust_store_key
    string    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.trust_store_password
    string    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.endpoint_algorithm
    string    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  results.[N].source_endpoint.kafka_security_config.sasl_mechanism
    string    **参数解释**：
    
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
  results.[N].source_endpoint.kafka_security_config.delegation_tokens
    boolean    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.enable_key_store
    boolean    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.key_store_key
    string    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.key_store_key_name
    string    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.key_store_password
    string    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_endpoint.kafka_security_config.set_private_key_password
    boolean    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  results.[N].source_endpoint.kafka_security_config.key_password
    string    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.db_type
    string    **参数解释**：
    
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
  results.[N].dmq_endpoint.az_code
    string    **参数解释**：
    
    数据库所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.region
    string    **参数解释**：
    
    数据库实例所在区域。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.inst_id
    string    **参数解释**：
    
    数据库实例ID，用于标识华为云RDS数据库实例。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.vpc_id
    string    **参数解释**：
    
    数据库所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.subnet_id
    string    **参数解释**：
    
    数据库所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.security_group_id
    string    **参数解释**：
    
    数据库所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.project_id
    string    **参数解释**：
    
    数据库实例所在Region下的项目ID。如果数据库为云上实例时，填写数据库实例所在Region下的Project ID；否则，填写当前任务所在Region下的Project ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.db_name
    string    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    - 不能超过128位。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.db_password
    string    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    除不需要密码的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.db_port
    integer    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    输入范围为1-65535之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.db_user
    string    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    除不需要用户名的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.inst_name
    string    **参数解释**：
    
    RDS实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.ip
    string    **参数解释**：
    
    数据库IP地址。测试连接之后修改调用时必填。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.mongo_ha_mode
    string    **参数解释**：
    
    MongoDB高可用模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.safe_mode
    integer    **参数解释**：
    
    MRS集群运行模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：普通集群
    - 1：安全集群
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.ssl_cert_password
    string    **参数解释**：
    
    SSL证书密码，证书文件后缀为.p12。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.ssl_cert_check_sum
    string    **参数解释**：
    
    SSL证书内容checksum值，后端校验，源库安全连接必选。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.ssl_cert_key
    string    **参数解释**：
    
    SSL证书内容，用base64加密。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.ssl_cert_name
    string    **参数解释**：
    
    SSL证书名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.ssl_link
    boolean    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.topic
    string    **参数解释**：
    
    Kafka Topic名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.cluster_mode
    string    **参数解释**：
    
    MongoDB集群模式。当集群实例无法获取到分片节点的IP时，source_endpoint中需要填写。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sharding4.0+：MongoDB集群4.0及以上版本
    
    **默认取值**：
    
    Sharding4.0+
  results.[N].dmq_endpoint.kafka_security_config.type
    string    **参数解释**：
    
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
  results.[N].dmq_endpoint.kafka_security_config.trust_store_key_name
    string    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.trust_store_key
    string    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.trust_store_password
    string    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.endpoint_algorithm
    string    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  results.[N].dmq_endpoint.kafka_security_config.sasl_mechanism
    string    **参数解释**：
    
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
  results.[N].dmq_endpoint.kafka_security_config.delegation_tokens
    boolean    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.enable_key_store
    boolean    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.key_store_key
    string    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.key_store_key_name
    string    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.key_store_password
    string    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].dmq_endpoint.kafka_security_config.set_private_key_password
    boolean    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  results.[N].dmq_endpoint.kafka_security_config.key_password
    string    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].db_type
    string    **参数解释**：
    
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
  results.[N].source_sharding.[N].az_code
    string    **参数解释**：
    
    数据库所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].region
    string    **参数解释**：
    
    数据库实例所在区域。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].inst_id
    string    **参数解释**：
    
    数据库实例ID，用于标识华为云RDS数据库实例。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].vpc_id
    string    **参数解释**：
    
    数据库所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].subnet_id
    string    **参数解释**：
    
    数据库所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].security_group_id
    string    **参数解释**：
    
    数据库所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].project_id
    string    **参数解释**：
    
    数据库实例所在Region下的项目ID。如果数据库为云上实例时，填写数据库实例所在Region下的Project ID；否则，填写当前任务所在Region下的Project ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].db_name
    string    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    - 不能超过128位。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].db_password
    string    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    除不需要密码的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].db_port
    integer    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    输入范围为1-65535之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].db_user
    string    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    除不需要用户名的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].inst_name
    string    **参数解释**：
    
    RDS实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].ip
    string    **参数解释**：
    
    数据库IP地址。测试连接之后修改调用时必填。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].mongo_ha_mode
    string    **参数解释**：
    
    MongoDB高可用模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].safe_mode
    integer    **参数解释**：
    
    MRS集群运行模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：普通集群
    - 1：安全集群
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].ssl_cert_password
    string    **参数解释**：
    
    SSL证书密码，证书文件后缀为.p12。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].ssl_cert_check_sum
    string    **参数解释**：
    
    SSL证书内容checksum值，后端校验，源库安全连接必选。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].ssl_cert_key
    string    **参数解释**：
    
    SSL证书内容，用base64加密。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].ssl_cert_name
    string    **参数解释**：
    
    SSL证书名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].ssl_link
    boolean    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].topic
    string    **参数解释**：
    
    Kafka Topic名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].cluster_mode
    string    **参数解释**：
    
    MongoDB集群模式。当集群实例无法获取到分片节点的IP时，source_endpoint中需要填写。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sharding4.0+：MongoDB集群4.0及以上版本
    
    **默认取值**：
    
    Sharding4.0+
  results.[N].source_sharding.[N].kafka_security_config.type
    string    **参数解释**：
    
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
  results.[N].source_sharding.[N].kafka_security_config.trust_store_key_name
    string    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.trust_store_key
    string    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.trust_store_password
    string    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.endpoint_algorithm
    string    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  results.[N].source_sharding.[N].kafka_security_config.sasl_mechanism
    string    **参数解释**：
    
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
  results.[N].source_sharding.[N].kafka_security_config.delegation_tokens
    boolean    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.enable_key_store
    boolean    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.key_store_key
    string    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.key_store_key_name
    string    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.key_store_password
    string    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].source_sharding.[N].kafka_security_config.set_private_key_password
    boolean    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  results.[N].source_sharding.[N].kafka_security_config.key_password
    string    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.db_type
    string    **参数解释**：
    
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
  results.[N].target_endpoint.az_code
    string    **参数解释**：
    
    数据库所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.region
    string    **参数解释**：
    
    数据库实例所在区域。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.inst_id
    string    **参数解释**：
    
    数据库实例ID，用于标识华为云RDS数据库实例。数据库为云上实例时，比如RDS实例时必填。
    
    **约束限制**：
    
    - 灾备场景下job_direction为down时source_endpoint中该值为必填。
    - 灾备场景下job_direction为up时target_endpoint中该值为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.vpc_id
    string    **参数解释**：
    
    数据库所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.subnet_id
    string    **参数解释**：
    
    数据库所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.security_group_id
    string    **参数解释**：
    
    数据库所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.project_id
    string    **参数解释**：
    
    数据库实例所在Region下的项目ID。如果数据库为云上实例时，填写数据库实例所在Region下的Project ID；否则，填写当前任务所在Region下的Project ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.db_name
    string    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    - 不能超过128位。
    - 不能包含!<>&'"特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.db_password
    string    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    除不需要密码的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.db_port
    integer    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    输入范围为1-65535之间的整数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.db_user
    string    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    除不需要用户名的引擎，其他引擎测试连接之后修改调用时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.inst_name
    string    **参数解释**：
    
    RDS实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.ip
    string    **参数解释**：
    
    数据库IP地址。测试连接之后修改调用时必填。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.mongo_ha_mode
    string    **参数解释**：
    
    MongoDB高可用模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.safe_mode
    integer    **参数解释**：
    
    MRS集群运行模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - 0：普通集群
    - 1：安全集群
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.ssl_cert_password
    string    **参数解释**：
    
    SSL证书密码，证书文件后缀为.p12。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.ssl_cert_check_sum
    string    **参数解释**：
    
    SSL证书内容checksum值，后端校验，源库安全连接必选。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.ssl_cert_key
    string    **参数解释**：
    
    SSL证书内容，用base64加密。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.ssl_cert_name
    string    **参数解释**：
    
    SSL证书名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.ssl_link
    boolean    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.topic
    string    **参数解释**：
    
    Kafka Topic名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.cluster_mode
    string    **参数解释**：
    
    MongoDB集群模式。当集群实例无法获取到分片节点的IP时，source_endpoint中需要填写。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sharding4.0+：MongoDB集群4.0及以上版本
    
    **默认取值**：
    
    Sharding4.0+
  results.[N].target_endpoint.kafka_security_config.type
    string    **参数解释**：
    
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
  results.[N].target_endpoint.kafka_security_config.trust_store_key_name
    string    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.trust_store_key
    string    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.trust_store_password
    string    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.endpoint_algorithm
    string    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  results.[N].target_endpoint.kafka_security_config.sasl_mechanism
    string    **参数解释**：
    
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
  results.[N].target_endpoint.kafka_security_config.delegation_tokens
    boolean    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.enable_key_store
    boolean    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.key_store_key
    string    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.key_store_key_name
    string    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.key_store_password
    string    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_endpoint.kafka_security_config.set_private_key_password
    boolean    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  results.[N].target_endpoint.kafka_security_config.key_password
    string    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  results.[N].failed_reason
    string    **参数解释**：
    
    任务失败原因，任务状态为失败时返回该字段。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.engine_type
    string    **参数解释**：
    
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
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.inst_type
    string    **参数解释**：
    
    实例规格类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - common：中
    - high：大
    - ultrahigh：极大
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.ip
    string    **参数解释**：
    
    迁移实例所在的私有IP地址。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.public_ip
    string    **参数解释**：
    
    迁移实例所在的公网IP地址。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.start_time
    string    **参数解释**：
    
    迁移实例任务定时启动时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.status
    string    **参数解释**：
    
    迁移实例的状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - active：运行中
    - deleted：已删除
    
    **默认取值**：
    
    不涉及
  results.[N].inst_info.volume_size
    integer    **参数解释**：
    
    迁移实例的磁盘大小，单位为GB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].actual_start_time
    string    **参数解释**：
    
    任务实际启动时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].full_transfer_complete_time
    string    **参数解释**：
    
    全量迁移完成时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].update_time
    string    **参数解释**：
    
    任务最近一次更新时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].job_direction
    string    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  results.[N].db_use_type
    string    **参数解释**：
    
    迁移任务的业务场景类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  results.[N].need_restart
    boolean    **参数解释**：
    
    任务配置变更后是否需要重启迁移实例才能生效。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：需要重启
    - false：不需要重启
    
    **默认取值**：
    
    不涉及
  results.[N].is_target_readonly
    boolean    **参数解释**：
    
    指定目标数据库实例在迁移过程中是否限制为只读状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：目标实例限制为只读
    - false：目标实例不限制为只读
    
    **默认取值**：
    
    不涉及
  results.[N].conflict_policy
    string    **参数解释**：
    
    数据迁移过程中的冲突忽略策略，指定当目标库已存在相同数据时的处理方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - stop：冲突失败，遇到冲突时停止任务
    - overwrite：冲突覆盖，用源库数据覆盖目标库已有数据
    - ignore：冲突忽略，跳过冲突数据继续迁移
    
    **默认取值**：
    
    不涉及
  results.[N].filter_ddl_policy
    string    **参数解释**：
    
    过滤DDL策略，指定迁移过程中需要过滤的DDL操作类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - drop_database：过滤drop_database操作
    - drop_databasefilter_all：过滤所有DDL操作
    - ""：不过滤
    
    **默认取值**：
    
    不涉及
  results.[N].speed_limit.[N].begin
    string    开始限速时间, 此时间为UTC时间，开始时间为整时，若有分钟，则会忽略，格式为hh:mm，小时数为两位，例如：01:00。
  results.[N].speed_limit.[N].end
    string    结束时间，此时间为UTC时间，输入必须为59分结尾，格式为hh:mm，例如：15:59。
  results.[N].speed_limit.[N].speed
    string    限速，取值范围为1~9999，单位为MB/s。
  results.[N].speed_limit.[N].is_utc
    boolean    是否为UTC时间
  results.[N].schema_type
    string    **参数解释**：
    
    DRS任务的迁移方案，指定数据复制的底层实现方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Replication：主从复制
    - Tungsten：日志解析
    - PGBaseBackup：PG备份
    
    **默认取值**：
    
    不涉及
  results.[N].node_num
    integer    **参数解释**：
    
    迁移实例节点个数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].object_switch
    boolean    **参数解释**：
    
    对象选择开关，标识是否已开启对象选择功能。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启对象选择
    - false：关闭对象选择
    
    **默认取值**：
    
    不涉及
  results.[N].master_job_id
    string    **参数解释**：
    
    主任务ID，多任务场景下子任务所归属的主任务标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].full_mode
    string    **参数解释**：
    
    全量快照模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].struct_trans
    boolean    **参数解释**：
    
    是否迁移结构。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：迁移结构
    - false：不迁移结构
    
    **默认取值**：
    
    不涉及
  results.[N].index_trans
    boolean    **参数解释**：
    
    是否迁移索引。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：迁移索引
    - false：不迁移索引
    
    **默认取值**：
    
    不涉及
  results.[N].replace_definer
    boolean    **参数解释**：
    
    是否使用目标库的用户替换掉definer。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用目标库用户替换definer
    - false：不替换definer
    
    **默认取值**：
    
    不涉及
  results.[N].migrate_user
    boolean    **参数解释**：
    
    是否迁移用户。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：迁移用户
    - false：不迁移用户
    
    **默认取值**：
    
    不涉及
  results.[N].sync_database
    boolean    **参数解释**：
    
    是否库级同步。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：库级同步
    - false：非库级同步
    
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
  results.[N].error_message
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].target_root_db.db_name
    string    库名。
  results.[N].target_root_db.db_encoding
    string    编码格式。
  results.[N].az_code
    string    **参数解释**：
    
    迁移实例节点所在的可用区（AZ，Availability Zone）编码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].vpc_id
    string    **参数解释**：
    
    迁移实例节点所在的虚拟私有云（VPC，Virtual Private Cloud）ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].subnet_id
    string    **参数解释**：
    
    迁移实例节点所在的子网ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].security_group_id
    string    **参数解释**：
    
    迁移实例节点所在的安全组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].multi_write
    boolean    **参数解释**：
    
    是否多主灾备任务，双主灾备场景下该值为true。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：多主灾备任务
    - false：非多主灾备任务
    
    **默认取值**：
    
    不涉及
  results.[N].support_ip_v6
    boolean    **参数解释**：
    
    是否支持IPv6。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：支持IPv6
    - false：不支持IPv6
    
    **默认取值**：
    
    不涉及
  results.[N].inherit_id
    string    **参数解释**：
    
    继承的任务ID，Oracle到Kafka链路时使用。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].gtid
    string    **参数解释**：
    
    断点的GTID（Global Transaction Identifier）集合，用于记录增量同步的断点位置。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].alarm_notify.subscriptions.[N].endpoints.[N]
    array<string>    **参数解释**：
    
    手机号或者邮箱列表，用于接收异常告警通知的联系方式。
    
    **约束限制**：
    
    - 最多支持10个。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].alarm_notify.subscriptions.[N].protocol
    string    **参数解释**：
    
    收件方式，指定异常告警的通知渠道。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - sms：短信
    - email：邮件
    
    **默认取值**：
    
    不涉及
  results.[N].alarm_notify.topic_name
    string    主题名称
  results.[N].alarm_notify.delay_time
    integer    订阅延迟时间
  results.[N].alarm_notify.rto_delay
    integer    rto延迟时间
  results.[N].alarm_notify.rpo_delay
    integer    rpo延迟时间
  results.[N].alarm_notify.alarm_to_user
    boolean    异常告警是否通知用户
  results.[N].incre_start_position
    string    **参数解释**：
    
    增量任务启动位点，标识增量同步起始的数据位置。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].is_multi_az
    boolean    **参数解释**：
    
    标识任务是否为跨可用区（AZ）部署的主备任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：跨AZ主备任务
    - false：非跨AZ任务
    
    **默认取值**：
    
    不涉及
  results.[N].az_name
    string    **参数解释**：
    
    迁移实例节点所在的可用区（AZ）名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].master_az
    string    **参数解释**：
    
    主备任务中主实例所在的可用区（AZ）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].slave_az
    string    **参数解释**：
    
    主备任务中备实例所在的可用区（AZ）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].node_role
    string    **参数解释**：
    
    任务主备角色，标识当前节点在主备任务中的角色。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].period_order.status
    string    订单状态
    INITIALIZATION：初始化，AWAITING_AUDIT：待审核，AWAITING_REFUND：待退款，PROCESSING：处理中，CANCELED：已取消，COMPLETED：已完成，AWAITING_PAID：待付款，AWAITING_APPROVE：待审批，UNORDERED：未下单，FROZEN_CAN_RENEW：冻结可续费，FROZEN_CAN_UNSUBSCRIBE：冻结可退订，FROZEN_POLICE：公安冻结，FROZEN_CAN_RENEW_FREE：冻结可续费 可结束，FROZEN_CAN_FREE：冻结可结束，LOCK_RESOURCE：限制资源锁定
  results.[N].period_order.order_id
    string    订单ID
  results.[N].period_order.charging_mode
    integer    计费模式
  results.[N].period_order.period_type
    integer    订购包周期类型
  results.[N].period_order.period_num
    integer    订购周期数
  results.[N].period_order.is_auto_renew
    integer    是否自动续费
  results.[N].period_order.eff_time
    string    资源生效时间（即资源创建时间）
  results.[N].period_order.exp_time
    string    到期时间
  results.[N].object_infos.[N].id
    string    type为database时，为库名；type为table或者view时，字段值参考示例
  results.[N].object_infos.[N].parent_id
    string    type为table或view时需要填写，为库名
  results.[N].object_infos.[N].type
    string    类型。
    table：表名，function：函数，database：SCHEMA，procedure：存储过程
  results.[N].object_infos.[N].name
    string    数据库对象名称，库名、表名、视图名
  results.[N].object_infos.[N].alias_name
    string    别名，映射的新名称
  results.[N].original_job_direction
    string    **参数解释**：
    
    任务创建时的初始方向，表示任务首次创建时配置的迁移方向，不会随灾备倒换而改变。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  results.[N].data_transformation.total_count
    integer    数据加工总数。
  results.[N].data_transformation.filter_conditions.[N].transformation_info.transformation_type
    string    - 生成加工规则值为contentConditionalFilter
    - 生成配置规则值为configConditionalFilter
  results.[N].data_transformation.filter_conditions.[N].transformation_info.value
    string    过滤条件，生成加工规则值为sql条件语句，生成配置规则值为config。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.db_table_name
    string    库名.表名。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.db_name
    string    库名。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.table_name
    string    表名。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.col_names
    string    列名。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.prim_key_or_index
    string    主键或唯一索引。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.indexs
    string    优化查询所需的索引。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].config_transformation.values
    string    过滤条件。长度限制256。
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].id
    string    数据库对象、数据库表名称和过滤类型名称，例如格式为db1-*-*-tb1-*-*---conditionFilter--。
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].data_transformation_type
    string    contentConditionalFilter：普通行过滤配置；
    configConditionalFilter：高级行过滤配置。
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].db_name
    string    库名称。
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].schema_name
    string    schema名称。
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].table_name
    string    表名称。
  results.[N].tags.[N].key
    string    标签key
    "key1" : "value1",
    "key2" : "value2"
  results.[N].tags.[N].value
    string    标签value
  results.[N].public_ip_list.[N].id
    string    **参数解释**：
    
    指定公网IP的ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].public_ip_list.[N].public_ip
    string    **参数解释**：
    
    指定公网IP地址。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].public_ip_list.[N].type
    string    **参数解释**：
    
    指定公网IP绑定任务的类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - master：主任务或单任务的公网IP
    - slave：备任务的公网IP
    
    **默认取值**：
    
    不涉及
  results.[N].bind_public_ip_state
    string    **参数解释**：
    
    公网IP绑定状态，标识是否成功绑定公网IP。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].children.[N].id
    string    子任务ID
  results.[N].children.[N].name
    string    子任务名称
  results.[N].is_open_fast_clean
    boolean    **参数解释**：
    
    是否开启云数据库RDS for MySQL或MariaDB的Binlog快速清理。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启Binlog快速清理
    - false：不开启Binlog快速清理
    
    **默认取值**：
    
    不涉及
  results.[N].job_kernel_direction
    string    **参数解释**：
    
    灾备任务内核方向。非倒换中与job_direction取值相同，倒换中与job_direction取值相反。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    
    **默认取值**：
    
    不涉及
  results.[N].sync_mode
    string    **参数解释**：
    
    同步任务的同步模式，指定数据同步的粒度级别。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - DB_LEVEL：库级同步
    - SCHEMA_LEVEL：schema级同步
    - TABLE_LEVEL：表级同步
    - FILE_IMPORT：文件导入
    - INSTANCE_LEVEL：实例级同步
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "results": [
    {
      "actual_start_time": "1608520069393",
      "az_code": "cn-north-4a",
      "create_time": "1608519469412",
      "db_use_type": "migration",
      "description": "",
      "id": "24834eb6-be30-464e-a299-f7aa730jb101",
      "inst_info": {
        "engine_type": "mysql",
        "inst_type": "high",
        "ip": "172.16.213.101",
        "public_ip": "******",
        "start_time": "0",
        "volume_size": 100
      },
      "is_open_fast_clean": true,
      "is_target_readonly": true,
      "job_direction": "up",
      "migrate_user": false,
      "name": "DRS-3999-lws",
      "need_restart": false,
      "object_switch": true,
      "original_job_direction": "up",
      "replace_definer": true,
      "schema_type": "Tungsten",
      "security_group_id": "d90c971b-4b9d-402c-9c59-5c239389b8dd",
      "source_endpoint": {
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "ip": "172.22.74.56",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "region": "cn-xianhz-1",
        "ssl_link": false
      },
      "speed_limit": [],
      "status": "STARTJOBING",
      "subnet_id": "f857d371-2f03-4622-85f6-2b7d42d0d82c",
      "support_ip_v6": false,
      "tags": [
        {
          "key1": "value1",
          "key2": "value2"
        }
      ],
      "target_endpoint": {
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "inst_id": "3ef57dbcc8db478a9e346d26ef2575bfin01",
        "inst_name": "rds-lws-target",
        "ip": "172.21.176.219",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "region": "cn-xianhz-1",
        "ssl_link": false,
        "subnet_id": "f857d371-2f03-4622-85f6-2b7d42d0d82c",
        "vpc_id": "0ff8df7b-f0e9-4b16-ac16-1db3dacb69e4"
      },
      "task_type": "FULL_INCR_TRANS",
      "update_time": "1608520068979",
      "vpc_id": "0ff8df7b-f0e9-4b16-ac16-1db3dacb69e4"
    },
    {
      "actual_start_time": "1608369232412",
      "az_code": "az2xahz",
      "create_time": "1608366204171",
      "data_transformation": {
        "filter_conditions": [
          {
            "object_infos": [
              {
                "data_transformation_type": "contentConditionalFilter",
                "db_name": "test02",
                "id": "test02-*-*-table02-*-*---conditionFilter--",
                "table_name": "table02"
              }
            ],
            "transformation_info": {
              "transformation_type": "contentConditionalFilter",
              "value": "id1\u003c1"
            }
          },
          {
            "config_transformation": {
              "col_names": "id",
              "db_name": "test02",
              "db_table_name": "test02.table01",
              "indexs": "id",
              "prim_key_or_index": "id",
              "table_name": "table01",
              "values": "id \u003c= 6"
            },
            "object_infos": [
              {
                "data_transformation_type": "configConditionalFilter",
                "db_name": "test02",
                "id": "test02-*-*-table01-*-*---configConditionFilter--",
                "table_name": "test01"
              }
            ],
            "transformation_info": {
              "transformation_type": "configConditionalFilter",
              "value": "config"
            }
          }
        ],
        "total_count": 2
      },
      "db_use_type": "migration",
      "description": "",
      "full_transfer_complete_time": "1608369510202",
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "inst_info": {
        "engine_type": "mysql",
        "inst_type": "high",
        "ip": "192.168.0.229",
        "public_ip": "******",
        "start_time": "0",
        "status": "ACTIVE",
        "volume_size": 100
      },
      "is_target_readonly": true,
      "job_direction": "up",
      "migrate_user": false,
      "name": "DRS-0042",
      "need_restart": false,
      "object_switch": false,
      "original_job_direction": "up",
      "replace_definer": true,
      "schema_type": "Tungsten",
      "security_group_id": "d90c971b-4b9d-402c-9c59-5c239389b8dd",
      "source_endpoint": {
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "ip": "192.168.0.27",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "region": "cn-xianhz-1",
        "ssl_link": false
      },
      "speed_limit": [],
      "status": "CONFIGURATION",
      "subnet_id": "352ad828-3467-4f03-987a-c55a5a9dd417",
      "support_ip_v6": false,
      "tags": [
        {
          "key1": "value1",
          "key2": "value2"
        }
      ],
      "target_endpoint": {
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "inst_id": "e05a3679efe241d8b5dee80b17c1a863in01",
        "inst_name": "rds-1417-lxl",
        "ip": "192.168.0.131",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "region": "cn-xianhz-1",
        "ssl_link": false,
        "subnet_id": "352ad828-3467-4f03-987a-c55a5a9dd417",
        "vpc_id": "65f0391c-0582-44a6-aa50-248f97ed82e1"
      },
      "task_type": "FULL_INCR_TRANS",
      "update_time": "1608517066434",
      "vpc_id": "65f0391c-0582-44a6-aa50-248f97ed82e1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
