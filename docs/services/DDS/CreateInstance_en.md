# CreateInstance

This API is used to create cluster, replica set, and single node instances.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    - Specifies the AZ ID.
    - The value cannot be empty.
  --datastore.storage_engine
    required    string    body    Specifies the storage engine. Currently, DDS supports the WiredTiger storage engine. The value is wiredTiger.
  --datastore.type
    required    string    body    Specifies the database type. The value is DDS-Community.
  --datastore.version
    required    string    body    Specifies the database version. Versions 3.4 or later are supported. The value is 3.4, 4.0, 4.2, 4.4, or 5.0.
  --flavor.[N].num
    required    string    body    Specifies node quantity.
    Valid value:
      - In a cluster instance, the number of mongos nodes ranges from 2 to 16.
      - In a cluster instance, the number of shard nodes ranges from 2 to 16.
      - shard: The value ranges from 2 to 16.
      - config: The value is 1.
      - replica: The number of nodes can be 3, 5, or 7.
      - single: The value is 1.
  --flavor.[N].spec_code
    required    string    body    Specifies the resource specification code.
  --flavor.[N].type
    required    string    body    Specifies the node type.
    Valid value:
      - For a cluster instance, the value can be mongos, shard, or config.
      - For a replica set instance, the value is replica.
      - For a single node instance, the value is single.
  --mode
    required    string    body    Specifies the instance type. Cluster, replica set, and single node instances are supported.
    Valid value:
      - Sharding
      - ReplicaSet
      - Single
  --name
    required    string    body    Specifies the DB instance name. The DB instance name of the same DB engine is unique for the same tenant.
    The value must be 4 to 64 characters in length and start with a letter (from A to Z or from a to z). It is case-sensitive and can contain only letters, digits (from 0 to 9), hyphens (-), and underscores (_).
  --region
    required    string    body    - Specifies the region ID.
    - TYou can select multiple AZs to create a cross-AZ cluster based on az_status returned by the API.
    -
  --security_group_id
    required    string    body    Specifies the security group ID.
  --subnet_id
    required    string    body    Specifies the network ID of the subnet.
  --vpc_id
    required    string    body    - Specifies the VPC ID.
    - The value cannot be empty.
  --backup_strategy.keep_days
    optional    string    body    Specifies the number of days to retain the generated backup files.
    The value range is from 0 to 732.
      - If this parameter is set to 0, the automated backup policy is not set.
      - If this parameter is not transferred, the automated backup policy is enabled by default. Backup files are stored for seven days by default.
  --backup_strategy.start_time
    optional    string    body    Specifies the backup time window. Automated backups will be triggered during the backup time window.
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
      - The HH value must be 1 greater than the hh value.
      - The values of mm and MM must be the same and must be set to 00, 15, 30, or 45.
  --charge_info.charge_mode
    optional    string    body    Billing mode. 
    Value range:
      - prePaid: indicates the yearly/monthly billing mode.
      - postPaid: indicates the pay-per-use billing mode.
  --charge_info.is_auto_pay
    optional    boolean    body    Payment method. When creating a yearly/monthly DB instance, you can specify whether to automatically pay with your account. This parameter does not affect the payment method of automatic renewal. 
    Value range:
      - true: indicates that the fee is automatically paid from the account.
      - false: indicates that the fee is manually paid from the account. This payment method is used by default.
  --charge_info.is_auto_renew
    optional    boolean    body    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid during the subscription renewal. 
    Value range:
      - true: indicates that the subscription is automatically renewed.
      - false: indicates that the subscription is not automatically renewed. The default value is false.
  --charge_info.period_num
    optional    integer    body    This parameter is valid and mandatory only when charge_mode is set to prePaid. Value range:
      - If period_type is set to year, the parameter value ranges from 1 to 3.
      - If period_type is set to month, the parameter value ranges from 1 to 9.
  --charge_info.period_type
    optional    string    body    Subscription period. This parameter is valid and mandatory only when charge_mode is set to prePaid. 
    Value range:
      - month: The service is subscribed by month.
      - year: The service is subscribed by year.
  --configurations.[N].configuration_id
    optional    string    body    Parameter group ID.
  --configurations.[N].type
    optional    string    body    Node type. Valid value:
    - For a cluster instance, the value can be mongos, shard, or config.
    - For a replica set instance, the value is replica.
  --disk_encryption_id
    optional    string    body    Specifies the key ID used for disk encryption. The string must comply with UUID regular expression rules.
    If this parameter is not transferred, disk encryption is not performed.
  --dss_pool_id
    optional    string    body    Specifies the dedicated storage ID of the DeC user. The value is left blank by default. Only DeC users support this parameter.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID.
  --flavor.[N].size
    optional    string    body    Specifies the disk size.
    The value must be a multiple of 10. The unit is GB.
      - For a cluster instance, the storage space of a shard node can be 10 to 2000 GB, and the config storage space is 20 GB. This parameter is invalid for mongos nodes. Therefore, you do not need to specify the storage space for mongos nodes.
      - For a replica set instance, the value ranges from 10 to 3000.
      - For a single node instance, the value ranges from 10 to 1000.
  --flavor.[N].storage
    optional    string    body    Specifies the disk type.
    Valid value: ULTRAHIGH, which indicates the type SSD.
      - This parameter is valid for the shard and config nodes of a cluster instance, replica set instances, and single node instances. This parameter is invalid for mongos nodes. Therefore, you do not need to specify the storage space for mongos nodes.
  --password
    optional    string    body    Specifies the database password.
    The value must be 8 to 32 characters in length and contain uppercase letters (A to Z), lowercase letters (a to z), digits (0 to 9), and special characters, such as ~!@#%^*-_=+?
    Enter a strong password to improve security, preventing security risks such as brute force cracking.
  --port
    optional    string    body    Database access port.
    Value range: 2100-9500, 27017, 27018, and 27019.
    If this parameter is not transferred, the port of the created DB instance is 8635 by default.
  --server_group_policies.[N]
    optional    array<string>    body    Specifies the names of the policies associated with the ECS group of the DeC user. Only DeC users support this parameter.
    The values are as follows:
       - anti-affinity indicates that anti-affinity deployment is enabled for the DDS instance. To ensure high availability, the primary, secondary, and hidden nodes are created on different physical machines.
       - If this parameter is not specified for Dec users, anti-affinity deployment is disabled by default.
  --ssl_option
    optional    string    body    Specifies whether to enable or disable SSL.
    Valid value:
    - The value 0 indicates that SSL is disabled by default.
    - The value 1 indicates that SSL is enabled by default.
    - If this parameter is not transferred, SSL is enabled by default.
  --tags.[N].key
    optional    string    body    Tag key.
    The value can contain a maximum of 36 unicode characters.
    The key cannot be left blank or an empty string.
    The character set is as follows: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags.[N].value
    optional    string    body    Tag value.
    It contains a maximum of 43 Unicode characters. The value can be an empty string.
    The character set is as follows: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "az1",
    "backup_strategy": {
      "keep_days": "string",
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": false,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "month"
    },
    "configurations": [
      {
        "configuration_id": "string",
        "type": "mongos"
      }
    ],
    "datastore": {
      "storage_engine": "wiredTiger",
      "type": "DDS-Community",
      "version": "string"
    },
    "disk_encryption_id": "string",
    "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
    "enterprise_project_id": "string",
    "flavor": [
      {
        "num": "string",
        "size": "string",
        "spec_code": "string",
        "storage": "string",
        "type": "mongos"
      }
    ],
    "mode": "string",
    "name": "string",
    "password": "string",
    "port": "string",
    "region": "string",
    "security_group_id": "string",
    "server_group_policies": [
      {}
    ],
    "ssl_option": "string",
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Indicates the DB instance ID.
  datastore.type
    string    Specifies the database type. The value is DDS-Community.
  datastore.version
    string    Specifies the database version. Versions 3.4 or later are supported. The value is 3.4, 4.0, 4.2, 4.4, or 5.0.
  datastore.storage_engine
    string    Specifies the storage engine. Currently, DDS supports the WiredTiger storage engine. The value is wiredTiger.
  name
    string    Indicates the DB instance name.
  created
    string    Indicates the creation time in the following format: yyyy-mm-dd hh:mm:ss.
  status
    string    Indicates the DB instance status. The value is creating.
  region
    string    Indicates the region ID, which is the same as the request parameter.
  availability_zone
    string    Indicates the AZ ID, which is the same as the request parameter.
  vpc_id
    string    Indicates the VPC ID, which is the same as the request parameter.
  subnet_id
    string    Indicates the network ID of the subnet, which is the same as the request parameter.
  security_group_id
    string    Indicates the network ID of the subnet, which is the same as the request parameter.
  port
    integer    Indicates the database port.
  disk_encryption_id
    string    Indicates the ID of the disk encryption key, which is the same as the request parameter.
  mode
    string    Indicates the instance type, which is the same as the request parameter.
  configurations.[N].type
    string    Node type. Valid value:
    - For a cluster instance, the value can be mongos, shard, or config.
    - For a replica set instance, the value is replica.
  configurations.[N].configuration_id
    string    Parameter group ID.
  flavor.[N].type
    string    Specifies the node type.
    Valid value:
      - For a cluster instance, the value can be mongos, shard, or config.
      - For a replica set instance, the value is replica.
      - For a single node instance, the value is single.
  flavor.[N].num
    string    Specifies node quantity.
    Valid value:
      - In a cluster instance, the number of mongos nodes ranges from 2 to 16.
      - In a cluster instance, the number of shard nodes ranges from 2 to 16.
      - shard: The value ranges from 2 to 16.
      - config: The value is 1.
      - replica: The number of nodes can be 3, 5, or 7.
      - single: The value is 1.
  flavor.[N].storage
    string    Specifies the disk type.
    Valid value: ULTRAHIGH, which indicates the type SSD.
      - This parameter is valid for the shard and config nodes of a cluster instance, replica set instances, and single node instances. This parameter is invalid for mongos nodes. Therefore, you do not need to specify the storage space for mongos nodes.
  flavor.[N].size
    string    Specifies the disk size.
    The value must be a multiple of 10. The unit is GB.
      - For a cluster instance, the storage space of a shard node can be 10 to 2000 GB, and the config storage space is 20 GB. This parameter is invalid for mongos nodes. Therefore, you do not need to specify the storage space for mongos nodes.
      - For a replica set instance, the value ranges from 10 to 3000.
      - For a single node instance, the value ranges from 10 to 1000.
  flavor.[N].spec_code
    string    Specifies the resource specification code.
  backup_strategy.start_time
    string    Specifies the backup time window. Automated backups will be triggered during the backup time window.
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
      - The HH value must be 1 greater than the hh value.
      - The values of mm and MM must be the same and must be set to 00, 15, 30, or 45.
  backup_strategy.keep_days
    string    Specifies the number of days to retain the generated backup files.
    The value range is from 0 to 732.
      - If this parameter is set to 0, the automated backup policy is not set.
      - If this parameter is not transferred, the automated backup policy is enabled by default. Backup files are stored for seven days by default.
  enterprise_project_id
    string    Indicates the enterprise project ID. If the value is 0, the resource belongs to the default enterprise project.
  ssl_option
    string    Indicates whether to enable SSL, which functions the same as the request parameter.
  dss_pool_id
    string    Indicates the DSS storage pool ID, which is the same as the request parameter.
  job_id
    string    Indicates the ID of the workflow for creating a DB instance.
  tags.[N].key
    string    Tag key.
    The value can contain a maximum of 36 unicode characters.
    The key cannot be left blank or an empty string.
    The character set is as follows: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  tags.[N].value
    string    Tag value.
    It contains a maximum of 43 Unicode characters. The value can be an empty string.
    The character set is as follows: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  order_id
    string    Order ID, which is returned only when an instance is billed on a yearly/monthly basis.
  charge_info.charge_mode
    string    Billing mode. 
    Value range:
      - prePaid: indicates the yearly/monthly billing mode.
      - postPaid: indicates the pay-per-use billing mode.
  charge_info.period_type
    string    Subscription period. This parameter is valid and mandatory only when charge_mode is set to prePaid. 
    Value range:
      - month: The service is subscribed by month.
      - year: The service is subscribed by year.
  charge_info.period_num
    integer    This parameter is valid and mandatory only when charge_mode is set to prePaid. Value range:
      - If period_type is set to year, the parameter value ranges from 1 to 3.
      - If period_type is set to month, the parameter value ranges from 1 to 9.
  charge_info.is_auto_renew
    boolean    Payment method. When creating a yearly/monthly DB instance, you can specify whether to automatically pay with your account. This parameter does not affect the payment method of automatic renewal. 
    Value range:
      - true: indicates that the fee is automatically paid from the account.
      - false: indicates that the fee is manually paid from the account. This payment method is used by default.
  charge_info.is_auto_pay
    boolean    Payment method. When creating a yearly/monthly DB instance, you can specify whether to automatically pay with your account. This parameter does not affect the payment method of automatic renewal. 
    Value range:
      - true: indicates that the fee is automatically paid from the account.
      - false: indicates that the fee is manually paid from the account. This payment method is used by default.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "availability_zone": "az1xahz",
  "backup_strategy": {
    "keep_days": "8",
    "start_time": "08:15-09:15"
  },
  "configurations": [
    {
      "configuration_id": "acb288dbd1174f26a8960b45591bd98apr02",
      "type": "mongos"
    },
    {
      "configuration_id": "5bca546f0be64b038124ef9cedd1bfa1pr02",
      "type": "shard"
    },
    {
      "configuration_id": "4d123b3ba8294921802b11bf4d8c5735pr02",
      "type": "config"
    }
  ],
  "created": "2019-01-16 09:34:36",
  "datastore": {
    "storage_engine": "wiredTiger",
    "type": "DDS-Community",
    "version": "3.2"
  },
  "disk_encryption_id": "2gfdsh-844a-4023-a776-fc5c5fb71fb4",
  "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4dd",
  "enterprise_project_id": "",
  "flavor": [
    {
      "num": 2,
      "spec_code": "dds.mongodb.c6.medium.4.mongos",
      "type": "mongos"
    },
    {
      "num": 2,
      "size": 20,
      "spec_code": "dds.mongodb.c6.medium.4.shard",
      "type": "shard"
    },
    {
      "num": 1,
      "size": 20,
      "spec_code": "dds.mongodb.c6.large.2.config",
      "type": "config"
    }
  ],
  "id": "39b6a1a278844ac48119d86512e0000bin02",
  "job_id": "c010abd0-48cf-4fa8-8cbc-090f093eaa2f",
  "mode": "Sharding",
  "name": "test-cluster-01",
  "region": "cn-xianhz-1",
  "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "ssl_option": "1",
  "status": "creating",
  "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "tags": [
    {
      "key": "dds001",
      "value": "dds001"
    }
  ],
  "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
