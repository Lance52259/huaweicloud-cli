# BatchUpdateJob

This API is used to modify task names or descriptions in batches and set exception notification.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/jobs/batch-modification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].alarm_notify.alarm_to_user
    optional    boolean    body    Whether to notify users of alarms.
  --jobs.[N].alarm_notify.delay_time
    optional    integer    body    Subscription delay, in seconds.
  --jobs.[N].alarm_notify.rpo_delay
    optional    integer    body    RPO delay.
  --jobs.[N].alarm_notify.rto_delay
    optional    integer    body    RTO delay.
  --jobs.[N].alarm_notify.subscriptions.[N].endpoints.[N]
    optional    array<string>    body    SMS or email list.
  --jobs.[N].alarm_notify.subscriptions.[N].protocol
    optional    string    body    Notification methods.sms: SMS; email: email.
  --jobs.[N].db_use_type
    optional    string    body    Migration type. The options are migration (real-time migration), sync (real-time synchronization), and cloudDataGuard (real-time DR).
  --jobs.[N].description
    optional    string    body    Task description. This parameter is mandatory when you modify the task description.
  --jobs.[N].engine_type
    optional    string    body    Engine type. This parameter is mandatory when this API is invoked to modify a task after the connection test. mysql: used for migration and synchronization. mongodb: used for migration. cloudDataGuard-mysql: used for DR
  --jobs.[N].is_recreate
    optional    boolean    body    Whether the task is a rebuilding task.
  --jobs.[N].is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only.
  --jobs.[N].job_direction
    optional    string    body    The migration direction. The value can be up (to the cloud and current cloud as standby in disaster recovery), down (out of cloud and current cloud as active in disaster recovery), or non-dbs (for self-built databases).
  --jobs.[N].name
    optional    string    body    Task name. This parameter is mandatory when you change the task name.
  --jobs.[N].net_type
    optional    string    body    Network type. This parameter is mandatory when you modify the interface after the connection test.
  --jobs.[N].node_type
    optional    string    body    Node specification type. This parameter is mandatory when this API is invoked to modify a task after the connection test. The value can be:
    - micro: minimum specification.
    - small: small specification.
    - medium: medium specification.
    - high: large specification.
    - xlarge: ultra-large specification.
    - 2xlarge: maximum specification.
  --jobs.[N].product_id
    optional    string    body    Product ID.
  --jobs.[N].replace_definer
    optional    boolean    body    Whether to migrate all Definers to the user. MySQL databases support this setting. This parameter is mandatory when this API is called to modify a task after the connection test.**true**: The Definers of all source database objects will be migrated to the user. Other users do not have permissions on database objects unless they are authorized.**false**: The Definers of all source database objects will not be changed. You need to migrate all accounts and permissions of the source database in the next step.
  --jobs.[N].source_endpoint.az_code
    optional    string    body    azCode of the AZ where the database is located.
  --jobs.[N].source_endpoint.cluster_mode
    optional    string    body    For MongoDB 4.0 or later, if the cluster instance cannot obtain the IP address of the sharded node, set source_endpoint to Sharding4.0+.
  --jobs.[N].source_endpoint.db_name
    optional    string    body    Service name. This parameter is mandatory when the source database is an Oracle database. The database name can be a maximum of 128 characters in length and cannot contain the following special characters: !<>&'\" The name of the backup database refers to the name of the database contained in the backup file. You can select one or more databases to be restored as required.
  --jobs.[N].source_endpoint.db_password
    optional    string    body    Database password.
  --jobs.[N].source_endpoint.db_port
    optional    integer    body    Database port. The value is an integer ranging from 1 to 65535.
  --jobs.[N].source_endpoint.db_type
    optional    string    body    Database type. This parameter is mandatory when this API is called to modify a task after the connection test.
  --jobs.[N].source_endpoint.db_user
    optional    string    body    Database user.
  --jobs.[N].source_endpoint.inst_id
    optional    string    body    RDS DB instance ID. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  --jobs.[N].source_endpoint.inst_name
    optional    string    body    Name of the RDS DB instance.
  --jobs.[N].source_endpoint.ip
    optional    string    body    Database IP address.
  --jobs.[N].source_endpoint.kafka_security_config.delegation_tokens
    optional    boolean    body    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  --jobs.[N].source_endpoint.kafka_security_config.enable_key_store
    optional    boolean    body    Whether to enable two-way SSL authentication.
  --jobs.[N].source_endpoint.kafka_security_config.endpoint_algorithm
    optional    string    body    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  --jobs.[N].source_endpoint.kafka_security_config.key_password
    optional    string    body    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  --jobs.[N].source_endpoint.kafka_security_config.key_store_key
    optional    string    body    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  --jobs.[N].source_endpoint.kafka_security_config.key_store_key_name
    optional    string    body    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  --jobs.[N].source_endpoint.kafka_security_config.key_store_password
    optional    string    body    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  --jobs.[N].source_endpoint.kafka_security_config.sasl_mechanism
    optional    string    body    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  --jobs.[N].source_endpoint.kafka_security_config.set_private_key_password
    optional    boolean    body    Whether to set the keystore private key password. The default value is false.
  --jobs.[N].source_endpoint.kafka_security_config.trust_store_key
    optional    string    body    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  --jobs.[N].source_endpoint.kafka_security_config.trust_store_key_name
    optional    string    body    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  --jobs.[N].source_endpoint.kafka_security_config.trust_store_password
    optional    string    body    Certificate password. This parameter is mandatory when a password is set for the certificate.
  --jobs.[N].source_endpoint.kafka_security_config.type
    optional    string    body    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  --jobs.[N].source_endpoint.mongo_ha_mode
    optional    string    body    Mongo HA mode.
  --jobs.[N].source_endpoint.project_id
    optional    string    body    Project ID of an RDS DB instance.
  --jobs.[N].source_endpoint.region
    optional    string    body    Region where the RDS DB instance is located. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  --jobs.[N].source_endpoint.safe_mode
    optional    integer    body    Running mode of an MRS cluster. Values:
    **0**: Normal cluster.
    **1**: Security cluster.
  --jobs.[N].source_endpoint.security_group_id
    optional    string    body    ID of the security group to which the database belongs.
  --jobs.[N].source_endpoint.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --jobs.[N].source_endpoint.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --jobs.[N].source_endpoint.ssl_cert_name
    optional    string    body    SSL certificate name.
  --jobs.[N].source_endpoint.ssl_cert_password
    optional    string    body    SSL certificate password. The certificate file name extension is .p12.
  --jobs.[N].source_endpoint.ssl_link
    optional    boolean    body    Whether SSL is enabled.
  --jobs.[N].source_endpoint.subnet_id
    optional    string    body    ID of the subnet where the database is located.
  --jobs.[N].source_endpoint.topic
    optional    string    body    Kafka topic name.
  --jobs.[N].source_endpoint.vpc_id
    optional    string    body    ID of the VPC where the database is located.
  --jobs.[N].store_db_info
    optional    boolean    body    Save the database information. This parameter must be set to true when the API is invoked after the connection test.
  --jobs.[N].tags.[N].key
    optional    string    body    Tag key. The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-). Set this parameter when you need to modify a tag.
  --jobs.[N].tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 43 characters, including letters, digits, underscores (_), and hyphens (-). Set this parameter when you need to modify a tag.
  --jobs.[N].target_endpoint.az_code
    optional    string    body    azCode of the AZ where the database is located.
  --jobs.[N].target_endpoint.cluster_mode
    optional    string    body    For MongoDB 4.0 or later, if the cluster instance cannot obtain the IP address of the sharded node, set source_endpoint to Sharding4.0+.
  --jobs.[N].target_endpoint.db_name
    optional    string    body    Service name. This parameter is mandatory when the source database is an Oracle database. The database name can be a maximum of 128 characters in length and cannot contain the following special characters: !<>&'\" The name of the backup database refers to the name of the database contained in the backup file. You can select one or more databases to be restored as required.
  --jobs.[N].target_endpoint.db_password
    optional    string    body    Database password.
  --jobs.[N].target_endpoint.db_port
    optional    integer    body    Database port. The value is an integer ranging from 1 to 65535.
  --jobs.[N].target_endpoint.db_type
    optional    string    body    Database type. This parameter is mandatory when this API is called to modify a task after the connection test.
  --jobs.[N].target_endpoint.db_user
    optional    string    body    Database user.
  --jobs.[N].target_endpoint.inst_id
    optional    string    body    RDS DB instance ID. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  --jobs.[N].target_endpoint.inst_name
    optional    string    body    Name of the RDS DB instance.
  --jobs.[N].target_endpoint.ip
    optional    string    body    Database IP address.
  --jobs.[N].target_endpoint.kafka_security_config.delegation_tokens
    optional    boolean    body    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  --jobs.[N].target_endpoint.kafka_security_config.enable_key_store
    optional    boolean    body    Whether to enable two-way SSL authentication.
  --jobs.[N].target_endpoint.kafka_security_config.endpoint_algorithm
    optional    string    body    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  --jobs.[N].target_endpoint.kafka_security_config.key_password
    optional    string    body    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  --jobs.[N].target_endpoint.kafka_security_config.key_store_key
    optional    string    body    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  --jobs.[N].target_endpoint.kafka_security_config.key_store_key_name
    optional    string    body    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  --jobs.[N].target_endpoint.kafka_security_config.key_store_password
    optional    string    body    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  --jobs.[N].target_endpoint.kafka_security_config.sasl_mechanism
    optional    string    body    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  --jobs.[N].target_endpoint.kafka_security_config.set_private_key_password
    optional    boolean    body    Whether to set the keystore private key password. The default value is false.
  --jobs.[N].target_endpoint.kafka_security_config.trust_store_key
    optional    string    body    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  --jobs.[N].target_endpoint.kafka_security_config.trust_store_key_name
    optional    string    body    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  --jobs.[N].target_endpoint.kafka_security_config.trust_store_password
    optional    string    body    Certificate password. This parameter is mandatory when a password is set for the certificate.
  --jobs.[N].target_endpoint.kafka_security_config.type
    optional    string    body    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  --jobs.[N].target_endpoint.mongo_ha_mode
    optional    string    body    Mongo HA mode.
  --jobs.[N].target_endpoint.project_id
    optional    string    body    Project ID of an RDS DB instance.
  --jobs.[N].target_endpoint.region
    optional    string    body    Region where the RDS DB instance is located. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  --jobs.[N].target_endpoint.safe_mode
    optional    integer    body    Running mode of an MRS cluster. Values:
    **0**: Normal cluster.
    **1**: Security cluster.
  --jobs.[N].target_endpoint.security_group_id
    optional    string    body    ID of the security group to which the database belongs.
  --jobs.[N].target_endpoint.ssl_cert_check_sum
    optional    string    body    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  --jobs.[N].target_endpoint.ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64.
  --jobs.[N].target_endpoint.ssl_cert_name
    optional    string    body    SSL certificate name.
  --jobs.[N].target_endpoint.ssl_cert_password
    optional    string    body    SSL certificate password. The certificate file name extension is .p12.
  --jobs.[N].target_endpoint.ssl_link
    optional    boolean    body    Whether SSL is enabled.
  --jobs.[N].target_endpoint.subnet_id
    optional    string    body    ID of the subnet where the database is located.
  --jobs.[N].target_endpoint.topic
    optional    string    body    Kafka topic name.
  --jobs.[N].target_endpoint.vpc_id
    optional    string    body    ID of the VPC where the database is located.
  --jobs.[N].task_type
    optional    string    body    Task mode. FULL_TRANS: full. FULL_INCR_TRANS: full + incremental. INCR_TRANS: incremental.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchUpdateJob/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchUpdateJob/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchUpdateJob/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  count
    integer    Total number.
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Indicates the status.
    - success: success
    - failed: failed
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
