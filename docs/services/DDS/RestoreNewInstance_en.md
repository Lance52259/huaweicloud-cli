# RestoreNewInstance

This API is used to restore a backup to a new DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST 01 /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    Specifies the AZ ID.
  --flavor.[N].num
    required    string    body    Specifies node quantity.
    Valid value:
      - In a cluster instance, the number of mongos nodes ranges from 2 to 32.
      - In a cluster instance, the number of shard nodes ranges from 2 to 32.
      - shard: The value ranges from 2 to 32.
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
  --name
    required    string    body    Specifies the DB instance name. The DB instance name of the same DB engine is unique for the same tenant.
    The value must be 4 to 64 characters in length and start with a letter (from A to Z or from a to z). It is case-sensitive and can contain only letters, digits (from 0 to 9), hyphens (-), and underscores (_).
  --security_group_id
    required    string    body    Specifies the ID of the security group where a specified DB instance belongs to.
  --subnet_id
    required    string    body    Specifies the subnet ID.
  --vpc_id
    required    string    body    Specifies the VPC ID.
    The value cannot be empty. The string length and whether the string complying with UUID regular expression rules are verified.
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
    optional    string    body    Specifies the DSS storage pool ID of the DeC user. The value is left blank by default. Only DeC users can set this parameter.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID.
  --flavor.[N].size
    optional    string    body    Specifies the disk size.
    The value must be a multiple of 10. The unit is GB.
      - For a cluster instance, the storage space of a shard node can be 10 to 2000 GB, and the config storage space is 20 GB. This parameter is invalid for mongos nodes. Therefore, you do not need to specify the storage space for mongos nodes.
      - For a replica set instance, the value ranges from 10 to 3000.
      - For a single node instance, the value ranges from 10 to 1000.
  --password
    optional    string    body    Specifies the database password.
    The value must be 8 to 32 characters in length and contain uppercase letters (A to Z), lowercase letters (a to z), digits (0 to 9), and special characters, such as ~!@#%^*-_=+?
    Enter a strong password to improve security, preventing security risks such as brute force cracking.
    If this parameter is not transferred, set a password for the instance before connecting to the instance.
  --restore_point.backup_id
    optional    string    body    Specifies the ID of the backup to be restored. This parameter must be specified when the backup file is used for restoration.
    When type is not mandatory, backup_id is mandatory.
  --restore_point.instance_id
    optional    string    body    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
    - This parameter is optional when type is set to backup.
    - This parameter is mandatory when type is set to timestamp.
  --restore_point.restore_time
    optional    string    body    Specifies the time point of data restoration in the UNIX timestamp. The unit is millisecond and the time zone is UTC.
    When type is mandatory, restore_time is mandatory.
  --restore_point.type
    optional    string    body    Specifies the recovery mode. The enumerated values are as follows:
    - backup: indicates restoration from backup files. In this mode, backup_id is mandatory when type is optional.
    - timestamp: indicates point-in-time restoration. In this mode, restore_time is mandatory when type is mandatory.
  --server_group_policies.[N]
    optional    array<string>    body    Specifies the names of the policies associated with the ECS group of the DeC user.
    Available values include:
       - anti-affinity indicates that anti-affinity deployment is enabled for the DDS instance. To ensure high availability, the primary, secondary, and hidden nodes are created on different physical machines.
       - If this parameter is not transferred for DeC users, anti-affinity deployment is disabled by default. Only DeC users can set this parameter.
  --ssl_option
    optional    string    body    Specifies whether to enable or disable SSL.
    Valid value:
    - The value 0 indicates that SSL is disabled by default.
    - The value 1 indicates that SSL is enabled by default.
    - If this parameter is not transferred, SSL is enabled by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS RestoreNewInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS RestoreNewInstance --skeleton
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
    "disk_encryption_id": "string",
    "dss_pool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
    "enterprise_project_id": "string",
    "flavor": [
      {
        "num": "string",
        "size": "string",
        "spec_code": "string",
        "type": "mongos"
      }
    ],
    "name": "string",
    "password": "string",
    "restore_point": {
      "backup_id": "string",
      "instance_id": "string",
      "restore_time": "string",
      "type": "string"
    },
    "security_group_id": "string",
    "server_group_policies": [
      {}
    ],
    "ssl_option": "string",
    "subnet_id": "string",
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
hcloud DDS RestoreNewInstance --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Indicates the VPC ID, which is the same as the request parameter.
  security_group_id
    string    Indicates the ID of the security group to which the instance belongs, which is the same as the request parameter.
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
      - In a cluster instance, the number of mongos nodes ranges from 2 to 32.
      - In a cluster instance, the number of shard nodes ranges from 2 to 32.
      - shard: The value ranges from 2 to 32.
      - config: The value is 1.
      - replica: The number of nodes can be 3, 5, or 7.
      - single: The value is 1.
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
    string    Indicates the DSS storage pool ID of the DeC user.
  job_id
    string    Indicates the ID of the workflow for creating a DB instance.
  order_id
    string    ID of an order for creating an instance. This parameter is returned only for a yearly/monthly instance.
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
  "availability_zone": "bbb",
  "backup_strategy": {
    "keep_days": "8",
    "start_time": "08:15-09:15"
  },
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
      "num": "2",
      "spec_code": "dds.mongodb.c6.medium.4.mongos",
      "type": "mongos"
    },
    {
      "num": "2",
      "size": "20",
      "spec_code": "dds.mongodb.c6.medium.4.shard",
      "type": "shard"
    },
    {
      "num": "1",
      "size": "20",
      "spec_code": "dds.mongodb.c6.large.2.config",
      "type": "config"
    }
  ],
  "id": "39b6a1a278844ac48119d86512e0000bin02",
  "job_id": "c010abd0-48cf-4fa8-8cbc-090f093eaa2f",
  "mode": "Sharding",
  "name": "test-cluster-01",
  "region": "aaa",
  "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "ssl_option": "1",
  "status": "creating",
  "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
