# ListDatasources

查询数据源

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    optional    string    query    集成应用ID
  --custom_plugin_id
    optional    string    query    连接器ID
  --datasource_type
    optional    string    query    数据源类型
    - DWS
    - MYSQL
    - KAFKA
    - API
    - OBS
    - SAP
    - MRSHBASE
    - MRSHDFS
    - MRSHIVE
    - WEBSOCKET
    - SQLSERVER
    - ORACLE
    - POSTGRESQL
    - REDIS
    - MONGODB
    - DIS
    - HL7
    - RABBITMQ
    - SNMP
    - IBMMQ
    - CUSTOMIZED (自定义类型)
    - ACTIVEMQ
    - ARTEMISMQ
    - FTP
    - HIVE
    - HANA
    - FIKAFKA
    - MRSKAFKA
    - FIHDFS
    - FIHIVE
    - GAUSS200
    - GAUSS100
    - LDAP
    - DB2
    - TAURUS
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --name
    optional    string    query    数据源名称,支持模糊匹配
  --offset
    optional    integer    query    分页查询，分页的偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --sort_field
    optional    string    query    排序字段（CREATED_DATE）
  --sort_type
    optional    string    query    查询数据源排序的类型，增序还是降序，可为空
```

## 请求示例

1. 执行 `hcloud ROMA ListDatasources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListDatasources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "custom_plugin_id": "value",
    "datasource_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

