# UpdateDatasourceInfo

This API is used to modify a data source.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources/{{datasource_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datasource_id
    required    string    path    Data source ID.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    required    string    body    ID of the application to which the data source belongs.
  --datasource_name
    required    string    body    Data source name. The value is a string of 1 to 255 characters and cannot contain the following special characters: & < > " ' ( )
  --datasource_type
    required    string    body    Data source type.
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
     - CUSTOMIZED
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
    optional    string    body    Address.
     - OBS (OBS remote address, which is used by the OBS data source)
     - MONGODB (addresses of the host of the MongoDB data source type, in the format of IP address:Port number, and separated by commas (,))
     - REDIS (addresses of the host of the Redis data source type, in the format of IP address:Port number, and separated by commas (,))
  --content.ak
    optional    string    body    Access key ID.
     - This parameter is mandatory when the data source is OBS or DIS.
  --content.api_auth_detail.access_token_url
    optional    string    body    AccessTokenUrl for accessing the API service.
     - This parameter is mandatory when the authentication mode is liHe or oauth2.0 huaweiNetworkManagement.
  --content.api_auth_detail.alt_ip
    optional    string    body    Alternative IP address for accessing the API service.
     - This parameter is mandatory when the authentication mode is HuaweiNetworkManagement.
  --content.api_auth_detail.app_auth_type
    optional    string    body    App authentication mode for accessing the API service. This parameter is mandatory when the authentication mode is apiGateway.
     - default
     - secret
     - jwt
  --content.api_auth_detail.app_key
    optional    string    body    AppKey for accessing the API service.
     - This parameter is mandatory when the authentication mode is apiGateway.
  --content.api_auth_detail.app_secret
    optional    string    body    AppSecret for accessing the API service.
     - This parameter is mandatory when the authentication mode is apiGateway.
  --content.api_auth_detail.auth_method
    optional    string    body    Authentication mode for accessing the API service.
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
    optional    string    body    Authorization for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe.
  --content.api_auth_detail.client_id
    optional    string    body    Client ID for accessing the API service.
     - This parameter is mandatory when the authentication mode is Oauth2.
  --content.api_auth_detail.client_secret
    optional    string    body    Client secret for accessing the API service.
     - This parameter is mandatory when the authentication mode is Oauth2.
  --content.api_auth_detail.grant_type
    optional    string    body    Authorization type for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe or Oauth2.
     - The value is client_credentials. This value is used in OAuth2.0.
  --content.api_auth_detail.password
    optional    string    body    Password for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe, huaweiNetworkManagement, basicauth, secret, md5 or hmac.
  --content.api_auth_detail.scope
    optional    string    body    Scope for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe or Oauth2.
  --content.api_auth_detail.secret
    optional    string    body    Secret for accessing the API service.
     - This parameter is mandatory when the authentication mode is KeyTop, HiKVision, Secret, HMAC, or MD5.
  --content.api_auth_detail.user_name
    optional    string    body    Username for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe, huaweiNetworkManagement, or basicauth.
  --content.api_method
    optional    string    body    API access request mode.
     - POST
     - PUT
     - DELETE
     - PATCH
     - GET
  --content.auth_method
    optional    string    body    Authentication mode for accessing the WEBSOCKET service.
     - none
     - basicauth
  --content.broker
    optional    string    body    Addresses of the Kafka and ActiveMQ servers, in the format of IP address:Port number. Use commas (,) to separate multiple IP addresses and port numbers.
  --content.bucket_name
    optional    string    body    Bucket name. This parameter is mandatory when the data source is OBS.
  --content.cdc_mode
    optional    string    body    CDC mode, which is used only for composite tasks.
  --content.config_file_content
    optional    string    body    Content of the user authentication file. The content of the config_file_name file is encoded in Base64.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  --content.config_file_name
    optional    string    body    User authentication file. For details about how to obtain the file, see Appendix > Obtaining the Data Source Configuration File in the ROMA Connect API Reference.
     - Compress the obtained files into a .zip package, set config_file_name to the file name, and place the file content in config_file_content in Base64 encoding mode.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  --content.connection_instance_id
    optional    string    body    Connector instance ID, which is generated when a connector is published
  --content.connector_params
    optional    object    body    Data source parameter corresponding to the connector. Set this parameter based on actual requirements.
  --content.database_name
    optional    string    body    Database name.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP, IBMMQ or OBS.
     - This parameter is mandatory when the data source is MYSQL, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is ORACLE and mode is set to default or multiAddress.
  --content.dis_data_type
    optional    string    body    DIS data type.
     - JSON
  --content.dis_endpoint
    optional    string    body    DIS endpoint. This parameter is mandatory when setting_type is set to senior.
  --content.dis_region
    optional    string    body    DIS region. This parameter is mandatory when setting_type is set to senior.
  --content.dis_setting_type
    optional    string    body    DIS configuration type.
     - senior
     - basic
  --content.dis_source_project_id
    optional    string    body    Project ID of the DIS source. This parameter is mandatory when setting_type is set to senior.
  --content.dis_tunnel_name
    optional    string    body    DIS tunnel name.
  --content.encoding
    optional    string    body    Encoding format.
     - This parameter is set to big5 when the data source is GAUSS200, GAUSS100, or POSTGRESQL.
     - This parameter is mandatory when the data source is MYSQL or TAURUS and mode is set to default.
  --content.ftp_connect_mode
    optional    string    body    Connection mode for accessing the FTP service. The value can be active or passive.
  --content.ftp_protocol
    optional    string    body    Protocol for accessing the FTP service. The value can be SFTP or FTP.
  --content.gauss100_version
    optional    string    body    Gauss100 version.
     - V100R003C20
     - V300R001C00
  --content.hdfs_path
    optional    string    body    HDFS URL.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, FIHDFS, or FIHIVE.
     - fihadfs (/fdi/autotest)
  --content.hl7_position
    optional    string    body    HL7 data source direction.
     - source
     - target
  --content.hl7_whitelist
    optional    string    body    HL7 whitelist.
     - IP address of the server that allows data synchronization to the HL7 source end. Set this parameter when HL7 is the source (position set to source) and the whitelist setting is enabled (open_whitelist set to true).
  --content.hl7_whitelist_enable
    optional    boolean    body    Whether to enable the HL7 whitelist setting.
  --content.host
    optional    string    body    Host IP address.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP or IBMMQ.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is HL7 and is used as the destination (position set to target).
     - The initial value is empty. The host is generated after the configuration task is started.
  --content.https
    optional    boolean    body    Whether to use HTTPS. This parameter is mandatory when the data source is OBS. Generally, HTTPS is used by default.
  --content.ibmmq_ccs_id
    optional    string    body    IBMMQ character set ID.
  --content.ibmmq_channel
    optional    string    body    IBMMQ channel name.
  --content.ibmmq_cipher_suite
    optional    string    body    IBMMQ cipher algorithm suite.
  --content.ibmmq_queue_manager
    optional    string    body    IBMMQ queue manager.
  --content.key_store
    optional    string    body    Content of the private key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ and the SSL authentication is enabled and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and the SSL authentication is enabled.
  --content.key_store_file_type
    optional    string    body    Type of the private key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
  --content.key_store_key_password
    optional    string    body    Private key of the private key library.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and SSL authentication is enabled.
  --content.key_store_password
    optional    string    body    Private key library password.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and SSL authentication is enabled.
  --content.ldap_security_auth_type
    optional    string    body    LDAP security authentication type.
  --content.mode
    optional    string    body    Data source connection mode. The value can be default, professional, or multiAddress.
     - Set to default when the data source is DWS, MONGODB, REDIS, or HANA.
     - Set to default or professional when the data source is MYSQL, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, POSTGRESQL or HIVE.
     - Set to multiAddress when the data source is ORACLE.
  --content.mongodb_auth_source
    optional    string    body    MONGODB authentication source.
  --content.mongodb_cluster_enable
    optional    boolean    body    MONGODB cluster mode.
     - true (cluster mode)
     - false (non-cluster mode)
  --content.mongodb_replica_set
    optional    string    body    MONGODB replica set.
     This parameter is mandatory when the MONGODB is in non-cluster mode.
  --content.multi_oracle_address.[N].oracle_address
    optional    string    body    Oracle address.
  --content.multi_oracle_address.[N].oracle_port
    optional    string    body    Oracle port.
  --content.mysql_timeout
    optional    integer    body    MySQL connection timeout time (seconds).
  --content.oracle_service_name
    optional    string    body    Service name of the Oracle cluster.
  --content.password
    optional    string    body    Password for accessing the service.
     - This parameter is mandatory when the data source is MYSQL, DWS, FTP, ORACLE, MONGODB, HANA, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ACTIVEMQ, ARTEMISMQ, POSTGRESQL, RABBITMQ, SAP, IBMMQ or HIVE.
     - This parameter is mandatory when the data source is WEBSOCKET type and the authentication mode is basicauth.
     - This parameter is mandatory when the data source is LDAP and the security authentication type (security_auth_type) is simple.
  --content.port
    optional    string    body    Port number. The value ranges from 0 to 65535.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP, IBMMQ or OBS.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is HL7 and is used as the destination (position set to target).
  --content.principal_name
    optional    string    body    Machine-machine interaction username.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  --content.rabbitmq_ssl_protocol
    optional    string    body    RabbitMQ SSL authentication protocol.
     - TLS
  --content.rabbitmq_virtual_host
    optional    string    body    RabbitMQ virtual host.
  --content.redis_database
    optional    string    body    Redis data source type, which is a database ID containing only digits.
  --content.sap_client
    optional    string    body    SAP client ID.
  --content.sap_sysnr
    optional    string    body    SAP instance ID.
  --content.sk
    optional    string    body    Secret access key.
     - This parameter is mandatory when the data source is OBS or DIS.
  --content.snmp_community
    optional    string    body    SNMP community name, which is used as an authentication password for access to the SNMP management agent.
  --content.snmp_network_protocol
    optional    string    body    SNMP network protocol.
     - udp
     - tcp
  --content.snmp_version
    optional    integer    body    SNMP version number.
  --content.ssl
    optional    boolean    body    是否开启SSL认证
    - 连接MQS内网地址时，若MQS开启了SSL，请选择“是”
  --content.ssl_auth_method
    optional    string    body    Authentication method.
     This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ and SSL authentication is enabled.
     - one-way
     - two-way
  --content.ssl_enable
    optional    boolean    body    Whether to enable SSL authentication.
     - This parameter is mandatory when the data source is KAFKA. When accessing the MQS intranet address, if both SSL and VPC intranet plaintext access are enabled, set this parameter to No.
     - This parameter is mandatory when the data source is ARTEMISMQ, ACTIVEMQ, RABBITMQ, or IBMMQ.
     - This parameter is mandatory when the data source is HL7 and serves as the source.
  --content.ssl_password
    optional    string    body    SSL password or application secret.
     - This parameter is mandatory when the data source is KAFKA and SSL authentication is enabled.
  --content.ssl_username
    optional    string    body    SSL user name or application key.
     - This parameter is mandatory when the data source is KAFKA and SSL authentication is enabled.
  --content.trust_store
    optional    string    body    Public key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and and serves as the destination (position set to target) and SSL authentication is enabled.
  --content.trust_store_file_type
    optional    string    body    Type of a public key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and serves as the destination (position set to target) and SSL authentication is enabled.
  --content.trust_store_password
    optional    string    body    Password of the public key library.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and serves as the destination (position set to target) and SSL authentication is enabled.
  --content.url
    optional    string    body    Connection string, indicating the access URL.
     - This parameter is mandatory when the data source is API, LDAP, or WEBSOCKE.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, DB2, GAUSS200, GAUSS100, TAURUS or POSTGRESQL and mode is set to professional.
  --content.user_name
    optional    string    body    User name for accessing the service.
     - This parameter is mandatory when the data source is MYSQL, DWS, FTP, ORACLE, MONGODB, HANA, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ACTIVEMQ, ARTEMISMQ, POSTGRESQL, RABBITMQ, SAP, IBMMQ or HIVE.
     - This parameter is mandatory when the data source is WEBSOCKET and the authentication mode is basicauth.
     - This parameter is mandatory when the data source is LDAP and the security authentication type (security_auth_type) is simple.
  --description
    optional    string    body    Data source description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateDatasourceInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateDatasourceInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateDatasourceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    ID of the application to which the data source belongs.
  app_name
    string    Name of the application to which the data source belongs.
  app_permission.[N]
    array<string>    Integration application permission.
     - read
     - access
     - delete
     - modify
  content.address
    string    Address.
     - OBS (OBS remote address, which is used by the OBS data source)
     - MONGODB (addresses of the host of the MongoDB data source type, in the format of IP address:Port number, and separated by commas (,))
     - REDIS (addresses of the host of the Redis data source type, in the format of IP address:Port number, and separated by commas (,))
  content.ak
    string    Access key ID.
     - This parameter is mandatory when the data source is OBS or DIS.
  content.api_auth_detail.access_token_url
    string    AccessTokenUrl for accessing the API service.
     - This parameter is mandatory when the authentication mode is liHe or oauth2.0 huaweiNetworkManagement.
  content.api_auth_detail.alt_ip
    string    Alternative IP address for accessing the API service.
     - This parameter is mandatory when the authentication mode is HuaweiNetworkManagement.
  content.api_auth_detail.app_auth_type
    string    App authentication mode for accessing the API service. This parameter is mandatory when the authentication mode is apiGateway.
     - default
     - secret
     - jwt
  content.api_auth_detail.app_key
    string    AppKey for accessing the API service.
     - This parameter is mandatory when the authentication mode is apiGateway.
  content.api_auth_detail.app_secret
    string    AppSecret for accessing the API service.
     - This parameter is mandatory when the authentication mode is apiGateway.
  content.api_auth_detail.auth_method
    string    Authentication mode for accessing the API service.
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
  content.api_auth_detail.authorization
    string    Authorization for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe.
  content.api_auth_detail.client_id
    string    Client ID for accessing the API service.
     - This parameter is mandatory when the authentication mode is Oauth2.
  content.api_auth_detail.client_secret
    string    Client secret for accessing the API service.
     - This parameter is mandatory when the authentication mode is Oauth2.
  content.api_auth_detail.grant_type
    string    Authorization type for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe or Oauth2.
     - The value is client_credentials. This value is used in OAuth2.0.
  content.api_auth_detail.password
    string    Password for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe, huaweiNetworkManagement, basicauth, secret, md5 or hmac.
  content.api_auth_detail.scope
    string    Scope for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe or Oauth2.
  content.api_auth_detail.secret
    string    Secret for accessing the API service.
     - This parameter is mandatory when the authentication mode is KeyTop, HiKVision, Secret, HMAC, or MD5.
  content.api_auth_detail.user_name
    string    Username for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe, huaweiNetworkManagement, or basicauth.
  content.api_method
    string    API access request mode.
     - POST
     - PUT
     - DELETE
     - PATCH
     - GET
  content.auth_method
    string    Authentication mode for accessing the WEBSOCKET service.
     - none
     - basicauth
  content.broker
    string    Addresses of the Kafka and ActiveMQ servers, in the format of IP address:Port number. Use commas (,) to separate multiple IP addresses and port numbers.
  content.bucket_name
    string    Bucket name. This parameter is mandatory when the data source is OBS.
  content.cdc_mode
    string    CDC mode, which is used only for composite tasks.
  content.config_file_content
    string    Content of the user authentication file. The content of the config_file_name file is encoded in Base64.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  content.config_file_name
    string    User authentication file. For details about how to obtain the file, see Appendix > Obtaining the Data Source Configuration File in the ROMA Connect API Reference.
     - Compress the obtained files into a .zip package, set config_file_name to the file name, and place the file content in config_file_content in Base64 encoding mode.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  content.connection_instance_id
    string    Connector instance ID, which is generated when a connector is published
  content.connector_params
    object    Data source parameter corresponding to the connector. Set this parameter based on actual requirements.
  content.database_name
    string    Database name.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP, IBMMQ or OBS.
     - This parameter is mandatory when the data source is MYSQL, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is ORACLE and mode is set to default or multiAddress.
  content.dis_data_type
    string    DIS data type.
     - JSON
  content.dis_endpoint
    string    DIS endpoint. This parameter is mandatory when setting_type is set to senior.
  content.dis_region
    string    DIS region. This parameter is mandatory when setting_type is set to senior.
  content.dis_setting_type
    string    DIS configuration type.
     - senior
     - basic
  content.dis_source_project_id
    string    Project ID of the DIS source. This parameter is mandatory when setting_type is set to senior.
  content.dis_tunnel_name
    string    DIS tunnel name.
  content.encoding
    string    Encoding format.
     - This parameter is set to big5 when the data source is GAUSS200, GAUSS100, or POSTGRESQL.
     - This parameter is mandatory when the data source is MYSQL or TAURUS and mode is set to default.
  content.ftp_connect_mode
    string    Connection mode for accessing the FTP service. The value can be active or passive.
  content.ftp_protocol
    string    Protocol for accessing the FTP service. The value can be SFTP or FTP.
  content.gauss100_version
    string    Gauss100 version.
     - V100R003C20
     - V300R001C00
  content.hdfs_path
    string    HDFS URL.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, FIHDFS, or FIHIVE.
     - fihadfs (/fdi/autotest)
  content.hl7_position
    string    HL7 data source direction.
     - source
     - target
  content.hl7_whitelist
    string    HL7 whitelist.
     - IP address of the server that allows data synchronization to the HL7 source end. Set this parameter when HL7 is the source (position set to source) and the whitelist setting is enabled (open_whitelist set to true).
  content.hl7_whitelist_enable
    boolean    Whether to enable the HL7 whitelist setting.
  content.host
    string    Host IP address.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP or IBMMQ.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is HL7 and is used as the destination (position set to target).
     - The initial value is empty. The host is generated after the configuration task is started.
  content.https
    boolean    Whether to use HTTPS. This parameter is mandatory when the data source is OBS. Generally, HTTPS is used by default.
  content.ibmmq_ccs_id
    string    IBMMQ character set ID.
  content.ibmmq_channel
    string    IBMMQ channel name.
  content.ibmmq_cipher_suite
    string    IBMMQ cipher algorithm suite.
  content.ibmmq_queue_manager
    string    IBMMQ queue manager.
  content.key_store
    string    Content of the private key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ and the SSL authentication is enabled and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and the SSL authentication is enabled.
  content.key_store_file_type
    string    Type of the private key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
  content.key_store_key_password
    string    Private key of the private key library.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and SSL authentication is enabled.
  content.key_store_password
    string    Private key library password.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and SSL authentication is enabled.
  content.ldap_security_auth_type
    string    LDAP security authentication type.
  content.mode
    string    Data source connection mode. The value can be default, professional, or multiAddress.
     - Set to default when the data source is DWS, MONGODB, REDIS, or HANA.
     - Set to default or professional when the data source is MYSQL, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, POSTGRESQL or HIVE.
     - Set to multiAddress when the data source is ORACLE.
  content.mongodb_auth_source
    string    MONGODB authentication source.
  content.mongodb_cluster_enable
    boolean    MONGODB cluster mode.
     - true (cluster mode)
     - false (non-cluster mode)
  content.mongodb_replica_set
    string    MONGODB replica set.
     This parameter is mandatory when the MONGODB is in non-cluster mode.
  content.multi_oracle_address.[N].oracle_address
    string    Oracle address.
  content.multi_oracle_address.[N].oracle_port
    string    Oracle port.
  content.mysql_timeout
    integer    MySQL connection timeout time (seconds).
  content.oracle_service_name
    string    Service name of the Oracle cluster.
  content.password
    string    Password for accessing the service.
     - This parameter is mandatory when the data source is MYSQL, DWS, FTP, ORACLE, MONGODB, HANA, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ACTIVEMQ, ARTEMISMQ, POSTGRESQL, RABBITMQ, SAP, IBMMQ or HIVE.
     - This parameter is mandatory when the data source is WEBSOCKET type and the authentication mode is basicauth.
     - This parameter is mandatory when the data source is LDAP and the security authentication type (security_auth_type) is simple.
  content.port
    string    Port number. The value ranges from 0 to 65535.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP, IBMMQ or OBS.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is HL7 and is used as the destination (position set to target).
  content.principal_name
    string    Machine-machine interaction username.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  content.rabbitmq_ssl_protocol
    string    RabbitMQ SSL authentication protocol.
     - TLS
  content.rabbitmq_virtual_host
    string    RabbitMQ virtual host.
  content.redis_database
    string    Redis data source type, which is a database ID containing only digits.
  content.sap_client
    string    SAP client ID.
  content.sap_sysnr
    string    SAP instance ID.
  content.sk
    string    Secret access key.
     - This parameter is mandatory when the data source is OBS or DIS.
  content.snmp_community
    string    SNMP community name, which is used as an authentication password for access to the SNMP management agent.
  content.snmp_network_protocol
    string    SNMP network protocol.
     - udp
     - tcp
  content.snmp_version
    integer    SNMP version number.
  content.ssl
    boolean    是否开启SSL认证
    - 连接MQS内网地址时，若MQS开启了SSL，请选择“是”
  content.ssl_auth_method
    string    Authentication method.
     This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ and SSL authentication is enabled.
     - one-way
     - two-way
  content.ssl_enable
    boolean    Whether to enable SSL authentication.
     - This parameter is mandatory when the data source is KAFKA. When accessing the MQS intranet address, if both SSL and VPC intranet plaintext access are enabled, set this parameter to No.
     - This parameter is mandatory when the data source is ARTEMISMQ, ACTIVEMQ, RABBITMQ, or IBMMQ.
     - This parameter is mandatory when the data source is HL7 and serves as the source.
  content.ssl_password
    string    SSL password or application secret.
     - This parameter is mandatory when the data source is KAFKA and SSL authentication is enabled.
  content.ssl_username
    string    SSL user name or application key.
     - This parameter is mandatory when the data source is KAFKA and SSL authentication is enabled.
  content.trust_store
    string    Public key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and and serves as the destination (position set to target) and SSL authentication is enabled.
  content.trust_store_file_type
    string    Type of a public key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and serves as the destination (position set to target) and SSL authentication is enabled.
  content.trust_store_password
    string    Password of the public key library.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and serves as the destination (position set to target) and SSL authentication is enabled.
  content.url
    string    Connection string, indicating the access URL.
     - This parameter is mandatory when the data source is API, LDAP, or WEBSOCKE.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, DB2, GAUSS200, GAUSS100, TAURUS or POSTGRESQL and mode is set to professional.
  content.user_name
    string    User name for accessing the service.
     - This parameter is mandatory when the data source is MYSQL, DWS, FTP, ORACLE, MONGODB, HANA, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ACTIVEMQ, ARTEMISMQ, POSTGRESQL, RABBITMQ, SAP, IBMMQ or HIVE.
     - This parameter is mandatory when the data source is WEBSOCKET and the authentication mode is basicauth.
     - This parameter is mandatory when the data source is LDAP and the security authentication type (security_auth_type) is simple.
  create_time
    integer    Data source creation time.
  custom_plugin_id
    string    ID of the connector to which the data source belongs.
  datasource_id
    string    Data source ID.
  datasource_name
    string    Data source name
  datasource_type
    string    Data source type.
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
     - CUSTOMIZED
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
  description
    string    Data source description.
  instance_id
    string    ID of the instance to which the data source belongs.
  update_time
    integer    Data source modification time.
  vpc_id
    string    ID of the VPC to which the data source belongs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "141bbdf5-131e-4111-898d-5a6292a2113b",
  "app_name": "app-zhe",
  "content": {
    "broker": "10.01.01.01:9092",
    "instance_id": "05173009-2e5f-4773-8303-8e05cc9c9302",
    "project_id": "c53626012ba84727b938ca8bf03108ef",
    "ssl_enable": true,
    "ssl_password": "******",
    "ssl_username": "1",
    "type": "KAFKA"
  },
  "create_time": 1616784907101,
  "datasource_id": "acd5502992254b3ab2dfd5b6900159db",
  "datasource_name": "TY_KAFKA",
  "datasource_type": "KAFKA",
  "instance_id": "05173009-2e5f-4773-8303-8e05cc9c9302",
  "remark": "No change.",
  "update_time": 1619650507230
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
