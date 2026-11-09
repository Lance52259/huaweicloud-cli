# UpdateDatasourceInfo

修改数据源

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources/{{datasource_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_id
    required    string    path    数据源ID
  --instance_id
    required    string    path    实例ID
  --app_id
    required    string    body    数据源所属应用ID
  --datasource_name
    required    string    body    数据源名称，数据源名称不能包含&、<、>、"、'、(、) ，长度为1~255字符
  --datasource_type
    required    string    body    数据源类型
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
  --content.address
    optional    string    body    地址
    - OBS (obs远端地址，obs数据源使用)
    - MONGODB (MONGODB数据源类型主机IP地址，多个IP:PORT, 使用","隔开)
    - REDIS (redis服务地址，多个IP:PORT, 使用","隔开)
  --content.ak
    optional    string    body    Access Key ID
    - 数据源为OBS，DIS类型时需要配置
  --content.api_auth_detail.access_token_url
    optional    string    body    访问API服务的AccessTokenUrl
    - 认证方式为（liHe、oauth2.0 huaweiNetworkManagement）时填写
  --content.api_auth_detail.alt_ip
    optional    string    body    访问API服务的备用IP
    - 认证方式为（HuaweiNetworkManagement）时填写
  --content.api_auth_detail.app_auth_type
    optional    string    body    访问API服务的APP认证方式，认证方式为（apiGateway）时填写
    - default
    - secret
    - jwt
  --content.api_auth_detail.app_key
    optional    string    body    访问API服务的AppKey
    - 认证方式为（apiGateway、oauth2.0）时填写
  --content.api_auth_detail.app_secret
    optional    string    body    访问API服务的AppSecret
    - 认证方式为（apiGateway、oauth2.0）时填写
  --content.api_auth_detail.auth_method
    optional    string    body    访问API服务的认证方式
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
  --content.api_auth_detail.authorization
    optional    string    body    访问API服务的Authorization
    - 认证方式为（LiHe）时填写
  --content.api_auth_detail.client_id
    optional    string    body    访问API服务的客户端标识
    - 认证方式为Oauth2时填写
  --content.api_auth_detail.client_secret
    optional    string    body    访问API服务的客户端密钥
    - 认证方式为Oauth2时填写
  --content.api_auth_detail.grant_type
    optional    string    body    访问API服务的授权类型
    - 认证方式为（LiHe、Oauth2）时填写
    - client_credentials （oauth2.0使用）
  --content.api_auth_detail.password
    optional    string    body    访问API服务的密码
    - 认证方式为（lihe、huaweiNetworkManagement、basicauth、secret、md5、hmac）时填写
  --content.api_auth_detail.scope
    optional    string    body    访问API服务的Scope
    - 认证方式为（LiHe、Oauth2）时填写
  --content.api_auth_detail.secret
    optional    string    body    访问API服务的Secret
    - 认证方式为（KeyTop、HikVision、Secret、HMAC、MD5）时填写
  --content.api_auth_detail.user_name
    optional    string    body    访问API服务的用户名
    - 认证方式为（lihe、huaweiNetworkManagement、basicauth）时填写
  --content.api_method
    optional    string    body    访问API请求方式
    - POST
    - PUT
    - DELETE
    - PATCH
    - GET
  --content.auth_method
    optional    string    body    访问WEBSOCKET服务的认证方式
    - none
    - basicauth
  --content.broker
    optional    string    body    KAFKA、ACTIVEMQ的服务器地址，多个IP:PORT, 使用","分隔
  --content.bucket_name
    optional    string    body    桶名称，数据源为OBS时需要配置
  --content.cdc_mode
    optional    string    body    cdc模式，只有组合任务使用
  --content.config_file_content
    optional    string    body    - 用户认证文件内容，config_file_name对应的文件内容BASE64编码
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  --content.config_file_name
    optional    string    body    - 用户认证文件，文件获取方式参考《ROMA Connect API参考》的“附录>获取数据源配置文件”章节
    - 将获取到的文件打包成zip文件，文件名配置在config_file_name中，内容以BASE64编码形式放到config_file_content。
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  --content.connection_instance_id
    optional    string    body    连接器实例ID，连接器发布后对应的实例ID
  --content.connector_params
    optional    object    body    连接器对应的数据源参数，值按实际填写
  --content.database_name
    optional    string    body    数据库名称
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ，obs类型时需要配置，
    - 数据源为MYSQL、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置，
    - 数据源为ORACLE类型且mode为（default、multiAddress）时需要配置
  --content.dis_data_type
    optional    string    body    DIS数据类别
    - JSON
  --content.dis_endpoint
    optional    string    body    DIS Endpoint，当setting_type为senior时填写
  --content.dis_region
    optional    string    body    DIS Region，当setting_type为senior时填写
  --content.dis_setting_type
    optional    string    body    DIS配置类别
    - senior (高级)
    - basic (基础)
  --content.dis_source_project_id
    optional    string    body    DIS源端项目id，当setting_type为senior时填写
  --content.dis_tunnel_name
    optional    string    body    DIS通道名称
  --content.encoding
    optional    string    body    编码格式
    - 数据源为GAUSS200、GAUSS100、POSTGRESQL类型时配置"big5"，
    - 数据源为MYSQL、TAURUS类型且mode为default时配置
  --content.ftp_connect_mode
    optional    string    body    访问FTP服务的连接模式
    - active (主动模式)
    - passive (被动模式)
  --content.ftp_protocol
    optional    string    body    访问FTP服务协议类型
    - sftp
    - ftp
  --content.gauss100_version
    optional    string    body    gauss100的版本号
    - V100R003C20
    - V300R001C00
  --content.hdfs_path
    optional    string    body    HDFS URL
    - 数据源为MRSHIVE、MRSHDFS、FIHDFS、FIHIVE类型时配置
    - fihadfs (/fdi/autotest)
  --content.hl7_position
    optional    string    body    HL7数据源方向
    - source (源端)
    - target (目标端)
  --content.hl7_whitelist
    optional    string    body    HL7白名单
    - 允许同步数据到源端HL7的服务器地址，当HL7为源端（position为source）并且开启白名单设置(open_whitelist为true)时填写
  --content.hl7_whitelist_enable
    optional    boolean    body    HL7是否开启白名单设置
  --content.host
    optional    string    body    主机IP地址
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ类型时需要配置。
    - 数据源为MYSQL、ORACLE、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置。
    - 数据源为HL7类型且作为目标端（position为target）时需要配置。
    - 初始值为空，配置任务启动后生成host
  --content.https
    optional    boolean    body    是否使用https, 数据源为OBS时需要配置，一般默认使用
  --content.ibmmq_ccs_id
    optional    string    body    IBMMQ字符集标识
  --content.ibmmq_channel
    optional    string    body    IBMMQ通道名称
  --content.ibmmq_cipher_suite
    optional    string    body    IBMMQ密钥算法套件
  --content.ibmmq_queue_manager
    optional    string    body    IBMMQ队列管理器
  --content.key_store
    optional    string    body    私钥库文件内容，
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源类型HL7且为源端（position为source），并且开启SSL认证时需要配置
  --content.key_store_file_type
    optional    string    body    私钥库文件类型
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
  --content.key_store_key_password
    optional    string    body    私钥库私钥密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源为HL7类型，为源端（position为source）并且开启SSL认证时需要配置
  --content.key_store_password
    optional    string    body    私钥库密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源为HL7类型，为源端（position为source）并且开启SSL认证时需要配置
  --content.ldap_security_auth_type
    optional    string    body    LDAP安全认证类型
  --content.mode
    optional    string    body    数据源连接模式
    - 数据源为DWS、MONGODB、REDIS、HANA时配置默认，
    - 数据源为MYSQL、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、POSTGRESQL、HIVE时配置（default,professional），
    - 数据源为ORACLE时配置专有的模式multiAddress
    - default (默认模式)
    - professional (专业模式)
    - multiAddress (多地址)
  --content.mongodb_auth_source
    optional    string    body    MONGODB认证源
  --content.mongodb_cluster_enable
    optional    boolean    body    MONGODB集群模式
    - true (集群模式)
    - false （非集群模式）
  --content.mongodb_replica_set
    optional    string    body    MONGODB副本集
    当MONGODB为非集群模式时配置
  --content.multi_oracle_address.[N].oracle_address
    optional    string    body    ORACLE地址
  --content.multi_oracle_address.[N].oracle_port
    optional    string    body    ORACLE端口
  --content.mysql_timeout
    optional    integer    body    MYSQL连接超时时间（秒）
  --content.oracle_service_name
    optional    string    body    ORACLE集群服务名
  --content.password
    optional    string    body    访问服务的密码
    - 数据源为MYSQL、DWS、FTP、ORACLE、MONGODB、HANA、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ACTIVEMQ、ARTEMISMQ、POSTGRESQL、RABBITMQ、SAP、IBMMQ、HIVE类型时需要配置
    - 数据源为WEBSOCKET，且认证方式（basicauth）时需要配置
    - 数据源为LDAP，且安全认证类型（security_auth_type）为simple时需要配置
  --content.port
    optional    string    body    端口，端口号为0到65535
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ，obs类型时需要配置，
    - 数据源为MYSQL、ORACLE、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置，
    - 数据源为HL7类型且作为目标端（position为target）时需要配置
  --content.principal_name
    optional    string    body    机机交互用户名
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  --content.rabbitmq_ssl_protocol
    optional    string    body    RABBITMQ SSL认证协议
    - TLS
  --content.rabbitmq_virtual_host
    optional    string    body    RABBITMQ虚拟主机
  --content.redis_database
    optional    string    body    REDIS数据源类型配置，数据库编号, 纯数字编码
  --content.sap_client
    optional    string    body    SAP客户端号
  --content.sap_sysnr
    optional    string    body    SAP实例编号
  --content.sk
    optional    string    body    Secret Access Key
    - 数据源为OBS，DIS类型时需要配置
  --content.snmp_community
    optional    string    body    SNMP团体名，用于访问SNMP管理代理的身份认证，相当于访问密码
  --content.snmp_network_protocol
    optional    string    body    SNMP网络协议
    - udp
    - tcp
  --content.snmp_version
    optional    integer    body    SNMP版本号
  --content.ssl
    optional    boolean    body    是否开启SSL认证
    - 连接MQS内网地址时，若MQS开启了SSL，请选择“是”
  --content.ssl_auth_method
    optional    string    body    数据源类型为ACTIVEMQ、ARTEMISMQ且开启SSL认证时需要配置
    - one-way (单向认证)
    - two-way (双向认证)
  --content.ssl_enable
    optional    boolean    body    是否开启SSL认证
    - 数据源为KAFKA时需要配置，连接MQS内网地址时，若MQS同时开启了SSL与VPC内网明文访问，请选择“否”
    - 数据源为ARTEMISMQ、ACTIVEMQ、RABBITMQ、IBMMQ时需要配置，
    - 数据源为HL7时且作为源端时需要配置
  --content.ssl_password
    optional    string    body    SSL密码/应用Secret
    - 数据源为KAFKA且开启SSL认证时需要配置
  --content.ssl_username
    optional    string    body    SSL用户名/应用Key
    - 数据源为KAFKA且开启SSL认证时需要配置
  --content.trust_store
    optional    string    body    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置，公钥库密码
    - 数据源类型为HL7且为目标端（position为target），并且开启SSL认证时需要配置，公钥库密码
  --content.trust_store_file_type
    optional    string    body    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置，公钥库密码
    - 数据源类型为HL7且为目标端（position为target），并且开启SSL认证时需要配置，公钥库密码
  --content.trust_store_password
    optional    string    body    公钥库密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置
    - 数据源类为HL7且HL7为目标端（position为target）时，并且开启SSL认证时需要配置
  --content.url
    optional    string    body    连接字符串，访问url
    - 数据源为API、LDAP、WEBSOCKE类型时需要配置，
    - 数据源为MYSQL、ORACLE、DB2、GAUSS200、GAUSS100、TAURUS、POSTGRESQL，且mode配置为professional专业时需要配置
  --content.user_name
    optional    string    body    访问服务的用户名
    - 数据源为MYSQL、DWS、FTP、ORACLE、MONGODB、HANA、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ACTIVEMQ、ARTEMISMQ、POSTGRESQL、RABBITMQ、SAP、IBMMQ、HIVE类型时需要配置
    - 数据源为WEBSOCKET类型，认证方式（basicauth）时需要配置
    - 数据源为LDAP，安全认证类型（security_auth_type）为simple时需要配置
  --description
    optional    string    body    数据源描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA UpdateDatasourceInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateDatasourceInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "9dbd2cd2-9622-4a1b-ad47-31018cf44cbd",
    "content": {
      "address": "obs.sz-iep-1.hcs80-iep.com",
      "ak": "string",
      "api_auth_detail": {
        "access_token_url": "https://8af8c5285f724203ac676134dfca1716.apic.cn-north-7.huaweicloudapis.com/testvmall",
        "alt_ip": "**.***.***.**",
        "app_auth_type": "default",
        "app_key": "44f7ba81-18cb-430e-9815-aca2526da72f",
        "app_secret": "***",
        "auth_method": "apiGateway",
        "authorization": "hryrtrgrgrgrg",
        "client_id": "deeeeeeee",
        "client_secret": "deeeeeeee",
        "grant_type": "client_credentials",
        "password": "string",
        "scope": "deeeeeeee",
        "secret": "12345",
        "user_name": "fditest"
      },
      "api_method": "POST",
      "auth_method": "basicauth",
      "broker": "string",
      "bucket_name": "true",
      "cdc_mode": "logminer",
      "config_file_content": "xxxxxxxxxxxxxxxxxxxxx",
      "config_file_name": "cyd_mrshive.zip",
      "connection_instance_id": "20ceec02-1773-4054-8e5b-3819117d6c1c",
      "connector_params": "{ \"host\": \"**.**.**.**\", \"port\": \"25\", \"protocol\": \"smtp\", \"userName\": \"root\", \"password\": \"******\" }",
      "database_name": "testfdi",
      "dis_data_type": "JSON",
      "dis_endpoint": "https://92.168.0.53",
      "dis_region": "cn-north-7",
      "dis_setting_type": "basic",
      "dis_source_project_id": "c53626012ba84727b938ca8bf03108ef",
      "dis_tunnel_name": "abcdefg",
      "encoding": "big5",
      "ftp_connect_mode": "active",
      "ftp_protocol": "ftp",
      "gauss100_version": "V100R003C20",
      "hdfs_path": "hdfs:///hacluster",
      "hl7_position": "source",
      "hl7_whitelist": "string",
      "hl7_whitelist_enable": false,
      "host": "string",
      "https": true,
      "ibmmq_ccs_id": "819",
      "ibmmq_channel": "DEV.ADMIN.SVRCONN",
      "ibmmq_cipher_suite": "yyyyyyy",
      "ibmmq_queue_manager": "QM1",
      "key_store": "string",
      "key_store_file_type": "jks",
      "key_store_key_password": "ABC",
      "key_store_password": "abcdefghijl",
      "ldap_security_auth_type": "no",
      "mode": "default",
      "mongodb_auth_source": "admin",
      "mongodb_cluster_enable": false,
      "mongodb_replica_set": "test",
      "multi_oracle_address": [
        {
          "oracle_address": "**.**.**.**",
          "oracle_port": "1521"
        }
      ],
      "mysql_timeout": 1,
      "oracle_service_name": "XE",
      "password": "123456",
      "port": "3306",
      "principal_name": "mrsjj",
      "rabbitmq_ssl_protocol": "TLS",
      "rabbitmq_virtual_host": "string",
      "redis_database": "123456",
      "sap_client": "456",
      "sap_sysnr": "123",
      "sk": "string",
      "snmp_community": "test",
      "snmp_network_protocol": "udp",
      "snmp_version": "0",
      "ssl": true,
      "ssl_auth_method": "one-way",
      "ssl_enable": true,
      "ssl_password": "string",
      "ssl_username": "126715a2-8862-4e38-b353-668a20bf2261",
      "trust_store": "string",
      "trust_store_file_type": "jks",
      "trust_store_password": "test",
      "url": "https://8af8c5285f724203ac676134dfca1716.apic.cn-north-7.huaweicloudapis.com/testvmall",
      "user_name": "fditest"
    },
    "datasource_name": "fdi_ds_268na8",
    "datasource_type": "DWS",
    "description": "create datesource"
  },
  "path": {
    "datasource_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA UpdateDatasourceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasource_id
    string    数据源ID
  datasource_name
    string    数据源名称
  datasource_type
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
  vpc_id
    string    数据源所属虚拟私有云VpcId
  app_id
    string    数据源所属应用ID
  app_name
    string    数据源所属应用名称
  instance_id
    string    数据源所属实例Id
  create_time
    integer    数据源创建时间
  update_time
    integer    数据源修改时间
  custom_plugin_id
    string    数据源所属连接器Id
  content.gauss100_version
    string    gauss100的版本号
    - V100R003C20
    - V300R001C00
  content.host
    string    主机IP地址
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ类型时需要配置。
    - 数据源为MYSQL、ORACLE、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置。
    - 数据源为HL7类型且作为目标端（position为target）时需要配置。
    - 初始值为空，配置任务启动后生成host
  content.port
    string    端口，端口号为0到65535
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ，obs类型时需要配置，
    - 数据源为MYSQL、ORACLE、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置，
    - 数据源为HL7类型且作为目标端（position为target）时需要配置
  content.database_name
    string    数据库名称
    - 数据源为DWS、HANA、RABBITMQ、SAP、SNMP、IBMMQ，obs类型时需要配置，
    - 数据源为MYSQL、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ARTEMISMQ、POSTGRESQL、HIVE类型且mode为default时需要配置，
    - 数据源为ORACLE类型且mode为（default、multiAddress）时需要配置
  content.redis_database
    string    REDIS数据源类型配置，数据库编号, 纯数字编码
  content.user_name
    string    访问服务的用户名
    - 数据源为MYSQL、DWS、FTP、ORACLE、MONGODB、HANA、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ACTIVEMQ、ARTEMISMQ、POSTGRESQL、RABBITMQ、SAP、IBMMQ、HIVE类型时需要配置
    - 数据源为WEBSOCKET类型，认证方式（basicauth）时需要配置
    - 数据源为LDAP，安全认证类型（security_auth_type）为simple时需要配置
  content.password
    string    访问服务的密码
    - 数据源为MYSQL、DWS、FTP、ORACLE、MONGODB、HANA、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、ACTIVEMQ、ARTEMISMQ、POSTGRESQL、RABBITMQ、SAP、IBMMQ、HIVE类型时需要配置
    - 数据源为WEBSOCKET，且认证方式（basicauth）时需要配置
    - 数据源为LDAP，且安全认证类型（security_auth_type）为simple时需要配置
  content.mode
    string    数据源连接模式
    - 数据源为DWS、MONGODB、REDIS、HANA时配置默认，
    - 数据源为MYSQL、SQLSERVER、DB2、GAUSS200、GAUSS100、TAURUS、POSTGRESQL、HIVE时配置（default,professional），
    - 数据源为ORACLE时配置专有的模式multiAddress
    - default (默认模式)
    - professional (专业模式)
    - multiAddress (多地址)
  content.cdc_mode
    string    cdc模式，只有组合任务使用
  content.multi_oracle_address.[N].oracle_address
    string    ORACLE地址
  content.multi_oracle_address.[N].oracle_port
    string    ORACLE端口
  content.oracle_service_name
    string    ORACLE集群服务名
  content.ftp_connect_mode
    string    访问FTP服务的连接模式
    - active (主动模式)
    - passive (被动模式)
  content.ftp_protocol
    string    访问FTP服务协议类型
    - sftp
    - ftp
  content.address
    string    地址
    - OBS (obs远端地址，obs数据源使用)
    - MONGODB (MONGODB数据源类型主机IP地址，多个IP:PORT, 使用","隔开)
    - REDIS (redis服务地址，多个IP:PORT, 使用","隔开)
  content.ak
    string    Access Key ID
    - 数据源为OBS，DIS类型时需要配置
  content.sk
    string    Secret Access Key
    - 数据源为OBS，DIS类型时需要配置
  content.bucket_name
    string    桶名称，数据源为OBS时需要配置
  content.https
    boolean    是否使用https, 数据源为OBS时需要配置，一般默认使用
  content.url
    string    连接字符串，访问url
    - 数据源为API、LDAP、WEBSOCKE类型时需要配置，
    - 数据源为MYSQL、ORACLE、DB2、GAUSS200、GAUSS100、TAURUS、POSTGRESQL，且mode配置为professional专业时需要配置
  content.api_method
    string    访问API请求方式
    - POST
    - PUT
    - DELETE
    - PATCH
    - GET
  content.auth_method
    string    访问WEBSOCKET服务的认证方式
    - none
    - basicauth
  content.api_auth_detail.auth_method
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
  content.api_auth_detail.app_auth_type
    string    访问API服务的APP认证方式，认证方式为（apiGateway）时填写
    - default
    - secret
    - jwt
  content.api_auth_detail.user_name
    string    访问API服务的用户名
    - 认证方式为（lihe、huaweiNetworkManagement、basicauth）时填写
  content.api_auth_detail.password
    string    访问API服务的密码
    - 认证方式为（lihe、huaweiNetworkManagement、basicauth、secret、md5、hmac）时填写
  content.api_auth_detail.app_key
    string    访问API服务的AppKey
    - 认证方式为（apiGateway、oauth2.0）时填写
  content.api_auth_detail.app_secret
    string    访问API服务的AppSecret
    - 认证方式为（apiGateway、oauth2.0）时填写
  content.api_auth_detail.secret
    string    访问API服务的Secret
    - 认证方式为（KeyTop、HikVision、Secret、HMAC、MD5）时填写
  content.api_auth_detail.alt_ip
    string    访问API服务的备用IP
    - 认证方式为（HuaweiNetworkManagement）时填写
  content.api_auth_detail.access_token_url
    string    访问API服务的AccessTokenUrl
    - 认证方式为（liHe、oauth2.0 huaweiNetworkManagement）时填写
  content.api_auth_detail.client_id
    string    访问API服务的客户端标识
    - 认证方式为Oauth2时填写
  content.api_auth_detail.client_secret
    string    访问API服务的客户端密钥
    - 认证方式为Oauth2时填写
  content.api_auth_detail.scope
    string    访问API服务的Scope
    - 认证方式为（LiHe、Oauth2）时填写
  content.api_auth_detail.authorization
    string    访问API服务的Authorization
    - 认证方式为（LiHe）时填写
  content.api_auth_detail.grant_type
    string    访问API服务的授权类型
    - 认证方式为（LiHe、Oauth2）时填写
    - client_credentials （oauth2.0使用）
  content.broker
    string    KAFKA、ACTIVEMQ的服务器地址，多个IP:PORT, 使用","分隔
  content.ssl
    boolean    是否开启SSL认证
    - 连接MQS内网地址时，若MQS开启了SSL，请选择“是”
  content.ssl_enable
    boolean    是否开启SSL认证
    - 数据源为KAFKA时需要配置，连接MQS内网地址时，若MQS同时开启了SSL与VPC内网明文访问，请选择“否”
    - 数据源为ARTEMISMQ、ACTIVEMQ、RABBITMQ、IBMMQ时需要配置，
    - 数据源为HL7时且作为源端时需要配置
  content.ssl_username
    string    SSL用户名/应用Key
    - 数据源为KAFKA且开启SSL认证时需要配置
  content.ssl_password
    string    SSL密码/应用Secret
    - 数据源为KAFKA且开启SSL认证时需要配置
  content.mongodb_auth_source
    string    MONGODB认证源
  content.mongodb_cluster_enable
    boolean    MONGODB集群模式
    - true (集群模式)
    - false （非集群模式）
  content.mongodb_replica_set
    string    MONGODB副本集
    当MONGODB为非集群模式时配置
  content.encoding
    string    编码格式
    - 数据源为GAUSS200、GAUSS100、POSTGRESQL类型时配置"big5"，
    - 数据源为MYSQL、TAURUS类型且mode为default时配置
  content.mysql_timeout
    integer    MYSQL连接超时时间（秒）
  content.trust_store_password
    string    公钥库密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置
    - 数据源类为HL7且HL7为目标端（position为target）时，并且开启SSL认证时需要配置
  content.trust_store
    string    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置，公钥库密码
    - 数据源类型为HL7且为目标端（position为target），并且开启SSL认证时需要配置，公钥库密码
  content.trust_store_file_type
    string    - 数据源类型为ACTIVEMQ、ARTEMISMQ、RABBITMQ、IBMMQ且开启SSL认证时需要配置，公钥库密码
    - 数据源类型为HL7且为目标端（position为target），并且开启SSL认证时需要配置，公钥库密码
  content.ssl_auth_method
    string    数据源类型为ACTIVEMQ、ARTEMISMQ且开启SSL认证时需要配置
    - one-way (单向认证)
    - two-way (双向认证)
  content.key_store
    string    私钥库文件内容，
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源类型HL7且为源端（position为source），并且开启SSL认证时需要配置
  content.key_store_file_type
    string    私钥库文件类型
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
  content.key_store_password
    string    私钥库密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源为HL7类型，为源端（position为source）并且开启SSL认证时需要配置
  content.key_store_key_password
    string    私钥库私钥密码
    - 数据源类型为ACTIVEMQ、ARTEMISMQ，开启SSL认证并且认证方式是two-way时需要配置
    - 数据源为HL7类型，为源端（position为source）并且开启SSL认证时需要配置
  content.dis_tunnel_name
    string    DIS通道名称
  content.dis_data_type
    string    DIS数据类别
    - JSON
  content.dis_setting_type
    string    DIS配置类别
    - senior (高级)
    - basic (基础)
  content.dis_endpoint
    string    DIS Endpoint，当setting_type为senior时填写
  content.dis_region
    string    DIS Region，当setting_type为senior时填写
  content.dis_source_project_id
    string    DIS源端项目id，当setting_type为senior时填写
  content.hl7_position
    string    HL7数据源方向
    - source (源端)
    - target (目标端)
  content.hl7_whitelist_enable
    boolean    HL7是否开启白名单设置
  content.hl7_whitelist
    string    HL7白名单
    - 允许同步数据到源端HL7的服务器地址，当HL7为源端（position为source）并且开启白名单设置(open_whitelist为true)时填写
  content.ldap_security_auth_type
    string    LDAP安全认证类型
  content.rabbitmq_virtual_host
    string    RABBITMQ虚拟主机
  content.rabbitmq_ssl_protocol
    string    RABBITMQ SSL认证协议
    - TLS
  content.sap_client
    string    SAP客户端号
  content.sap_sysnr
    string    SAP实例编号
  content.snmp_network_protocol
    string    SNMP网络协议
    - udp
    - tcp
  content.snmp_version
    integer    SNMP版本号
  content.snmp_community
    string    SNMP团体名，用于访问SNMP管理代理的身份认证，相当于访问密码
  content.ibmmq_ccs_id
    string    IBMMQ字符集标识
  content.ibmmq_queue_manager
    string    IBMMQ队列管理器
  content.ibmmq_channel
    string    IBMMQ通道名称
  content.ibmmq_cipher_suite
    string    IBMMQ密钥算法套件
  content.hdfs_path
    string    HDFS URL
    - 数据源为MRSHIVE、MRSHDFS、FIHDFS、FIHIVE类型时配置
    - fihadfs (/fdi/autotest)
  content.principal_name
    string    机机交互用户名
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  content.config_file_name
    string    - 用户认证文件，文件获取方式参考《ROMA Connect API参考》的“附录>获取数据源配置文件”章节
    - 将获取到的文件打包成zip文件，文件名配置在config_file_name中，内容以BASE64编码形式放到config_file_content。
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  content.config_file_content
    string    - 用户认证文件内容，config_file_name对应的文件内容BASE64编码
    - 数据源为MRSHIVE、MRSHDFS、MRSHBASE、MRSKAFKA、FIHDFS、FIHIVE、FIKAFKA类型时配置
  content.connection_instance_id
    string    连接器实例ID，连接器发布后对应的实例ID
  content.connector_params
    object    连接器对应的数据源参数，值按实际填写
  description
    string    数据源描述
  app_permission.[N]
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
