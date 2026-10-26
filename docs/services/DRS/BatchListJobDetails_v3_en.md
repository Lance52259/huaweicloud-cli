# BatchListJobDetails

This API is used to query task details in batches by task ID.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Querying task details in batches.
  --page_req.cur_page
    optional    integer    body    Current page number, which cannot exceed the maximum number of pages.
  --page_req.per_page
    optional    integer    body    Number of items on each page. If this parameter is set to 0, all items are obtained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchListJobDetails/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchListJobDetails/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchListJobDetails/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of tasks.
  results.[N].id
    string    Task ID.
  results.[N].parent_id
    string    Parent task ID.
  results.[N].name
    string    Task name
  results.[N].status
    string    Specifies the job status.
    - CREATING: The task is being created.
    - CREATE_FAILED: The creation fails.
    - CONFIGURATION: being configured
    - STARTJOBING: starting
    - WAITING_FOR_START: The task is waiting to be started.
    - START_JOB_FAILED: The startup fails.
    - PAUSING: suspended
    - FULL_TRANSFER_STARTED: full start (initialization in DR scenarios)
    - FULL_TRANSFER_FAILED: full failure (initialization failure in DR scenarios)
    - FULL_TRANSFER_COMPLETE: full completion. In the DR scenario, the initialization is complete.
    - INCRE_TRANSFER_STARTED: Incremental backup starts. In DR scenarios, the value is DR.
    - INCRE_TRANSFER_FAILED: The incremental backup fails. In the DR scenario, the DR is abnormal.
    - RELEASE_RESOURCE_STARTED: The task is being stopped.
    - RELEASE_RESOURCE_FAILED: Stop task failed.
    - RELEASE_RESOURCE_COMPLETE: The task is stopped.
    - REBUILD_NODE_STARTED: The fault is being rectified.
    - REBUILD_NODE_FAILED: The fault fails to be rectified.
    - CHANGE_JOB_STARTED: The task is being changed.
    - CHANGE_JOB_FAILED: Change task failed.
    - DELETED: The task is deleted.
    - CHILD_TRANSFER_STARTING: The subtask is being started.
    - CHILD_TRANSFER_STARTED: The subtask is being migrated.
    - CHILD_TRANSFER_COMPLETE: The subtask migration is complete.
    - CHILD_TRANSFER_FAILED: Failed to edit the subtask.
    - RELEASE_CHILD_TRANSFER_STARTED: The subtask is being edited.
    - RELEASE_CHILD_TRANSFER_COMPLETE: The subtask has been edited.
    - NODE_UPGRADE_START: The upgrade starts.
    - NODE_UPGRADE_COMPLETE: The upgrade is complete.
    - NODE_UPGRADE_FAILED: The upgrade fails.
  results.[N].description
    string    Description.
  results.[N].create_time
    string    Creation time, in timestamp format.
  results.[N].task_type
    string    Migration type
  results.[N].source_endpoint.db_type
    string    Database type. This parameter is mandatory when this API is called to modify a task after the connection test.
  results.[N].source_endpoint.az_code
    string    azCode of the AZ where the database is located.
  results.[N].source_endpoint.region
    string    Region where the RDS DB instance is located. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].source_endpoint.inst_id
    string    RDS DB instance ID. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].source_endpoint.vpc_id
    string    ID of the VPC where the database is located.
  results.[N].source_endpoint.subnet_id
    string    ID of the subnet where the database is located.
  results.[N].source_endpoint.security_group_id
    string    ID of the security group to which the database belongs.
  results.[N].source_endpoint.project_id
    string    Project ID of an RDS DB instance.
  results.[N].source_endpoint.db_name
    string    Service name. This parameter is mandatory when the source database is an Oracle database. The database name can be a maximum of 128 characters in length and cannot contain the following special characters: !<>&'\" The name of the backup database refers to the name of the database contained in the backup file. You can select one or more databases to be restored as required.
  results.[N].source_endpoint.db_password
    string    Database password.
  results.[N].source_endpoint.db_port
    integer    Database port. The value is an integer ranging from 1 to 65535.
  results.[N].source_endpoint.db_user
    string    Database user.
  results.[N].source_endpoint.inst_name
    string    Name of the RDS DB instance.
  results.[N].source_endpoint.ip
    string    Database IP address.
  results.[N].source_endpoint.mongo_ha_mode
    string    Mongo HA mode.
  results.[N].source_endpoint.safe_mode
    integer    Running mode of an MRS cluster. Values:
    **0**: Normal cluster.
    **1**: Security cluster.
  results.[N].source_endpoint.ssl_cert_password
    string    SSL certificate password. The certificate file name extension is .p12.
  results.[N].source_endpoint.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  results.[N].source_endpoint.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  results.[N].source_endpoint.ssl_cert_name
    string    SSL certificate name.
  results.[N].source_endpoint.ssl_link
    boolean    Whether SSL is enabled.
  results.[N].source_endpoint.topic
    string    Kafka topic name.
  results.[N].source_endpoint.cluster_mode
    string    For MongoDB 4.0 or later, if the cluster instance cannot obtain the IP address of the sharded node, set source_endpoint to Sharding4.0+.
  results.[N].source_endpoint.kafka_security_config.type
    string    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  results.[N].source_endpoint.kafka_security_config.trust_store_key_name
    string    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].source_endpoint.kafka_security_config.trust_store_key
    string    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].source_endpoint.kafka_security_config.trust_store_password
    string    Certificate password. This parameter is mandatory when a password is set for the certificate.
  results.[N].source_endpoint.kafka_security_config.endpoint_algorithm
    string    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  results.[N].source_endpoint.kafka_security_config.sasl_mechanism
    string    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  results.[N].source_endpoint.kafka_security_config.delegation_tokens
    boolean    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  results.[N].source_endpoint.kafka_security_config.enable_key_store
    boolean    Whether to enable two-way SSL authentication.
  results.[N].source_endpoint.kafka_security_config.key_store_key
    string    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].source_endpoint.kafka_security_config.key_store_key_name
    string    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].source_endpoint.kafka_security_config.key_store_password
    string    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  results.[N].source_endpoint.kafka_security_config.set_private_key_password
    boolean    Whether to set the keystore private key password. The default value is false.
  results.[N].source_endpoint.kafka_security_config.key_password
    string    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  results.[N].dmq_endpoint.db_type
    string    Database type. This parameter is mandatory when this API is called to modify a task after the connection test.
  results.[N].dmq_endpoint.az_code
    string    azCode of the AZ where the database is located.
  results.[N].dmq_endpoint.region
    string    Region where the RDS DB instance is located. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].dmq_endpoint.inst_id
    string    RDS DB instance ID. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].dmq_endpoint.vpc_id
    string    ID of the VPC where the database is located.
  results.[N].dmq_endpoint.subnet_id
    string    ID of the subnet where the database is located.
  results.[N].dmq_endpoint.security_group_id
    string    ID of the security group to which the database belongs.
  results.[N].dmq_endpoint.project_id
    string    Project ID of an RDS DB instance.
  results.[N].dmq_endpoint.db_name
    string    Service name. This parameter is mandatory when the source database is an Oracle database. The database name can be a maximum of 128 characters in length and cannot contain the following special characters: !<>&'\" The name of the backup database refers to the name of the database contained in the backup file. You can select one or more databases to be restored as required.
  results.[N].dmq_endpoint.db_password
    string    Database password.
  results.[N].dmq_endpoint.db_port
    integer    Database port. The value is an integer ranging from 1 to 65535.
  results.[N].dmq_endpoint.db_user
    string    Database user.
  results.[N].dmq_endpoint.inst_name
    string    Name of the RDS DB instance.
  results.[N].dmq_endpoint.ip
    string    Database IP address.
  results.[N].dmq_endpoint.mongo_ha_mode
    string    Mongo HA mode.
  results.[N].dmq_endpoint.safe_mode
    integer    Running mode of an MRS cluster. Values:
    **0**: Normal cluster.
    **1**: Security cluster.
  results.[N].dmq_endpoint.ssl_cert_password
    string    SSL certificate password. The certificate file name extension is .p12.
  results.[N].dmq_endpoint.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  results.[N].dmq_endpoint.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  results.[N].dmq_endpoint.ssl_cert_name
    string    SSL certificate name.
  results.[N].dmq_endpoint.ssl_link
    boolean    Whether SSL is enabled.
  results.[N].dmq_endpoint.topic
    string    Kafka topic name.
  results.[N].dmq_endpoint.cluster_mode
    string    For MongoDB 4.0 or later, if the cluster instance cannot obtain the IP address of the sharded node, set source_endpoint to Sharding4.0+.
  results.[N].dmq_endpoint.kafka_security_config.type
    string    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  results.[N].dmq_endpoint.kafka_security_config.trust_store_key_name
    string    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].dmq_endpoint.kafka_security_config.trust_store_key
    string    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].dmq_endpoint.kafka_security_config.trust_store_password
    string    Certificate password. This parameter is mandatory when a password is set for the certificate.
  results.[N].dmq_endpoint.kafka_security_config.endpoint_algorithm
    string    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  results.[N].dmq_endpoint.kafka_security_config.sasl_mechanism
    string    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  results.[N].dmq_endpoint.kafka_security_config.delegation_tokens
    boolean    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  results.[N].dmq_endpoint.kafka_security_config.enable_key_store
    boolean    Whether to enable two-way SSL authentication.
  results.[N].dmq_endpoint.kafka_security_config.key_store_key
    string    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].dmq_endpoint.kafka_security_config.key_store_key_name
    string    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].dmq_endpoint.kafka_security_config.key_store_password
    string    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  results.[N].dmq_endpoint.kafka_security_config.set_private_key_password
    boolean    Whether to set the keystore private key password. The default value is false.
  results.[N].dmq_endpoint.kafka_security_config.key_password
    string    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  results.[N].source_sharding.[N].db_type
    string    Database type. This parameter is mandatory when this API is called to modify a task after the connection test.
  results.[N].source_sharding.[N].az_code
    string    azCode of the AZ where the database is located.
  results.[N].source_sharding.[N].region
    string    Region where the RDS DB instance is located. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].source_sharding.[N].inst_id
    string    RDS DB instance ID. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].source_sharding.[N].vpc_id
    string    ID of the VPC where the database is located.
  results.[N].source_sharding.[N].subnet_id
    string    ID of the subnet where the database is located.
  results.[N].source_sharding.[N].security_group_id
    string    ID of the security group to which the database belongs.
  results.[N].source_sharding.[N].project_id
    string    Project ID of an RDS DB instance.
  results.[N].source_sharding.[N].db_name
    string    Service name. This parameter is mandatory when the source database is an Oracle database. The database name can be a maximum of 128 characters in length and cannot contain the following special characters: !<>&'\" The name of the backup database refers to the name of the database contained in the backup file. You can select one or more databases to be restored as required.
  results.[N].source_sharding.[N].db_password
    string    Database password.
  results.[N].source_sharding.[N].db_port
    integer    Database port. The value is an integer ranging from 1 to 65535.
  results.[N].source_sharding.[N].db_user
    string    Database user.
  results.[N].source_sharding.[N].inst_name
    string    Name of the RDS DB instance.
  results.[N].source_sharding.[N].ip
    string    Database IP address.
  results.[N].source_sharding.[N].mongo_ha_mode
    string    Mongo HA mode.
  results.[N].source_sharding.[N].safe_mode
    integer    Running mode of an MRS cluster. Values:
    **0**: Normal cluster.
    **1**: Security cluster.
  results.[N].source_sharding.[N].ssl_cert_password
    string    SSL certificate password. The certificate file name extension is .p12.
  results.[N].source_sharding.[N].ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  results.[N].source_sharding.[N].ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  results.[N].source_sharding.[N].ssl_cert_name
    string    SSL certificate name.
  results.[N].source_sharding.[N].ssl_link
    boolean    Whether SSL is enabled.
  results.[N].source_sharding.[N].topic
    string    Kafka topic name.
  results.[N].source_sharding.[N].cluster_mode
    string    For MongoDB 4.0 or later, if the cluster instance cannot obtain the IP address of the sharded node, set source_endpoint to Sharding4.0+.
  results.[N].source_sharding.[N].kafka_security_config.type
    string    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  results.[N].source_sharding.[N].kafka_security_config.trust_store_key_name
    string    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].source_sharding.[N].kafka_security_config.trust_store_key
    string    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].source_sharding.[N].kafka_security_config.trust_store_password
    string    Certificate password. This parameter is mandatory when a password is set for the certificate.
  results.[N].source_sharding.[N].kafka_security_config.endpoint_algorithm
    string    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  results.[N].source_sharding.[N].kafka_security_config.sasl_mechanism
    string    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  results.[N].source_sharding.[N].kafka_security_config.delegation_tokens
    boolean    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  results.[N].source_sharding.[N].kafka_security_config.enable_key_store
    boolean    Whether to enable two-way SSL authentication.
  results.[N].source_sharding.[N].kafka_security_config.key_store_key
    string    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].source_sharding.[N].kafka_security_config.key_store_key_name
    string    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].source_sharding.[N].kafka_security_config.key_store_password
    string    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  results.[N].source_sharding.[N].kafka_security_config.set_private_key_password
    boolean    Whether to set the keystore private key password. The default value is false.
  results.[N].source_sharding.[N].kafka_security_config.key_password
    string    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  results.[N].target_endpoint.db_type
    string    Database type. This parameter is mandatory when this API is called to modify a task after the connection test.
  results.[N].target_endpoint.az_code
    string    azCode of the AZ where the database is located.
  results.[N].target_endpoint.region
    string    Region where the RDS DB instance is located. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].target_endpoint.inst_id
    string    RDS DB instance ID. This parameter is mandatory when an RDS DB instance is used. In DR scenarios, this parameter is mandatory in source_endpoint when job_direction is down and is mandatory in target_endpoint when job_direction is up.
  results.[N].target_endpoint.vpc_id
    string    ID of the VPC where the database is located.
  results.[N].target_endpoint.subnet_id
    string    ID of the subnet where the database is located.
  results.[N].target_endpoint.security_group_id
    string    ID of the security group to which the database belongs.
  results.[N].target_endpoint.project_id
    string    Project ID of an RDS DB instance.
  results.[N].target_endpoint.db_name
    string    Service name. This parameter is mandatory when the source database is an Oracle database. The database name can be a maximum of 128 characters in length and cannot contain the following special characters: !<>&'\" The name of the backup database refers to the name of the database contained in the backup file. You can select one or more databases to be restored as required.
  results.[N].target_endpoint.db_password
    string    Database password.
  results.[N].target_endpoint.db_port
    integer    Database port. The value is an integer ranging from 1 to 65535.
  results.[N].target_endpoint.db_user
    string    Database user.
  results.[N].target_endpoint.inst_name
    string    Name of the RDS DB instance.
  results.[N].target_endpoint.ip
    string    Database IP address.
  results.[N].target_endpoint.mongo_ha_mode
    string    Mongo HA mode.
  results.[N].target_endpoint.safe_mode
    integer    Running mode of an MRS cluster. Values:
    **0**: Normal cluster.
    **1**: Security cluster.
  results.[N].target_endpoint.ssl_cert_password
    string    SSL certificate password. The certificate file name extension is .p12.
  results.[N].target_endpoint.ssl_cert_check_sum
    string    The checksum value of the SSL certificate, which is used for backend verification. This parameter is mandatory for secure connection to the source database.
  results.[N].target_endpoint.ssl_cert_key
    string    SSL certificate content, which is encrypted using Base64.
  results.[N].target_endpoint.ssl_cert_name
    string    SSL certificate name.
  results.[N].target_endpoint.ssl_link
    boolean    Whether SSL is enabled.
  results.[N].target_endpoint.topic
    string    Kafka topic name.
  results.[N].target_endpoint.cluster_mode
    string    For MongoDB 4.0 or later, if the cluster instance cannot obtain the IP address of the sharded node, set source_endpoint to Sharding4.0+.
  results.[N].target_endpoint.kafka_security_config.type
    string    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  results.[N].target_endpoint.kafka_security_config.trust_store_key_name
    string    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].target_endpoint.kafka_security_config.trust_store_key
    string    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  results.[N].target_endpoint.kafka_security_config.trust_store_password
    string    Certificate password. This parameter is mandatory when a password is set for the certificate.
  results.[N].target_endpoint.kafka_security_config.endpoint_algorithm
    string    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  results.[N].target_endpoint.kafka_security_config.sasl_mechanism
    string    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  results.[N].target_endpoint.kafka_security_config.delegation_tokens
    boolean    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  results.[N].target_endpoint.kafka_security_config.enable_key_store
    boolean    Whether to enable two-way SSL authentication.
  results.[N].target_endpoint.kafka_security_config.key_store_key
    string    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].target_endpoint.kafka_security_config.key_store_key_name
    string    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  results.[N].target_endpoint.kafka_security_config.key_store_password
    string    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  results.[N].target_endpoint.kafka_security_config.set_private_key_password
    boolean    Whether to set the keystore private key password. The default value is false.
  results.[N].target_endpoint.kafka_security_config.key_password
    string    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  results.[N].net_type
    string    Network Type
  results.[N].failed_reason
    string    Failure cause.
  results.[N].inst_info.engine_type
    string    Engine type.
  results.[N].inst_info.inst_type
    string    Instance type.
    Values: **common**, **high**, and **ultrahigh**
  results.[N].inst_info.ip
    string    Private IP address of the replication instance.
  results.[N].inst_info.public_ip
    string    EIP of the replication instance.
  results.[N].inst_info.start_time
    string    Scheduled start time of a replication instance task.
  results.[N].inst_info.status
    string    Replication instance status.
  results.[N].inst_info.volume_size
    integer    Storage space of a replication instance.
  results.[N].actual_start_time
    string    Start time, in timestamp format.
  results.[N].full_transfer_complete_time
    string    Full migration completion time, in timestamp format.
  results.[N].update_time
    string    Update time, in timestamp format.
  results.[N].job_direction
    string    Task directions.
  results.[N].db_use_type
    string    Migration scenario.
    **migration**: real-time migration.
    **sync**: real-time synchronization.
    **cloudDataGuard**: real-time disaster recovery.
  results.[N].need_restart
    boolean    Effective upon Restart
  results.[N].is_target_readonly
    boolean    Whether the destination instance is restricted to read-only.
  results.[N].conflict_policy
    string    Conflict policy.
    **stop**: The conflict fails.
    **overwrite**: Conflicting data is overwritten.
    **ignore**: The conflict is ignored.
  results.[N].filter_ddl_policy
    string    DDL filtering policy.
    - **drop_database**: Filter drop_database.
    - **drop_databasefilter_all**: Filter all DDLs.
    - **""**: no filter.
  results.[N].speed_limit.[N].begin
    string    Start time (UTC) of flow control. The start time is an integer in hh:mm format and the minutes part is ignored. hh indicates the hour, for example, 01:00.
  results.[N].speed_limit.[N].end
    string    End time. It is the UTC time and must end with 59 in minute section. The format is hh:mm, and the hour consists of two digits, for example, 05:59.
  results.[N].speed_limit.[N].speed
    string    Flow control. The value ranges from 1 to 9999, in MB/s.
  results.[N].speed_limit.[N].is_utc
    boolean    Whether the UTC time is used.
  results.[N].schema_type
    string    Migration schemes.
    - **Replication**: primary/secondary replication.
    - **Tungsten**: Log parsing.
    - **PGBaseBackup**: PostgreSQL backup.
  results.[N].node_num
    integer    The number of nodes.
  results.[N].object_switch
    boolean    Whether to select objects.
  results.[N].master_job_id
    string    Main task ID.
  results.[N].full_mode
    string    Full snapshot mode.
  results.[N].struct_trans
    boolean    Whether to migrate the structure.
  results.[N].index_trans
    boolean    Whether to migrate indexes.
  results.[N].replace_definer
    boolean    Whether to replace the definer with the user of the destination database.
  results.[N].migrate_user
    boolean    Whether to migrate users.
  results.[N].sync_database
    boolean    Whether to perform database-level synchronization.
  results.[N].error_code
    string    Error code.
  results.[N].error_message
    string    Error message.
  results.[N].target_root_db.db_name
    string    Database name.
  results.[N].target_root_db.db_encoding
    string    Encoding format.
  results.[N].az_code
    string    AZ where the node is located.
  results.[N].vpc_id
    string    VPC to which the node belongs.
  results.[N].subnet_id
    string    Subnet where the node is located.
  results.[N].security_group_id
    string    Security group to which the node belongs.
  results.[N].multi_write
    boolean    Whether the task is a multi-active DR task. The value is true when the task is a dual-active DR task.
  results.[N].support_ip_v6
    boolean    Whether IPv6 is supported.
  results.[N].inherit_id
    string    Inherited task ID, which is used for the Oracle_Mrskafka link.
  results.[N].gtid
    string    GTID set of breakpoints.
  results.[N].alarm_notify.subscriptions.[N].endpoints.[N]
    array<string>    SMS or email list.
  results.[N].alarm_notify.subscriptions.[N].protocol
    string    Notification methods.sms: SMS; email: email.
  results.[N].alarm_notify.topic_name
    string    Topic name.
  results.[N].alarm_notify.delay_time
    integer    Subscription delay.
  results.[N].alarm_notify.rto_delay
    integer    RTO delay.
  results.[N].alarm_notify.rpo_delay
    integer    RPO delay.
  results.[N].alarm_notify.alarm_to_user
    boolean    Whether to notify users of alarms.
  results.[N].incre_start_position
    string    Start point of an incremental task.
  results.[N].is_multi_az
    boolean    Indicates whether the task is an active/standby task.
  results.[N].az_name
    string    AZ name of the node.
  results.[N].master_az
    string    Active AZ of the active/standby task.
  results.[N].slave_az
    string    Standby AZ of the active/standby task.
  results.[N].node_role
    string    Primary/Standby role of a task.
  results.[N].period_order.status
    string    Order status.
    **INITIALIZATION**: initialized; **AWAITING_AUDIT**: to be reviewed; **AWAITING_REFUND**: to be refunded; **PROCESSING**: being processed; **CANCELED**: canceled; **COMPLETED**: completed; **AWAITING_PAID**: to be paid; **AWAITING_APPROVE**: to be approved; **UNORDERED**: not ordered; **FROZEN_CAN_RENEW**: frozen and can be renewed; **FROZEN_CAN_UNSUBSCRIBE**: frozen and can be unsubscribed; **FROZEN_POLICE**: frozen due to security reasons; **FROZEN_CAN_RENEW_FREE**: frozen, can be renewed, and can be stopped; **FROZEN_CAN_FREE**: frozen and can be stopped; **LOCK_RESOURCE**: resource locking
  results.[N].period_order.order_id
    string    Order ID.
  results.[N].period_order.charging_mode
    integer    Billing mode.
  results.[N].period_order.period_type
    integer    Subscription period type.
  results.[N].period_order.period_num
    integer    Number of subscription periods.
  results.[N].period_order.is_auto_renew
    integer    Whether to enable automatic renewal.
  results.[N].period_order.eff_time
    string    Time when the resource takes effect (Time when the resource is created).
  results.[N].period_order.exp_time
    string    Expiration time.
  results.[N].object_infos.[N].id
    string    If **type** is set to **database**, set this parameter to the database name. If **type** is set to **table** or **view**, set this parameter to the example value.
  results.[N].object_infos.[N].parent_id
    string    Database name. This parameter is mandatory when **type** is set to **table** or **view**.
  results.[N].object_infos.[N].type
    string    Type.
    **table**: table name, **function**: function, **database**: schema, **procedure**: stored procedure
  results.[N].object_infos.[N].name
    string    Database object name, including the database name, table name, and view name.
  results.[N].object_infos.[N].alias_name
    string    Alias, which is the new mapped name.
  results.[N].original_job_direction
    string    Task direction.
    The value can be:
    - **up**: to-the-cloud scenarios and DR scenarios where the current cloud is the standby.
    - **down**: out-of-cloud scenarios and DR scenarios where the current cloud is the active.
    - **non-dbs**: self-built databases.
  results.[N].data_transformation.total_count
    integer    Total number of processed data records.
  results.[N].data_transformation.filter_conditions.[N].transformation_info.transformation_type
    string    - The processing rule value is **contentConditionalFilter**.
    - The configuration rule value is **configConditionalFilter**.
  results.[N].data_transformation.filter_conditions.[N].transformation_info.value
    string    Filter criteria. The processing rule value is a SQL statement, and the configuration rule value is config. The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.db_table_name
    string    Database name and table name.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.db_name
    string    Database name. The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.table_name
    string    Table name. The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.col_names
    string    Column name The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.prim_key_or_index
    string    Primary key or unique index The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.indexs
    string    Index that requires optimization. The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].config_transformation.values
    string    Filtering criteria. The value contains a maximum of 256 characters.
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].id
    string    Database object, database table name, and filter type name. For example, the format is db1-*-*-tb1-*-*---conditionFilter--.
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].data_transformation_type
    string    contentConditionalFilter: Configuration for common row filtering;
    configConditionalFilter: Configuration for advanced row filtering.
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].db_name
    string    Database name.
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].schema_name
    string    Schema name.
  results.[N].data_transformation.filter_conditions.[N].data_transformation_object_infos.[N].table_name
    string    Table name.
  results.[N].tags.[N].key
    string    Tag key.
    "key1" : "value1",
    "key2" : "value2"
  results.[N].tags.[N].value
    string    Tag value.
  results.[N].public_ip_list.[N].id
    string    ID of a specified EIP.
  results.[N].public_ip_list.[N].public_ip
    string    Specifying an EIP.
  results.[N].public_ip_list.[N].type
    string    Type of a task with an EIP bound.
    - master/slave.
    - master.
  results.[N].bind_public_ip_state
    string    Whether an EIP is successfully bound.
  results.[N].children.[N].id
    string    Subtask ID.
  results.[N].children.[N].name
    string    Subtask name.
  results.[N].is_open_fast_clean
    boolean    Specifies whether to enable binlog clearing for RDS for MySQL/MariaDB.
  results.[N].job_kernel_direction
    string    Kernel direction of the DR task. The value can be **up** (to the cloud) and **down** (out of the cloud). When the task is in the switchover state, the direction is opposite to that of the DR task. Otherwise, the direction is the same.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
