# BatchCreateJobs

This API is used to create real-time migration, real-time synchronization, and real-time DR tasks in batches based on different request parameters.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-creation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].customize_sutnet_id
    required    string    body    The ID of the subnet where the DRS instance is located. The value is the ID of the subnet created in the same VPC as the destination database. The value is in UUID format.
  --jobs.[N].db_use_type
    required    string    body    The migration scenario. The value can be migration (real-time migration), sync (real-time synchronization), or cloudDataGuard (real-time disaster recovery).
  --jobs.[N].engine_type
    required    string    body    Engine type.
    - mysql: MySQL-to-MySQL migration and MySQL-to-MySQL synchronization
    - mongodb: MongoDB-to-DDS migration
    - cloudDataGuard-mysql: MySQL-to-MySQL DR
    - gaussdbv5: GaussDB synchronization
    - mysql-to-kafka: MySQL-to-Kafka synchronization
    - taurus-to-kafka: GaussDB(for MySQL)-to-Kafka synchronization
    - gaussdbv5ha-to-kafka: synchronization from GaussDB Primary/Standby to Kafka
    - postgresql: PostgreSQL-to-PostgreSQL synchronization
  --jobs.[N].job_direction
    required    string    body    The migration direction. The value can be up (to the cloud and current cloud as standby in disaster recovery), down (out of cloud and current cloud as active in disaster recovery), or non-dbs (for self-built databases).
  --jobs.[N].name
    required    string    body    The task name. The task name can be 4 to 50 characters in length. It is case-insensitive and can contain only letters, digits, hyphens (-), and underscores (_).
  --jobs.[N].net_type
    required    string    body    Network Type
  --jobs.[N].node_type
    required    string    body    Specification type. The value can be:
    - micro: minimum specification.
    - small: small specification.
    - medium: medium specification.
    - high: large specification.
    - xlarge: ultra-large specification.
    - 2xlarge: maximum specification.
    You can obtain the values supported in a specific scenario by calling the API for [Querying Available Node Specifications](https://support.huaweicloud.com/intl/en-us/api-drs/drs_03_0239.html).
  --jobs.[N].task_type
    required    string    body    Migration mode. The value can be **FULL_TRANS** (full migration), **FULL_INCR_TRANS** (full and incremental migration), or **INCR_TRANS** (incremental migration). In single-active DR scenarios, only **FULL_INCR_TRANS** is supported.
  --jobs.[N].bind_eip
    optional    boolean    body    Whether an EIP is bound. This parameter is mandatory and its value is true when the network type is EIP.
  --jobs.[N].charging_mode
    optional    string    body    Billing mode. If this parameter is left blank, pay-per-use is used by default.
    The value can be:
    **period**: indicates the yearly/monthly billing mode.
    **on_demand**: indicates the pay-per-use billing mode.
  --jobs.[N].description
    optional    string    body    Task description.
    **Constraints**: The task description can contain a maximum of 256 characters and cannot contain the following special characters: !<>'&"\
  --jobs.[N].expired_days
    optional    string    body    Number of days before an abnormal sync task stops automatically. The value ranges from 14 to 100. If this parameter is not transferred, the default value is 14.
  --jobs.[N].is_open_fast_clean
    optional    boolean    body    Specifies whether to enable binlog clearing for RDS for MySQL/MariaDB. If this parameter is not transferred, the default value **false** is used, indicating that quick binlog clearing is disabled.
  --jobs.[N].is_target_readonly
    optional    boolean    body    Whether the destination DB instance can be read-only. This parameter is valid only when the destination DB instance is a MySQL DB instance and the job_direction value is up. In the DR scenario, this parameter is mandatory and set to true if the current cloud is a standby cloud. If this parameter is not specified, the default value is true.
  --jobs.[N].master_az
    optional    string    body    AZ where the primary task is located. You can obtain the value by calling the API for querying AZs where flavors are not sold out.
    - This parameter takes effect when both **master_az** and **slave_az** are specified.
    - MySQL and gaussdbv5ha-to-kafka are supported.
  --jobs.[N].multi_write
    optional    boolean    body    - This parameter is mandatory when **db_use_type** is set to **cloudDataGuard**. If the DR type is dual-active, the value of **muti_write** is **true**. Otherwise, the value is **false**.- When **db_use_type** is set to other values, **muti_write** is optional.
  --jobs.[N].node_num
    optional    integer    body    The number of nodes. For a MongoDB database, this parameter indicates the number of source shards. This parameter is mandatory when the source database is a cluster. The value ranges from 1 to 32. The default value is 2 for MySQL dual-active DR.
  --jobs.[N].period_order.is_auto_renew
    optional    integer    body    Whether auto renewal is enabled.
    The value can be:
    **0**: indicates that automatic renewal is disabled.
    **1**: indicates that automatic renewal is enabled.
  --jobs.[N].period_order.period_num
    optional    integer    body    Number of subscription periods.
    The value can be:
    If **period_type** is set to **2** (month), the value ranges from **1** to **9**.
    - If **period_type** is **3** (year), the value ranges from **1** to **3**.
  --jobs.[N].period_order.period_type
    optional    integer    body    Subscription period type.
    The value can be:
    **2**: indicates that the service is subscribed by month.
    **3**: indicates that the service is subscribed by year.
  --jobs.[N].product_id
    optional    string    body    Product ID.
  --jobs.[N].public_ip_list.[N].id
    optional    string    body    ID of a specified EIP.
  --jobs.[N].public_ip_list.[N].public_ip
    optional    string    body    Specifying an EIP.
  --jobs.[N].public_ip_list.[N].type
    optional    string    body    Type of a task with an EIP bound.
    - master/slave.
    - master.
  --jobs.[N].slave_az
    optional    string    body    AZ where the standby task is located. You can obtain the value by calling the API for querying AZs where flavors are not sold out.
    - This parameter takes effect when both **master_az** and **slave_az** are specified.
    - MySQL and gaussdbv5ha-to-kafka are supported.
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
  --jobs.[N].sys_tags.[N].key
    optional    string    body    Tag key. The value can contain a maximum of 36 characters, including letters, digits, underscores (_), and hyphens (-). Set this parameter when you need to modify a tag.
  --jobs.[N].sys_tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 43 characters, including letters, digits, underscores (_), and hyphens (-). Set this parameter when you need to modify a tag.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchCreateJobs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchCreateJobs/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchCreateJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].name
    string    Task name.
  results.[N].status
    string    Task status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task failed to be created. **CONFIGURATION**: The task is being configured. **WAITING_FOR_START**: The task is waiting for starting. **RELEASE_RESOURCE_COMPLETE**: The task is completed. **DELETED**: The task is deleted. **INCRE_TRANSFER_STARTED**: The incremental migration is in progress. **INCRE_TRANSFER_FAILED**: The incremental migration failed. **FULL_TRANSFER_STARTED**: The full migration is in progress. **FULL_TRANSFER_COMPLETE**: The full migration is completed. **PAUSING**: The task is paused. **FULL_TRANSFER_FAILED**: The full migration failed.
  results.[N].create_time
    string    Creation time (timestamp).
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  results.[N].child_ids.[N]
    array<string>    Subtask ID. This parameter is returned when a subtask exists.
  count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 202)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
