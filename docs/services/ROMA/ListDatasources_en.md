# ListDatasources

This API is used to query a data source.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    optional    string    query    Integration application ID.
  --custom_plugin_id
    optional    string    query    Connector ID.
  --customized
    optional    string    query    Whether the data source is customized.
  --datasource_type
    optional    string    query    Data source type.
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
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --name
    optional    string    query    Data source name. Fuzzy match is supported.
  --offset
    optional    integer    query    Offset of pagination in pagination query. The query starts from this offset. If the offset is less than 0, the value is automatically converted to 0.
  --sort_field
    optional    string    query    Sorting field (CREATED_DATE).
  --sort_type
    optional    string    query    Sorting type of the queried data source. Sorting can be in ascending or descending order. The value can be empty.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListDatasources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListDatasources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "custom_plugin_id": "value",
    "customized": "value",
    "datasource_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListDatasources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  entities.[N].app_id
    string    ID of the application to which the data source belongs.
  entities.[N].app_name
    string    Name of the application to which the data source belongs.
  entities.[N].app_permission.[N]
    array<string>    Integration application permission.
     - read
     - access
     - delete
     - modify
  entities.[N].content.address
    string    Address.
     - OBS (OBS remote address, which is used by the OBS data source)
     - MONGODB (addresses of the host of the MongoDB data source type, in the format of IP address:Port number, and separated by commas (,))
     - REDIS (addresses of the host of the Redis data source type, in the format of IP address:Port number, and separated by commas (,))
  entities.[N].content.ak
    string    Access key ID.
     - This parameter is mandatory when the data source is OBS or DIS.
  entities.[N].content.api_auth_detail.access_token_url
    string    AccessTokenUrl for accessing the API service.
     - This parameter is mandatory when the authentication mode is liHe or oauth2.0 huaweiNetworkManagement.
  entities.[N].content.api_auth_detail.alt_ip
    string    Alternative IP address for accessing the API service.
     - This parameter is mandatory when the authentication mode is HuaweiNetworkManagement.
  entities.[N].content.api_auth_detail.app_auth_type
    string    App authentication mode for accessing the API service. This parameter is mandatory when the authentication mode is apiGateway.
     - default
     - secret
     - jwt
  entities.[N].content.api_auth_detail.app_key
    string    AppKey for accessing the API service.
     - This parameter is mandatory when the authentication mode is apiGateway.
  entities.[N].content.api_auth_detail.app_secret
    string    AppSecret for accessing the API service.
     - This parameter is mandatory when the authentication mode is apiGateway.
  entities.[N].content.api_auth_detail.auth_method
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
  entities.[N].content.api_auth_detail.authorization
    string    Authorization for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe.
  entities.[N].content.api_auth_detail.client_id
    string    Client ID for accessing the API service.
     - This parameter is mandatory when the authentication mode is Oauth2.
  entities.[N].content.api_auth_detail.client_secret
    string    Client secret for accessing the API service.
     - This parameter is mandatory when the authentication mode is Oauth2.
  entities.[N].content.api_auth_detail.grant_type
    string    Authorization type for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe or Oauth2.
     - The value is client_credentials. This value is used in OAuth2.0.
  entities.[N].content.api_auth_detail.password
    string    Password for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe, huaweiNetworkManagement, basicauth, secret, md5 or hmac.
  entities.[N].content.api_auth_detail.scope
    string    Scope for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe or Oauth2.
  entities.[N].content.api_auth_detail.secret
    string    Secret for accessing the API service.
     - This parameter is mandatory when the authentication mode is KeyTop, HiKVision, Secret, HMAC, or MD5.
  entities.[N].content.api_auth_detail.user_name
    string    Username for accessing the API service.
     - This parameter is mandatory when the authentication mode is LiHe, huaweiNetworkManagement, or basicauth.
  entities.[N].content.api_method
    string    API access request mode.
     - POST
     - PUT
     - DELETE
     - PATCH
     - GET
  entities.[N].content.auth_method
    string    Authentication mode for accessing the WEBSOCKET service.
     - none
     - basicauth
  entities.[N].content.broker
    string    Addresses of the Kafka and ActiveMQ servers, in the format of IP address:Port number. Use commas (,) to separate multiple IP addresses and port numbers.
  entities.[N].content.bucket_name
    string    Bucket name. This parameter is mandatory when the data source is OBS.
  entities.[N].content.cdc_mode
    string    CDC mode, which is used only for composite tasks.
  entities.[N].content.config_file_content
    string    Content of the user authentication file. The content of the config_file_name file is encoded in Base64.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  entities.[N].content.config_file_name
    string    User authentication file. For details about how to obtain the file, see Appendix > Obtaining the Data Source Configuration File in the ROMA Connect API Reference.
     - Compress the obtained files into a .zip package, set config_file_name to the file name, and place the file content in config_file_content in Base64 encoding mode.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  entities.[N].content.connection_instance_id
    string    Connector instance ID, which is generated when a connector is published
  entities.[N].content.connector_params
    object    Data source parameter corresponding to the connector. Set this parameter based on actual requirements.
  entities.[N].content.database_name
    string    Database name.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP, IBMMQ or OBS.
     - This parameter is mandatory when the data source is MYSQL, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is ORACLE and mode is set to default or multiAddress.
  entities.[N].content.dis_data_type
    string    DIS data type.
     - JSON
  entities.[N].content.dis_endpoint
    string    DIS endpoint. This parameter is mandatory when setting_type is set to senior.
  entities.[N].content.dis_region
    string    DIS region. This parameter is mandatory when setting_type is set to senior.
  entities.[N].content.dis_setting_type
    string    DIS configuration type.
     - senior
     - basic
  entities.[N].content.dis_source_project_id
    string    Project ID of the DIS source. This parameter is mandatory when setting_type is set to senior.
  entities.[N].content.dis_tunnel_name
    string    DIS tunnel name.
  entities.[N].content.encoding
    string    Encoding format.
     - This parameter is set to big5 when the data source is GAUSS200, GAUSS100, or POSTGRESQL.
     - This parameter is mandatory when the data source is MYSQL or TAURUS and mode is set to default.
  entities.[N].content.ftp_connect_mode
    string    Connection mode for accessing the FTP service. The value can be active or passive.
  entities.[N].content.ftp_protocol
    string    Protocol for accessing the FTP service. The value can be SFTP or FTP.
  entities.[N].content.gauss100_version
    string    Gauss100 version.
     - V100R003C20
     - V300R001C00
  entities.[N].content.hdfs_path
    string    HDFS URL.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, FIHDFS, or FIHIVE.
     - fihadfs (/fdi/autotest)
  entities.[N].content.hl7_position
    string    HL7 data source direction.
     - source
     - target
  entities.[N].content.hl7_whitelist
    string    HL7 whitelist.
     - IP address of the server that allows data synchronization to the HL7 source end. Set this parameter when HL7 is the source (position set to source) and the whitelist setting is enabled (open_whitelist set to true).
  entities.[N].content.hl7_whitelist_enable
    boolean    Whether to enable the HL7 whitelist setting.
  entities.[N].content.host
    string    Host IP address.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP or IBMMQ.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is HL7 and is used as the destination (position set to target).
     - The initial value is empty. The host is generated after the configuration task is started.
  entities.[N].content.https
    boolean    Whether to use HTTPS. This parameter is mandatory when the data source is OBS. Generally, HTTPS is used by default.
  entities.[N].content.ibmmq_ccs_id
    string    IBMMQ character set ID.
  entities.[N].content.ibmmq_channel
    string    IBMMQ channel name.
  entities.[N].content.ibmmq_cipher_suite
    string    IBMMQ cipher algorithm suite.
  entities.[N].content.ibmmq_queue_manager
    string    IBMMQ queue manager.
  entities.[N].content.key_store
    string    Content of the private key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ and the SSL authentication is enabled and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and the SSL authentication is enabled.
  entities.[N].content.key_store_file_type
    string    Type of the private key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
  entities.[N].content.key_store_key_password
    string    Private key of the private key library.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and SSL authentication is enabled.
  entities.[N].content.key_store_password
    string    Private key library password.
     - This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ, SSL authentication is enabled, and the authentication mode is two-way.
     - This parameter is mandatory when the data source is HL7 and serves as the source (position set to source) and SSL authentication is enabled.
  entities.[N].content.ldap_security_auth_type
    string    LDAP security authentication type.
  entities.[N].content.mode
    string    Data source connection mode. The value can be default, professional, or multiAddress.
     - Set to default when the data source is DWS, MONGODB, REDIS, or HANA.
     - Set to default or professional when the data source is MYSQL, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, POSTGRESQL or HIVE.
     - Set to multiAddress when the data source is ORACLE.
  entities.[N].content.mongodb_auth_source
    string    MONGODB authentication source.
  entities.[N].content.mongodb_cluster_enable
    boolean    MONGODB cluster mode.
     - true (cluster mode)
     - false (non-cluster mode)
  entities.[N].content.mongodb_replica_set
    string    MONGODB replica set.
     This parameter is mandatory when the MONGODB is in non-cluster mode.
  entities.[N].content.multi_oracle_address.[N].oracle_address
    string    Oracle address.
  entities.[N].content.multi_oracle_address.[N].oracle_port
    string    Oracle port.
  entities.[N].content.mysql_timeout
    integer    MySQL connection timeout time (seconds).
  entities.[N].content.oracle_service_name
    string    Service name of the Oracle cluster.
  entities.[N].content.password
    string    Password for accessing the service.
     - This parameter is mandatory when the data source is MYSQL, DWS, FTP, ORACLE, MONGODB, HANA, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ACTIVEMQ, ARTEMISMQ, POSTGRESQL, RABBITMQ, SAP, IBMMQ or HIVE.
     - This parameter is mandatory when the data source is WEBSOCKET type and the authentication mode is basicauth.
     - This parameter is mandatory when the data source is LDAP and the security authentication type (security_auth_type) is simple.
  entities.[N].content.port
    string    Port number. The value ranges from 0 to 65535.
     - This parameter is mandatory when the data source is DWS, HANA, RABBITMQ, SAP, SNMP, IBMMQ or OBS.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ARTEMISMQ, POSTGRESQL or HIVE and mode is set to default.
     - This parameter is mandatory when the data source is HL7 and is used as the destination (position set to target).
  entities.[N].content.principal_name
    string    Machine-machine interaction username.
     - This parameter is mandatory when the data source is MRSHIVE, MRSHDFS, MRSHBASE, MRSKAFKA, FIHDFS, FIHIVE or FIKAFKA.
  entities.[N].content.rabbitmq_ssl_protocol
    string    RabbitMQ SSL authentication protocol.
     - TLS
  entities.[N].content.rabbitmq_virtual_host
    string    RabbitMQ virtual host.
  entities.[N].content.redis_database
    string    Redis data source type, which is a database ID containing only digits.
  entities.[N].content.sap_client
    string    SAP client ID.
  entities.[N].content.sap_sysnr
    string    SAP instance ID.
  entities.[N].content.sk
    string    Secret access key.
     - This parameter is mandatory when the data source is OBS or DIS.
  entities.[N].content.snmp_community
    string    SNMP community name, which is used as an authentication password for access to the SNMP management agent.
  entities.[N].content.snmp_network_protocol
    string    SNMP network protocol.
     - udp
     - tcp
  entities.[N].content.snmp_version
    integer    SNMP version number.
  entities.[N].content.ssl
    boolean    是否开启SSL认证
    - 连接MQS内网地址时，若MQS开启了SSL，请选择“是”
  entities.[N].content.ssl_auth_method
    string    Authentication method.
     This parameter is mandatory when the data source is ACTIVEMQ or ARTEMISMQ and SSL authentication is enabled.
     - one-way
     - two-way
  entities.[N].content.ssl_enable
    boolean    Whether to enable SSL authentication.
     - This parameter is mandatory when the data source is KAFKA. When accessing the MQS intranet address, if both SSL and VPC intranet plaintext access are enabled, set this parameter to No.
     - This parameter is mandatory when the data source is ARTEMISMQ, ACTIVEMQ, RABBITMQ, or IBMMQ.
     - This parameter is mandatory when the data source is HL7 and serves as the source.
  entities.[N].content.ssl_password
    string    SSL password or application secret.
     - This parameter is mandatory when the data source is KAFKA and SSL authentication is enabled.
  entities.[N].content.ssl_username
    string    SSL user name or application key.
     - This parameter is mandatory when the data source is KAFKA and SSL authentication is enabled.
  entities.[N].content.trust_store
    string    Public key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and and serves as the destination (position set to target) and SSL authentication is enabled.
  entities.[N].content.trust_store_file_type
    string    Type of a public key library file.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and serves as the destination (position set to target) and SSL authentication is enabled.
  entities.[N].content.trust_store_password
    string    Password of the public key library.
     - This parameter is mandatory when the data source is ACTIVEMQ, ARTEMISMQ, RABBITMQ, or IBMMQ and SSL authentication is enabled.
     - This parameter is mandatory when the data source is HL7 and serves as the destination (position set to target) and SSL authentication is enabled.
  entities.[N].content.url
    string    Connection string, indicating the access URL.
     - This parameter is mandatory when the data source is API, LDAP, or WEBSOCKE.
     - This parameter is mandatory when the data source is MYSQL, ORACLE, DB2, GAUSS200, GAUSS100, TAURUS or POSTGRESQL and mode is set to professional.
  entities.[N].content.user_name
    string    User name for accessing the service.
     - This parameter is mandatory when the data source is MYSQL, DWS, FTP, ORACLE, MONGODB, HANA, SQLSERVER, DB2, GAUSS200, GAUSS100, TAURUS, ACTIVEMQ, ARTEMISMQ, POSTGRESQL, RABBITMQ, SAP, IBMMQ or HIVE.
     - This parameter is mandatory when the data source is WEBSOCKET and the authentication mode is basicauth.
     - This parameter is mandatory when the data source is LDAP and the security authentication type (security_auth_type) is simple.
  entities.[N].create_time
    integer    Data source creation time.
  entities.[N].custom_plugin_id
    string    ID of the connector to which the data source belongs.
  entities.[N].datasource_id
    string    Data source ID.
  entities.[N].datasource_name
    string    Data source name
  entities.[N].datasource_type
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
  entities.[N].description
    string    Data source description.
  entities.[N].instance_id
    string    ID of the instance to which the data source belongs.
  entities.[N].update_time
    integer    Data source modification time.
  entities.[N].vpc_id
    string    ID of the VPC to which the data source belongs.
  size
    integer    Size of the returned object.
  total
    integer    Number of objects that meet the search criteria.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "app_id": "141bbdf5-131e-4111-898d-5a6292a2113b",
      "app_name": "app-zhe",
      "app_permission": [
        "read",
        "access",
        "delete",
        "modify"
      ],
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
  ],
  "size": "1,",
  "total": "658,"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