```bash
hcloud ROMA ListDatasources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    返回所有满足条件的对象个数
  size
    integer    返回对象的大小
  entities.[N].datasource_id
    string    数据源ID
  entities.[N].datasource_name
    string    数据源名称
  entities.[N].datasource_type
    string    数据源类型
    - DWS
    - MYSQL
    - KAFKA
    - API
    - OBS
    - SAP
    - MRSHBASE
    - MRSHDFS
    - MRSHIVE
    - WEBSOCKET
    - SQLSERVER
    - ORACLE
    - POSTGRESQL
    - REDIS
    - MONGODB
    - DIS
    - HL7
    - RABBITMQ
    - SNMP
    - IBMMQ
    - CUSTOMIZED (自定义类型)
    - ACTIVEMQ
    - ARTEMISMQ
    - FTP
    - HIVE
    - HANA
    - FIKAFKA
    - MRSKAFKA
    - FIHDFS
    - FIHIVE
    - GAUSS200
    - GAUSS100
    - LDAP
    - DB2
    - TAURUS
  entities.[N].vpc_id
    string    数据源所属虚拟私有云VpcId
  entities.[N].app_id
    string    数据源所属应用ID
  entities.[N].app_name
    string    数据源所属应用名称
  entities.[N].instance_id
    string    数据源所属实例Id
  entities.[N].create_time
    integer    数据源创建时间
  entities.[N].update_time
    integer    数据源修改时间
  entities.[N].custom_plugin_id
    string    数据源所属连接器Id
  entities.[N].content.gauss100_version
    string    gauss100的版本号
    - V100R003C20
    - V300R001C00
  entities.[N].content.host
    string    主机IP地址
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ类型时需要配置。
    - 数据源为MYSQL、ORACLE、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置。
    - 数据源为HL7类型且作为目标端（position为target）时需要配置。
    - 初始值为空，配置任务启动后生成host
  entities.[N].content.port
    string    端口，端口号为0到65535
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ，obs类型时需要配置，
    - 数据源为MYSQL、ORACLE、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置，
    - 数据源为HL7类型且作为目标端（position为target）时需要配置
  entities.[N].content.database_name
    string    数据库名称
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ，obs类型时需要配置，
    - 数据源为MYSQL、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置，
    - 数据源为ORACLE类型且mode为（default、multiAddress）时需要配置
  entities.[N].content.redis_database
    string    REDIS数据源类型配置，数据库编号, 纯数字编码
  entities.[N].content.user_name
    string    访问服务的用户名
    - 数据源为MYSQL、DWS、FTP、ORACLE、MONGODB、HANA、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ACTIVEMQ、ARTEMISMQ、POSTGRESQL、RABBITMQ、SAP、IBMMQ、HIVE类型时需要配置
    - 数据源为WEBSOCKET类型，认证方式（basicauth）时需要配置
    - 数据源为LDAP，安全认证类型（security_auth_type）为simple时需要配置
  entities.[N].content.password
    string    访问服务的密码
    - 数据源为MYSQL、DWS、FTP、ORACLE、MONGODB、HANA、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ACTIVEMQ、ARTEMISMQ、POSTGRESQL、RABBITMQ、SAP、IBMMQ、HIVE类型时需要配置
    - 数据源为WEBSOCKET，且认证方式（basicauth）时需要配置
    - 数据源为LDAP，且安全认证类型（security_auth_type）为simple时需要配置
  entities.[N].content.mode
    string    数据源连接模式
    - 数据源为DWS、MONGODB、REDIS、HANA时配置默认，
    - 数据源为MYSQL、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、POSTGRESQL、HIVE时配置（default,professional），
    - 数据源为ORACLE时配置专有的模式multiAddress
    - default (默认模式)
    - professional (专业模式)
    - multiAddress (多地址)
  entities.[N].content.cdc_mode
    string    cdc模式，只有组合任务使用
  entities.[N].content.multi_oracle_address.[N].oracle_address
    string    ORACLE地址
  entities.[N].content.multi_oracle_address.[N].oracle_port
    string    ORACLE端口
  entities.[N].content.oracle_service_name
    string    ORACLE集群服务名
  entities.[N].content.ftp_connect_mode
    string    访问FTP服务的连接模式
    - active (主动模式)
    - passive (被动模式)
  entities.[N].content.ftp_protocol
    string    访问FTP服务协议类型
    - sftp
    - ftp
  entities.[N].content.address
    string    地址
    - OBS (obs远端地址，obs数据源使用)
    - MONGODB (MONGODB数据源类型主机IP地址，多个IP:PORT, 使用","隔开)
    - REDIS (redis服务地址，多个IP:PORT, 使用","隔开)
  entities.[N].content.ak
    string    Access Key ID
    - 数据源为OBS，DIS类型时需要配置
  entities.[N].content.sk
    string    Secret Access Key
    - 数据源为OBS，DIS类型时需要配置
  entities.[N].content.bucket_name
    string    桶名称，数据源为OBS时需要配置
  entities.[N].content.https
    boolean    是否使用https, 数据源为OBS时需要配置，一般默认使用
  entities.[N].content.url
    string    连接字符串，访问url
    - 数据源为API、LDAP、WEBSOCKE类型时需要配置，
    - 数据源为MYSQL、ORACLE、DB2、GAUSS200、GAUSS100、TAURUS、POSTGRESQL，且mode配置为professional专业时需要配置
  entities.[N].content.api_method
    string    访问API请求方式
    - POST
    - PUT
    - DELETE
    - PATCH
    - GET
  entities.[N].content.auth_method
    string    访问WEBSOCKET服务的认证方式
    - none
    - basicauth
  entities.[N].content.api_auth_detail.auth_method
    string    访问API服务的认证方式
    - none
    - basicauth
    - oauth2.0
    - hmac
    - secret
    - md5
    - apiGateway
    - keyTop
    - hikVision
    - huaweiNetworkManagement
    - liHe
  entities.[N].content.api_auth_detail.app_auth_type
    string    访问API服务的APP认证方式，认证方式为（apiGateway）时填写
    - default
    - secret
    - jwt
  entities.[N].content.api_auth_detail.user_name
    string    访问API服务的用户名
    - 认证方式为（lihe、huaweiNetworkManagement、basicauth）时填写
  entities.[N].content.api_auth_detail.password
    string    访问API服务的密码
    - 认证方式为（lihe、huaweiNetworkManagement、basicauth、secret、md5、hmac）时填写
  entities.[N].content.api_auth_detail.app_key
    string    访问API服务的AppKey
    - 认证方式为（apiGateway、oauth2.0）时填写
  entities.[N].content.api_auth_detail.app_secret
    string    访问API服务的AppSecret
    - 认证方式为（apiGateway、oauth2.0）时填写
  entities.[N].content.api_auth_detail.secret
    string    访问API服务的Secret
    - 认证方式为（KeyTop、HikVision、Secret、HMAC、MD5）时填写
  entities.[N].content.api_auth_detail.alt_ip
    string    访问API服务的备用IP
    - 认证方式为（HuaweiNetworkManagement）时填写
  entities.[N].content.api_auth_detail.access_token_url
    string    访问API服务的AccessTokenUrl
    - 认证方式为（liHe、oauth2.0 huaweiNetworkManagement）时填写
  entities.[N].content.api_auth_detail.client_id
    string    访问API服务的客户端标识
    - 认证方式为Oauth2时填写
  entities.[N].content.api_auth_detail.client_secret
    string    访问API服务的客户端密钥
    - 认证方式为Oauth2时填写
  entities.[N].content.api_auth_detail.scope
    string    访问API服务的Scope
    - 认证方式为（LiHe、Oauth2）时填写
  entities.[N].content.api_auth_detail.authorization
    string    访问API服务的Authorization
    - 认证方式为（LiHe）时填写
  entities.[N].content.api_auth_detail.grant_type
    string    访问API服务的授权类型
    - 认证方式为（LiHe、Oauth2）时填写
    - client_credentials （oauth2.0使用）
  entities.[N].content.broker
    string    KAFKA、ACTIVEMQ的服务器地址，多个IP:PORT, 使用","分隔
  entities.[N].content.ssl
    boolean    是否开启SSL认证
    - 连接MQS内网地址时，若MQS开启了SSL，请选择“是”
  entities.[N].content.ssl_enable
    boolean    是否开启SSL认证
    - 数据源为KAFKA时需要配置，连接MQS内网地址时，若MQS同时开启了SSL与VPC内网明文访问，请选择“否”
    - 数据源为ARTEMISMQ、ACTIVEMQ、RABBITMQ、IBMMQ时需要配置，
    - 数据源为HL7时且作为源端时需要配置
  entities.[N].content.ssl_username
    string    SSL用户名/应用Key
    - 数据源为KAFKA且开启SSL认证时需要配置
  entities.[N].content.ssl_password
    string    SSL密码/应用Secret
    - 数据源为KAFKA且开启SSL认证时需要配置
  entities.[N].content.mongodb_auth_source
    string    MONGODB认证源
  entities.[N].content.mongodb_cluster_enable
    boolean    MONGODB集群模式
    - true (集群模式)
    - false （非集群模式）
  entities.[N].content.mongodb_replica_set
    string    MONGODB副本集
    当MONGODB为非集群模式时配置
  entities.[N].content.encoding
    string    编码格式
    - 数据源为GAUSS200、GAUSS100、POSTGRESQL类型时配置"big5"，
    - 数据源为MYSQL、TAURUS类型且mode为default时配置
  entities.[N].content.mysql_timeout
    integer    MYSQL连接超时时间（秒）
  entities.[N].content.trust_store_password
    string    公钥库密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置
    - 数据源类为HL7且HL7为目标端（position为target）时，并且开启SSL认证时需要配置
  entities.[N].content.trust_store
    string    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置，公钥库密码
    - 数据源类型为HL7且为目标端（position为target），并且开启SSL认证时需要配置，公钥库密码
  entities.[N].content.trust_store_file_type
    string    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置，公钥库密码
    - 数据源类型为HL7且为目标端（position为target），并且开启SSL认证时需要配置，公钥库密码
  entities.[N].content.ssl_auth_method
    string    数据源类型为ACTIVEMQ、ARTEMISMQ且开启SSL认证时需要配置
    - one-way (单向认证)
    - two-way (双向认证)
  entities.[N].content.key_store
    string    私钥库文件内容，
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源类型HL7且为源端（position为source），并且开启SSL认证时需要配置
  entities.[N].content.key_store_file_type
    string    私钥库文件类型
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
  entities.[N].content.key_store_password
    string    私钥库密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源为HL7类型，为源端（position为source）并且开启SSL认证时需要配置
  entities.[N].content.key_store_key_password
    string    私钥库私钥密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源为HL7类型，为源端（position为source）并且开启SSL认证时需要配置
  entities.[N].content.dis_tunnel_name
    string    DIS通道名称
  entities.[N].content.dis_data_type
    string    DIS数据类别
    - JSON
  entities.[N].content.dis_setting_type
    string    DIS配置类别
    - senior (高级)
    - basic (基础)
  entities.[N].content.dis_endpoint
    string    DIS Endpoint，当setting_type为senior时填写
  entities.[N].content.dis_region
    string    DIS Region，当setting_type为senior时填写
  entities.[N].content.dis_source_project_id
    string    DIS源端项目id，当setting_type为senior时填写
  entities.[N].content.hl7_position
    string    HL7数据源方向
    - source (源端)
    - target (目标端)
  entities.[N].content.hl7_whitelist_enable
    boolean    HL7是否开启白名单设置
  entities.[N].content.hl7_whitelist
    string    HL7白名单
    - 允许同步数据到源端HL7的服务器地址，当HL7为源端（position为source）并且开启白名单设置(open_whitelist为true)时填写
  entities.[N].content.ldap_security_auth_type
    string    LDAP安全认证类型
  entities.[N].content.rabbitmq_virtual_host
    string    RABBITMQ虚拟主机
  entities.[N].content.rabbitmq_ssl_protocol
    string    RABBITMQ SSL认证协议
    - TLS
  entities.[N].content.sap_client
    string    SAP客户端号
  entities.[N].content.sap_sysnr
    string    SAP实例编号
  entities.[N].content.snmp_network_protocol
    string    SNMP网络协议
    - udp
    - tcp
  entities.[N].content.snmp_version
    integer    SNMP版本号
  entities.[N].content.snmp_community
    string    SNMP团体名，用于访问SNMP管理代理的身份认证，相当于访问密码
  entities.[N].content.ibmmq_ccs_id
    string    IBMMQ字符集标识
  entities.[N].content.ibmmq_queue_manager
    string    IBMMQ队列管理器
  entities.[N].content.ibmmq_channel
    string    IBMMQ通道名称
  entities.[N].content.ibmmq_cipher_suite
    string    IBMMQ密钥算法套件
  entities.[N].content.hdfs_path
    string    HDFS URL
    - 数据源为MRSHIVE、MRSHDFS、FIHDFS、FIHIVE类型时配置
    - fihadfs (/fdi/autotest)
  entities.[N].content.principal_name
    string    机机交互用户名
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  entities.[N].content.config_file_name
    string    - 用户认证文件，文件获取方式参考《ROMA Connect API参考》的“附录>获取数据源配置文件”章节
    - 将获取到的文件打包成zip文件，文件名配置在config_file_name中，内容以BASE64编码形式放到config_file_content。
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  entities.[N].content.config_file_content
    string    - 用户认证文件内容，config_file_name对应的文件内容BASE64编码
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  entities.[N].content.connection_instance_id
    string    连接器实例ID，连接器发布后对应的实例ID
  entities.[N].content.connector_params
    object    连接器对应的数据源参数，值按实际填写
  entities.[N].description
    string    数据源描述
  entities.[N].app_permission.[N]
    array<string>    集成应用权限信息
    - read (读权限)
    - access (调用权限)
    - delete (删除权限)
    - modify (修改权限)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
