# CreateDatabaseInstance

This API is used to create a GaussDB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --availability_zone
    required    string    body    **Definition**:
    AZ ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --datastore.type
    required    string    body    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  --flavor_ref
    required    string    body    **Definition**:
    Specification code.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --ha.consistency
    required    string    body    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --ha.mode
    required    string    body    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --ha.replication_mode
    required    string    body    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --name
    required    string    body    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --password
    required    string    body    **Definition**:
    Database password.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It can consist of 8 to 32 characters, including at least three of the following: uppercase letters, lowercase letters, digits, and special characters. Supported special characters: ~!@#%^\-_=+?,  A strong password helps improve security and mitigate potential threats like brute force attacks.
    **Default Value**:
    N/A
  --region
    required    string    body    **Definition**:
    Region ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --security_group_id
    required    string    body    **Definition**:
    Security group to which the instance belongs.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --subnet_id
    required    string    body    **Definition**:
    Network ID of the subnet.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --volume.size
    required    integer    body    Disk size. For example, if this parameter is set to **40**, 40 GB of storage is allocated to the created instance.
    
    The value must be a multiple of (Number of shards x 40 GB), ranging from (Number of shards x 40 GB) to (Number of shards x 16 TB).
  --volume.type
    required    string    body    Disk type. Value: **ULTRAHIGH** (SSD storage) or **ESSD** (extreme SSD storage). The value is case-sensitive.
  --vpc_id
    required    string    body    **Definition**:
    VPC ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_strategy.keep_days
    optional    integer    body    Retention days for specific backups.
    
    Value range: **0**-**732** Default value: **7**. If its value is **0**, the backups are stored for seven days.
  --backup_strategy.start_time
    optional    string    body    Backup time window. The creation of an automated backup will be triggered during the backup time window.
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
    
    The **HH** value must be 1 greater than the **hh** value.
    The values of **mm** and **MM** must be the same and must be set to **00**.
    Example value:
    
    - 08:00-09:00
    - 23:00-00:00
  --charge_info.charge_mode
    optional    string    body    Billing mode. **postPaid**: pay-per-use billing. **prePaid**: yearly/monthly billing.
  --charge_info.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    
    **true**: indicates that the order will be automatically paid.
    **false**: (default value) indicates that the order is manually paid.
  --charge_info.is_auto_renew
    optional    boolean    body    Whether automatic renewal is enabled for yearly/monthly instances. If you enable this function, the order will be automatically paid during the subscription renewal.
    The default renewal period is one month for monthly subscription and one year for yearly subscription. The renewal period can be configured as needed.
    
    **true**: indicates that automatic renewal is enabled.
    **false**: (default value) indicates that automatic renewal is disabled.
  --charge_info.period_num
    optional    integer    body    Subscription period. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    
    Valid value:
    
    If **period_type** is set to **month**, the parameter value ranges from **1** to **9**.
    If **period_type** is set to **year**, the parameter value ranges from **1** to **3**.
    
    When a floating-point value is transferred, the value is automatically truncated to an integer.
  --charge_info.period_type
    optional    string    body    Subscription period type. **month**: The service is subscribed by month. **year**: The service is subscribed by year.
    Note:
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
  --configuration_id
    optional    string    body    **Definition**:
    Parameter template ID. To obtain the value, see [Obtaining Parameter Templates](#EN-US_TOPIC_0000001977546618).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    If this parameter is not specified, the default parameter template is used and this parameter is not returned in the response body.
  --coordinator_num
    optional    integer    body    **Definition**:
    Number of CNs.
    **Constraints**:
    This parameter is available only for distributed instances. The number of CNs cannot exceed twice the number of shards.
    **Range**:
    [1,256]
    **Default Value**:
    N/A
  --datastore.version
    optional    string    body    **Definition**:
    DB engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --disk_encryption_id
    optional    string    body    **Definition**:
    Disk encryption key ID. This parameter is displayed only when the instance disk is encrypted.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --enable_force_switch
    optional    boolean    body    **Definition**:
    Whether to enable the function of forcibly promoting a standby node to primary.  NOTE  If the primary node fails, this function enables a standby node to be forcibly promoted to primary to provide services, ensuring the instance availability. When an instance is faulty, a forcible switchover enables the instance to run normally as soon as possible at the cost of losing some data. This is an escape method used when the instance is unavailable.
    **Constraints**:
    This function is available only for instances of version 1.2.2 or later.
    **Range**:
    true: The function of forcibly promoting a standby node to primary is enabled.  false: The function of forcibly promoting a standby node to primary is disabled.
    **Default Value**:
    false
  --enable_single_float_ip
    optional    boolean    body    **Definition**:
    Single private IP address policy.
    **Constraints**:
    This parameter is only available for centralized instances of V2.0-3.207 or later.
    **Range**:
    true: This policy is enabled. Only one floating IP address is bound to the primary node of a DB instance. If a primary/standby failover occurs, the floating IP address does not change.  false: The policy is disabled. Each node is bound to a floating IP address. If a primary/standby failover occurs, the floating IP addresses change.
    **Default Value**:
    false
  --enterprise_project_id
    optional    string    body    **Definition**:
    Enterprise project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --ha.instance_mode
    optional    string    body    **Definition**:
    Instance mode.
    **Constraints**:
    N/A
    **Range**:
    basic: basic edition  enterprise: enterprise edition
    **Default Value**:
    N/A
  --port
    optional    string    body    **Definition**:
    Database port, which is the same as the request parameter.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --replica_num
    optional    integer    body    **Definition**:
    Number of replicas.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sharding_num
    optional    integer    body    **Definition**:
    Number of shards.
    **Constraints**:
    This parameter is available only for distributed instances.
    **Range**:
    [1,256]
    **Default Value**:
    N/A
  --time_zone
    optional    string    body    **Definition**:
    Time zone.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss CreateDatabaseInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateDatabaseInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "cn-north-4a,cn-north-4a,cn-north-4a",
    "backup_strategy": {
      "keep_days": 0,
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "postPaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "month"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "coordinator_num": 1,
    "datastore": {
      "type": "GaussDB",
      "version": "V2.0-1.4"
    },
    "disk_encryption_id": "string",
    "enable_force_switch": false,
    "enable_single_float_ip": false,
    "enterprise_project_id": "string",
    "flavor_ref": "gaussdb.opengauss.ee.dn.m6.large.8.in",
    "ha": {
      "consistency": "strong",
      "instance_mode": "enterprise",
      "mode": "enterprise",
      "replication_mode": "sync"
    },
    "name": "string",
    "password": "string",
    "port": "3306",
    "region": "string",
    "replica_num": 3,
    "security_group_id": "string",
    "sharding_num": 1,
    "subnet_id": "string",
    "time_zone": "string",
    "volume": {
      "size": 40,
      "type": "ULTRAHIGH"
    },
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
hcloud GaussDBforopenGauss CreateDatabaseInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instance.id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.status
    string    **Definition**:
    Instance status.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.
    **Default Value**:
    N/A
  instance.datastore.type
    string    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  instance.datastore.version
    string    **Definition**:
    Service engine version, for example, 8.210.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.ha.mode
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.ha.replication_mode
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.ha.consistency
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.ha.consistency_protocol
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.replica_num
    integer    **Definition**:
    Number of replicas.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.backup_strategy.start_time
    string    Backup time window. The creation of an automated backup will be triggered during the backup time window.
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
    
    The **HH** value must be 1 greater than the **hh** value.
    The values of **mm** and **MM** must be the same and must be set to **00**.
    Example value:
    
    - 08:00-09:00
    - 23:00-00:00
  instance.backup_strategy.keep_days
    integer    Retention days for specific backup files.
    
    Value range: **1**-**732**
    
    If **backup_strategy** in the request body is empty, **7** is returned for **keep_days** by default.
  instance.port
    string    **Definition**:
    Database port, which is the same as the request parameter.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.enterprise_project_id
    string    **Definition**:
    Enterprise project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.flavor_ref
    string    **Definition**:
    Specification code.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.volume.type
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.volume.size
    integer    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.region
    string    **Definition**:
    Region ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.availability_zone
    string    **Definition**:
    AZ ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.vpc_id
    string    **Definition**:
    VPC ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.subnet_id
    string    **Definition**:
    Network ID of the subnet.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.security_group_id
    string    **Definition**:
    Security group to which the instance belongs.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance.charge_info.charge_mode
    string    Billing mode. **postPaid**: pay-per-use billing. **prePaid**: yearly/monthly billing.
  instance.charge_info.period_type
    string    Subscription period type. **month**: The service is subscribed by month. **year**: The service is subscribed by year.
    Note:
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
  instance.charge_info.period_num
    integer    Subscription period. This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    
    Valid value:
    
    If **period_type** is set to **month**, the parameter value ranges from **1** to **9**.
    If **period_type** is set to **year**, the parameter value ranges from **1** to **3**.
  instance.charge_info.is_auto_renew
    boolean    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid during the subscription renewal.
    
    **true**: indicates that automatic renewal is enabled.
    **false**: (default value) indicates that automatic renewal is disabled.
  instance.charge_info.is_auto_pay
    boolean    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    
    **true**: indicates that the order will be automatically paid.
    **false**: (default value) indicates that the order is manually paid.
  job_id
    string    **Definition**:
    ID of the job for creating an instance.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  order_id
    string    **Definition**:
    Order ID. This parameter is returned only for the creation of yearly/monthly instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance": {
    "availability_zone": "cn-north-4a,cn-north-4a,cn-north-4a",
    "backup_strategy": {
      "keep_days": 7,
      "start_time": "17:00-18:00"
    },
    "charge_info": {
      "charge_mode": "postPaid"
    },
    "datastore": {
      "type": "GaussDB",
      "version": "V2.0-1.1"
    },
    "flavor_ref": "gaussdb.opengauss.ee.dn.m6.2xlarge.8.in",
    "ha": {
      "consistency": "strong",
      "mode": "Enterprise",
      "replication_mode": "sync"
    },
    "id": "ad8cd1440aa94a02ae4580fcbebb3143in14",
    "name": "user1-v3-independent",
    "port": "8000",
    "region": "cn-north-4",
    "replica_num": 3,
    "security_group_id": "c6123999-8532-421c-9db6-e078013ff58f",
    "status": "BUILD",
    "subnet_id": "54a44bec-e36f-441e-86bb-d749ace9c189",
    "volume": {
      "size": 120,
      "type": "ULTRAHIGH"
    },
    "vpc_id": "1f011c32-2de2-4aa8-a161-9498dbcef329"
  },
  "job_id": "30f2790a-a5b6-4a13-a5ab-733c746609af"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
