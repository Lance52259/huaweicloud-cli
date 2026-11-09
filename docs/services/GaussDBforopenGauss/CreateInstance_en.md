# CreateInstance

This API is used to create enterprise edition and centralized instances.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --availability_zone
    required    string    body    AZ ID.The value cannot be empty. You can deploy GaussDB in the same AZ or across three different AZs, and use commas (,) to separate AZs. For example:To deploy GaussDB in the same AZ, enter three same AZ IDs. For example, enter **cn-north-4a,cn-north-4a,cn-north-4a**.To deploy GaussDB across three different AZs, enter three different AZ IDs.The value cannot be empty. For details, see [Regions and Endpoints] (https://developer.huaweicloud.com/intl/en-us/endpoint).
  --datastore.type
    required    string    body    DB engine. The value is case-insensitive and can be any of the following:
    
    GaussDB(for openGauss)
  --flavor_ref
    required    string    body    Specification code. The value cannot be empty.
  --ha.consistency
    required    string    body    Instance consistency type. This parameter is only available for distributed instances. Value: **strong** (strong consistency) or **eventual** (eventual consistency). The value is case-insensitive.
  --ha.mode
    required    string    body    For instances in the distributed deployment, the value is **enterprise**. For instances in the centralized deployment, the value is **centralization_standard**. It is case-insensitive.
  --ha.replication_mode
    required    string    body    Replication mode for the standby node.
    
    Valid value:
    
    **sync**
    
    Note:
    **sync** indicates synchronous replication.
  --name
    required    string    body    Instance name.
    Instances of the same type can have same names under the same tenant.
    
    The value can consist of 4 to 64 characters and starts with a letter. It is case-sensitive and contains only letters, digits, hyphens (-), and underscores (_).
  --password
    required    string    body    Database password. This parameter is mandatory.Valid value:The value can consist of 8 to 32 characters, including at least three of the following: uppercase letters, lowercase letters, digits, and special characters (~!@#%^*-_=+?,). 'Enter a strong password to improve security, preventing security risks such as brute force cracking. '
  --region
    required    string    body    Region ID.
    
    The value cannot be empty. For details, see [Regions and Endpoints] (https://developer.huaweicloud.com/intl/en-us/endpoint).
  --security_group_id
    required    string    body    Security group which the instance belongs to. To obtain this parameter value, use either of the following methods: If you do not need to specify a security group, contact customer service to apply for a whitelist.Method 1: Log in to the VPC console and view the security group ID on the security group details page.Method 2: Call the API used to query security group details. For details, see [Querying Security Group Details] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_sg01_0003.html).
  --subnet_id
    required    string    body    Network ID. To obtain this parameter value, use either of the following methods:Method 1: Log in to VPC console and click the target subnet on the **Subnets** tab page. You can view the network ID on the displayed page.Method 2: Call the API used to query subnets. For details, see [Querying Subnets] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).
  --volume.size
    required    integer    body    Disk size. For example, if this parameter is set to **40**, 40 GB of storage is allocated to the created instance.
    
    The value must be a multiple of (Number of shards x 40 GB), ranging from (Number of shards x 40 GB) to (Number of shards x 16 TB).
  --volume.type
    required    string    body    Disk type. Value: **ULTRAHIGH** (SSD storage) or **ESSD** (extreme SSD storage). The value is case-sensitive.
  --vpc_id
    required    string    body    VPC ID. To obtain this parameter value, use either of the following methods:Method 1: Log in to the VPC console and view the VPC ID in the VPC details.Method 2: Call the API used to query VPCs. For details, see [Querying VPCs] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).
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
    optional    string    body    Parameter template ID. If this parameter is not specified, the default parameter template is used.
  --coordinator_num
    optional    integer    body    This parameter is mandatory only for distributed instances. Number of CNs. Value range: **1** to **9** The number of CNs cannot exceed twice the number of shards.
  --datastore.version
    optional    string    body    DB engine version. If this parameter is not specified, the latest version is used by default.
  --disk_encryption_id
    optional    string    body    Key ID for disk encryption. This parameter is left blank by default.
  --enable_force_switch
    optional    boolean    body    Whether to enable forceful promotion of a standby node to the primary. **true**: The function is enabled. **false**: (default value) The function is disabled. Only DB instances of version 1.2.2 or later are supported.Note:Application scenario: To ensure high availability, when the primary node is faulty, the standby node is forcibly promoted to be the primary to provide services. However, some data may be lost. You are not advised not to use this function if you are not clear about the impact of data loss on services.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is suitable only for enterprise tenants.
  --ha.instance_mode
    optional    string    body    Specifies the product type of the instance to be created. When creating an instance of the enterprise edition, set this parameter to null or enterprise. When creating an instance of the basic edition, set instance_mode to basic. When creating an instance of the ecosystem edition, set instance_mode to ecology.
  --port
    optional    string    body    The port is used by applications to access the database. Value range: **1024** to **39998**. Default value: **8000**. The following ports are not allowed: 2378, 2379, 2380, 4999, 5000, 5999, 6000, 6001, 8097, 8098, 12016, 12017, 20049, 20050, 21731, 21732, 32122, 32123, and 32124.Currently, the default database port is **8000** and cannot be changed.
  --replica_num
    optional    integer    body    Number of replicas. The value can be **3**. If this parameter is not specified, the default value is **3**. Only DB instances of version 1.3.0 or later are supported.
  --sharding_num
    optional    integer    body    This parameter is mandatory only for distributed instances. Number of shards. Value range: **1* to **9**
  --time_zone
    optional    string    body    UTC time zone.
    
    If this parameter is not specified, the UTC time is used by default in the Chinese Mainland website.
    If this parameter is specified, the value ranges from UTC-12:00 to UTC+12:00 at the full hour. For example, the parameter can be **UTC+08:00** rather than **UTC+08:30**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateInstance --skeleton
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
      "type": "GaussDB(for openGauss)",
      "version": "1.4"
    },
    "disk_encryption_id": "string",
    "enable_force_switch": false,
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
hcloud GaussDBforopenGauss CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instance.id
    string    Instance ID.
  instance.name
    string    Instance name. Instances of the same type can have same names under the same tenant.
    
    The value consists of 4 to 64 characters and starts with a letter. It is case-insensitive and contains only letters, digits, hyphens (-), and underscores (_).
  instance.status
    string    Instance status. For example, **BUILD** indicates that the instance is being created.
    
    This parameter is returned only when pay-per-use instances are created.
  instance.datastore.type
    string    DB engine. The value is case-insensitive and can be any of the following:
    
    GaussDB(for openGauss)
  instance.datastore.version
    string    DB engine version.
  instance.ha.mode
    string    For distributed instances, the return value is **Enterprise** (enterprise edition). For primary/standby instances, the return value is **Ha** (primary/standby).
  instance.ha.replication_mode
    string    Replication mode for the standby node.
    
    Valid value:
    
    **sync**
    Note:
    **sync** indicates synchronous replication.
  instance.ha.consistency
    string    Reserved parameter, indicating instance consistency type. The value can be **strong** or **eventual**.
  instance.replica_num
    integer    Number of replicas.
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
    string    Database port, which is the same as the request parameter.
  instance.enterprise_project_id
    string    Project ID.
  instance.flavor_ref
    string    Specification code. The value cannot be empty.
  instance.volume.type
    string    Disk type.
    
    Its value is case-sensitive and can be:
    
    **ULTRAHIGH**: SSD storage.
    **ESSD**: extreme SSD storage.
  instance.volume.size
    integer    Disk size.When creating a distributed instance, you need to specify the size to be a multiple of (Number of shards x 40 GB), ranging from (Number of shards x 40 GB) to (Number of shards x 16 TB).
  instance.region
    string    Region ID.
  instance.availability_zone
    string    AZ ID.
  instance.vpc_id
    string    VPC ID.
  instance.subnet_id
    string    Network ID of the subnet.
  instance.security_group_id
    string    Security group to which the instance belongs.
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
    string    Instance creation task ID.
    
    This parameter is returned only when pay-per-use instances are created.
  order_id
    string    ID of the order for creating an instance.
    
    This parameter is returned only when you create a yearly/monthly instance.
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
      "type": "GaussDB(for openGauss)",
      "version": "1.1"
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
