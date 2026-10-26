# BatchSwitchover

This API is used to perform a batch primary/standby switchover.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-switchover`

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
    required    array<string>    body    Requests of task details IDs for batch primary/standby switchover tasks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchSwitchover/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchSwitchover/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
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
hcloud DRS BatchSwitchover/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].job_id
    string    Task ID.
  results.[N].updated_at
    string    Update time, in the format yyyy-MM-dd'T'HH:mm:ss'Z'.
  results.[N].source_db.id
    string    Database ID.
  results.[N].source_db.obj_id
    string    Object ID.
  results.[N].source_db.instance_name
    string    Name of the RDS DB instance.
  results.[N].source_db.db_type
    string    Database type.
  results.[N].source_db.db_user
    string    Database user.
  results.[N].source_db.db_password
    string    Database password.
  results.[N].source_db.manage_ip
    string    Management IP address.
  results.[N].source_db.traffic_ip
    string    Traffic IP address.
  results.[N].source_db.db_port
    integer    Database port.
  results.[N].source_db.region
    string    Region where the RDS DB instance is deployed.
  results.[N].source_db.created_at
    string    Creation date, in the format yyyy-MM-dd'T'HH:mm:ss'Z'.
  results.[N].source_db.updated_at
    string    Modification date, in the format yyyy-MM-dd'T'HH:mm:ss'Z'.
  results.[N].source_db.ip
    string    Private IP address of the replication instance.
  results.[N].source_db.public_ip
    string    EIP of the replication instance.
  results.[N].source_db.az_code
    string    AZ code.
  results.[N].source_db.security_group_id
    string    ID of the security group where the source database resides.
  results.[N].source_db.subnet_id
    string    ID of the subnet where the source database resides.
  results.[N].source_db.vpc_id
    string    ID of the VPC where the source database resides.
  results.[N].source_db.volume_size
    integer    Storage space of a replication instance.
  results.[N].source_db.full_trans_user_pwd
    string    Ciphertext password of the user for full migration.
  results.[N].source_db.increment_trans_user_pwd
    string    Ciphertext password of the incremental migration user.
  results.[N].source_db.ssl_link
    boolean    Whether SSL is enabled.
  results.[N].source_db.ssl_cert_key
    string    SSL certificate content.
  results.[N].source_db.ssl_cert_name
    string    SSL certificate name.
  results.[N].source_db.ssl_cert_check_sum
    string    Checksum value of the SSL certificate content.
  results.[N].source_db.ssl_cert_password
    string    SSL certificate password, in ciphertext.
  results.[N].source_db.db_version
    string    DB engine version.
  results.[N].source_db.mongo_ha_mode
    string    Mongo HA mode.
    - Sharding cluster
    - ReplicaSet
    - ReplicaSingle (single node)
  results.[N].source_db.project_id
    string    Project ID of an RDS DB instance.
  results.[N].source_db.cluster_mode
    string    multinode cluster
    - Single: single-node RDS
    - Ha: active/standby RDS
    - GR: finance edition RDS
    - Sharding: MongoDB cluster or DDM mode. The default value is Sharding.
    - Sharding4.0+: The MongoDB cluster version is 4.0 or later. By default, the MongoDB cluster is not sharded.
    - ReplicaSet: MongoDB replica set and Replica RDS read replica
    - ReplicaSingle: MongoDB single node
    - Cluster: cluster
    - Independent: gaussdbv5 independent mode
    - Combined: gaussdbv5 Combined mode
    - Distributed: distributed taurus
    - NoSharding: non-cluster mode
  results.[N].source_db.instance_id
    string    ID of an RDS DB instance.
  results.[N].source_db.db_name
    string    Oracle service name.
  results.[N].source_db.topic
    string    Name of the mrskafka topic.
  results.[N].source_db.safe_mode
    integer    Whether to enable Kerberos authentication for MRS Kafka.
    - **0**: non-security authentication.
    - **1**: Security authentication.
  results.[N].source_db.kerberos_vo.krb5_conf_file
    string    krb5 configuration file.
  results.[N].source_db.kerberos_vo.key_tab_file
    string    Key file.
  results.[N].source_db.kerberos_vo.domain_name
    string    Domain name.
  results.[N].source_db.kerberos_vo.user_principal
    string    Kerberos user object.
  results.[N].source_db.multi_write_db_id
    string    ID of the multi-write database.
  results.[N].target_db.id
    string    Database ID.
  results.[N].target_db.obj_id
    string    Object ID.
  results.[N].target_db.instance_name
    string    Name of the RDS DB instance.
  results.[N].target_db.db_type
    string    Database type.
  results.[N].target_db.db_user
    string    Database user.
  results.[N].target_db.db_password
    string    Database password.
  results.[N].target_db.manage_ip
    string    Management IP address.
  results.[N].target_db.traffic_ip
    string    Traffic IP address.
  results.[N].target_db.db_port
    integer    Database port.
  results.[N].target_db.region
    string    Region where the RDS DB instance is deployed.
  results.[N].target_db.created_at
    string    Creation date, in the format yyyy-MM-dd'T'HH:mm:ss'Z'.
  results.[N].target_db.updated_at
    string    Modification date, in the format yyyy-MM-dd'T'HH:mm:ss'Z'.
  results.[N].target_db.ip
    string    Private IP address of the replication instance.
  results.[N].target_db.public_ip
    string    EIP of the replication instance.
  results.[N].target_db.az_code
    string    AZ code.
  results.[N].target_db.security_group_id
    string    ID of the security group where the source database resides.
  results.[N].target_db.subnet_id
    string    ID of the subnet where the source database resides.
  results.[N].target_db.vpc_id
    string    ID of the VPC where the source database resides.
  results.[N].target_db.volume_size
    integer    Storage space of a replication instance.
  results.[N].target_db.full_trans_user_pwd
    string    Ciphertext password of the user for full migration.
  results.[N].target_db.increment_trans_user_pwd
    string    Ciphertext password of the incremental migration user.
  results.[N].target_db.ssl_link
    boolean    Whether SSL is enabled.
  results.[N].target_db.ssl_cert_key
    string    SSL certificate content.
  results.[N].target_db.ssl_cert_name
    string    SSL certificate name.
  results.[N].target_db.ssl_cert_check_sum
    string    Checksum value of the SSL certificate content.
  results.[N].target_db.ssl_cert_password
    string    SSL certificate password, in ciphertext.
  results.[N].target_db.db_version
    string    DB engine version.
  results.[N].target_db.mongo_ha_mode
    string    Mongo HA mode.
    - Sharding cluster
    - ReplicaSet
    - ReplicaSingle (single node)
  results.[N].target_db.project_id
    string    Project ID of an RDS DB instance.
  results.[N].target_db.cluster_mode
    string    multinode cluster
    - Single: single-node RDS
    - Ha: active/standby RDS
    - GR: finance edition RDS
    - Sharding: MongoDB cluster or DDM mode. The default value is Sharding.
    - Sharding4.0+: The MongoDB cluster version is 4.0 or later. By default, the MongoDB cluster is not sharded.
    - ReplicaSet: MongoDB replica set and Replica RDS read replica
    - ReplicaSingle: MongoDB single node
    - Cluster: cluster
    - Independent: gaussdbv5 independent mode
    - Combined: gaussdbv5 Combined mode
    - Distributed: distributed taurus
    - NoSharding: non-cluster mode
  results.[N].target_db.instance_id
    string    ID of an RDS DB instance.
  results.[N].target_db.db_name
    string    Oracle service name.
  results.[N].target_db.topic
    string    Name of the mrskafka topic.
  results.[N].target_db.safe_mode
    integer    Whether to enable Kerberos authentication for MRS Kafka.
    - **0**: non-security authentication.
    - **1**: Security authentication.
  results.[N].target_db.kerberos_vo.krb5_conf_file
    string    krb5 configuration file.
  results.[N].target_db.kerberos_vo.key_tab_file
    string    Key file.
  results.[N].target_db.kerberos_vo.domain_name
    string    Domain name.
  results.[N].target_db.kerberos_vo.user_principal
    string    Kerberos user object.
  results.[N].target_db.multi_write_db_id
    string    ID of the multi-write database.
  results.[N].job_direction
    string    Task direction.
    - In the cloud DR scenario, the local cloud is the standby cloud.
    - In the cloud DR scenario, the local cloud is the primary cloud.
    - Self-built non-dbs
  results.[N].is_target_readonly
    boolean    Whether the destination database is read-only.
  results.[N].error_msg
    string    Error message.
  results.[N].error_code
    string    Error code.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "is_target_readonly": false,
      "job_direction": "down",
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "source_db": {
        "az_code": "az3xahz",
        "cluster_mode": "Single",
        "created_at": "2020-12-16T12:09:54Z",
        "db_name": null,
        "db_password": "******",
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "db_version": "5.7.31",
        "full_trans_user_pwd": "******",
        "id": "2706a49b-6dd0-4b70-b2a8-36cf0034703d",
        "increment_trans_user_pwd": "******",
        "instance_id": "3efbb0f1241f429e8e1d8f99ab094c7ain01",
        "instance_name": "rds-zw-source",
        "ip": "192.168.1.144",
        "kerberos_vo": null,
        "manage_ip": null,
        "mongo_ha_mode": null,
        "multi_write_db_id": null,
        "obj_id": "0b51710fd4e54d6bb90ab91bf68f86efno01",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "public_ip": "******",
        "region": "cn-xianhz-1",
        "safe_mode": null,
        "security_group_id": "652cbe2d-d487-407e-b666-d01948b33879",
        "ssl_cert_check_sum": null,
        "ssl_cert_key": null,
        "ssl_cert_name": null,
        "ssl_cert_password": null,
        "ssl_link": false,
        "subnet_id": "c6f66ccb-be7a-499e-aa8a-1389355e67a8",
        "topic": null,
        "traffic_ip": "192.168.1.144",
        "updated_at": "2020-12-18T06:33:09Z",
        "volume_size": null,
        "vpc_id": "7c73a425-885b-4e54-a0e6-ef9ee271a1db"
      },
      "target_db": {
        "az_code": "az3xahz",
        "cluster_mode": "Single",
        "created_at": "2020-12-16T12:09:55Z",
        "db_name": null,
        "db_password": "******",
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "db_version": "5.7.31",
        "full_trans_user_pwd": "******",
        "id": "81ca3c57-029b-4a37-8f2d-2ee5f128ef9d",
        "increment_trans_user_pwd": "******",
        "instance_id": "a3ab61173b1b4533b8c3dfc2bb3ec828in01",
        "instance_name": "rds-zw-target",
        "ip": "192.168.1.60",
        "kerberos_vo": null,
        "manage_ip": null,
        "mongo_ha_mode": null,
        "multi_write_db_id": null,
        "obj_id": "b46e908dbbb44bb3b17f0a75c908d1d7no01",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "public_ip": "******",
        "region": "cn-xianhz-1",
        "safe_mode": null,
        "security_group_id": "652cbe2d-d487-407e-b666-d01948b33879",
        "ssl_cert_check_sum": null,
        "ssl_cert_key": null,
        "ssl_cert_name": null,
        "ssl_cert_password": null,
        "ssl_link": false,
        "subnet_id": "c6f66ccb-be7a-499e-aa8a-1389355e67a8",
        "topic": null,
        "traffic_ip": "192.168.1.60",
        "updated_at": "2020-12-18T06:33:08Z",
        "volume_size": 40,
        "vpc_id": "7c73a425-885b-4e54-a0e6-ef9ee271a1db"
      },
      "updated_at": "2020-12-18T06:38:37Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
