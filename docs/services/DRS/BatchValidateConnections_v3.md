# BatchValidateConnections

批量测试连接。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-connection`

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
  --jobs.[N].db_password
    required    string    body    **参数解释**：
    
    数据库密码，用于连接数据库的认证密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].db_type
    required    string    body    **参数解释**：
    
    数据库类型，标识源库或目标库的数据库引擎种类。
    
    **约束限制**：
    
    不涉及。
    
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
  --jobs.[N].db_user
    required    string    body    **参数解释**：
    
    数据库帐号，用于连接数据库的用户名。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].end_point_type
    required    string    body    **参数解释**：
    
    数据库端点类型，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    so
  --jobs.[N].id
    required    string    body    **参数解释**：
    
    DRS任务ID，用于唯一标识一个数据复制任务，可从任务列表或任务详情页面获取。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ip
    required    string    body    **参数解释**：
    
    数据库IP地址，用于指定连接数据库的服务器地址。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].net_type
    required    string    body    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  --jobs.[N].customized_dns.dns_ip
    optional    string    body    **参数解释**：
    
    设置客户自定义DNS IP地址。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].customized_dns.is_set_dns
    optional    boolean    body    **参数解释**：
    
    是否设置客户自定义DNS。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置客户自定义DNS
    - false：不设置客户自定义DNS
    
    **默认取值**：
    
    不涉及
  --jobs.[N].customized_dns.set_dns_action
    optional    string    body    **参数解释**：
    
    设置客户自定义DNS的行为。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - add：新增客户自定义DNS IP
    - keep：保持客户自定义DNS IP
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）
    
    **默认取值**：
    
    不涉及
  --jobs.[N].db_name
    optional    string    body    **参数解释**：
    
    数据库名称，Oracle场景下为serviceName。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].db_port
    optional    integer    body    **参数解释**：
    
    数据库端口号，用于指定连接数据库的服务端口。
    
    **约束限制**：
    
    - db_type为MongoDB、DDS时端口必填取值为0。
    - db_type为Oracle时为必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].inst_id
    optional    string    body    **参数解释**：
    
    RDS实例ID，用于标识华为云RDS数据库实例。
    
    **约束限制**：
    
    - 数据库为RDS实例时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.delegation_tokens
    optional    boolean    body    **参数解释**：
    
    是否为委托令牌鉴权。
    
    **约束限制**：
    
    - 安全协议为SASL_SSL和SASL_PLAINTEXT时，SASL机制选择SCRAM-SHA-256或者SCRAM-SHA-512时生效。
    
    **取值范围**：
    
    - true：使用委托令牌鉴权
    - false：不使用委托令牌鉴权
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.enable_key_store
    optional    boolean    body    **参数解释**：
    
    是否开启SSL双向认证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：开启SSL双向认证
    - false：不开启SSL双向认证
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.endpoint_algorithm
    optional    string    body    **参数解释**：
    
    主机名端点识别算法，指定通过服务端证书验证服务端主机名的端点识别算法，对应Kafka字段：ssl.endpoint.identification.algorithm。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不填表示禁用主机名验证
  --jobs.[N].kafka_security_config.key_password
    optional    string    body    **参数解释**：
    
    Keystore私钥密码，对应Kafka字段：ssl.key.password。
    
    **约束限制**：
    
    - 开启SSL双向认证时，set_private_key_password为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.key_store_key
    optional    string    body    **参数解释**：
    
    Keystore证书。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.key_store_key_name
    optional    string    body    **参数解释**：
    
    Keystore证书名称。
    
    **约束限制**：
    
    - 开启SSL双向认证时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.key_store_password
    optional    string    body    **参数解释**：
    
    Keystore证书密码，对应Kafka字段：ssl.keystore.password。
    
    **约束限制**：
    
    - 证书设置了密码时需要。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.sasl_mechanism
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
  --jobs.[N].kafka_security_config.set_private_key_password
    optional    boolean    body    **参数解释**：
    
    是否设置Keystore私钥密码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：设置Keystore私钥密码
    - false：不设置Keystore私钥密码
    
    **默认取值**：
    
    false
  --jobs.[N].kafka_security_config.trust_store_key
    optional    string    body    **参数解释**：
    
    安全证书base64转码后的值。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.trust_store_key_name
    optional    string    body    **参数解释**：
    
    证书名称。
    
    **约束限制**：
    
    - 安全协议为SSL、SASL_SSL时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.trust_store_password
    optional    string    body    **参数解释**：
    
    证书密码。
    
    **约束限制**：
    
    - 证书设置了密码时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].kafka_security_config.type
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
  --jobs.[N].project_id
    optional    string    body    **参数解释**：
    
    数据库实例所在Region的项目ID，数据库为云上实例时填写数据库实例所在Region下的项目ID，否则填写当前任务所在Region下的项目ID。获取方法请参见获取项目ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].region
    optional    string    body    **参数解释**：
    
    RDS实例所在区域，用于标识数据库实例的地理区域。
    
    **约束限制**：
    
    - 数据库为RDS实例时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ssl_cert_check_sum
    optional    string    body    **参数解释**：
    
    SSL证书内容checksum值，获取SSL证书后将内容经过SHA256加密后的值，后端校验用。
    
    **约束限制**：
    
    - ssl_link为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ssl_cert_key
    optional    string    body    **参数解释**：
    
    SSL证书内容，获取SSL证书后将内容通过BASE64加密后所得的字符串。
    
    **约束限制**：
    
    - ssl_link为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ssl_cert_name
    optional    string    body    **参数解释**：
    
    SSL证书名字。
    
    **约束限制**：
    
    - ssl_link为true时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ssl_cert_password
    optional    string    body    **参数解释**：
    
    SSL证书密码。
    
    **约束限制**：
    
    - 证书文件后缀为.p12时需要填写密码。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].ssl_link
    optional    boolean    body    **参数解释**：
    
    是否使用SSL安全连接，指定数据库连接是否启用SSL加密传输。
    
    **约束限制**：
    
    - 该参数为true时，需填写SSL证书相关信息参数。
    
    **取值范围**：
    
    - true：使用SSL安全连接
    - false：不使用SSL安全连接
    
    **默认取值**：
    
    不涉及
  --jobs.[N].subnet_id
    optional    string    body    **参数解释**：
    
    子网ID，用于标识数据库所在的子网。
    
    **约束限制**：
    
    - 网络类型为VPC时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --jobs.[N].vpc_id
    optional    string    body    **参数解释**：
    
    虚拟私有云ID，用于标识数据库所在的VPC。
    
    **约束限制**：
    
    - 网络类型为VPC时必填。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS BatchValidateConnections/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchValidateConnections/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "customized_dns": {
          "dns_ip": "value",
          "is_set_dns": true,
          "set_dns_action": "value"
        },
        "db_name": "value",
        "db_password": "value",
        "db_port": 1,
        "db_type": "value",
        "db_user": "value",
        "end_point_type": "value",
        "id": "value",
        "inst_id": "value",
        "ip": "value",
        "kafka_security_config": {
          "delegation_tokens": true,
          "enable_key_store": true,
          "endpoint_algorithm": "value",
          "key_password": "value",
          "key_store_key": "value",
          "key_store_key_name": "value",
          "key_store_password": "value",
          "sasl_mechanism": "value",
          "set_private_key_password": true,
          "trust_store_key": "value",
          "trust_store_key_name": "value",
          "trust_store_password": "value",
          "type": "value"
        },
        "net_type": "value",
        "project_id": "value",
        "region": "value",
        "ssl_cert_check_sum": "value",
        "ssl_cert_key": "value",
        "ssl_cert_name": "value",
        "ssl_cert_password": "value",
        "ssl_link": true,
        "subnet_id": "value",
        "vpc_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchValidateConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    测试结果状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：成功
    - false：失败
    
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
  results.[N].success
    boolean    **参数解释**：
    
    操作是否成功，标识测试连接操作的执行结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：操作成功
    - false：操作失败
    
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

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "status": "success",
      "success": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
