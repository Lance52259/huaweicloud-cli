# CreateRestoreInstance

This API is used to restore data to a new DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 02 /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --availability_zone
    required    string    body    AZ ID. If the DB instance is not a single instance, you need to specify an AZ for each node of the instance and separate the AZs with commas (,).
     For details about the value, see OpenAPI Querying Database Specifications (https://console.huaweicloud.com/apiexplorer/#/openapi/RDS/doc?. api=ListFlavors) az_desc field in the response body.
  --flavor_ref
    required    string    body    Specification code. The value cannot be empty.
     To obtain the value, call the API for [querying database specifications] (https://support.huaweicloud.com/intl/en-us/api-rds/rds_06_0002.html) and select the specification code whose **az_status** is normal.
  --name
    required    string    body    DB instance name
     DB instances of the same type can have the same name under the same tenant. Valid value:
     - For MySQL, the DB instance name must be 4 to 64 characters long, start with a letter, and contain only letters (case-sensitive), digits, hyphens (-), and underscores (_).
     - For PostgreSQL and Microsoft SQL Server, the DB instance name must be 4 to 64 characters long, start with a letter, and contain only letters (case-sensitive), digits, hyphens (-), and underscores (_).
  --volume.size
    required    integer    body    Volume size in GB
     Its value must be an integer multiple of 10 and the value range is from 40 GB to 4,000 GB.
     
     If you want to create a DB instance with storage space up to 6,000 GB or scale it up to 10,000 GB, contact customer service to apply for the permission.
     
     Note: This parameter is invalid for read replicas. The volume size of read replicas is the same as that of the primary DB instance by default.
  --volume.type
    required    string    body    Volume type
     Its value can be any of the following and is case-sensitive:
     - **COMMON**: SATA type.
     - **HIGH**: SAS type.
     - **ULTRAHIGH**: SSD type.
     - **ULTRAHIGHPRO**: ultra-high I/O (advanced) type, which is supported only for ultra-high performance (advanced) DB instances (permission required).
     - **CLOUDSSD**: cloud SSD type, which is supported only for general-purpose and dedicated DB instances.
     - **LOCALSSD**: local SSD type.
     - **ESSD**: extreme SSD storage. This storage type is supported only with dedicated DB instances.
  --backup_strategy.keep_days
    optional    integer    body    Retention days for specific backups
     
     The value range is from 0 to 732. If this parameter is not specified or set to **0**, the automated backup policy is disabled. To extend the retention period, contact customer service. Automated backups can be retained for up to 2,562 days.
     
     Note: The automated backup policy cannot be disabled for primary/standby DB instances of Microsoft SQL Server.
  --backup_strategy.start_time
    optional    string    body    Backup time window. Automated backups will be triggered during the backup time window.
     
     The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
     
     The **HH** value must be 1 greater than the **hh** value.
     The values of **mm** and **MM** must be the same and must be set to any of the following: **00**, **15**, **30**, or **45**.
  --charge_info.charge_mode
    optional    string    body    Billing mode
     
     Value range:
     
     - **prePaid**: indicates the yearly/monthly billing mode.
     - **postPaid**: indicates the pay-per-use billing mode.
  --charge_info.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid when yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
     
     - **true**: indicates the order will be automatically paid.
     - **false**: indicates the order will be manually paid. The default value is **false**.
  --charge_info.is_auto_renew
    optional    boolean    body    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid.
     
     - **true**: indicates that automatic renewal is enabled.
     - **false**: indicates that automatic renewal is disabled. The default value is **false**.
  --charge_info.period_num
    optional    integer    body    Subscription period. This parameter is valid and mandatory if **charge_mode** is set to **prePaid**.
     
     Value range:
     
     When **period_type** is set to **month**, the parameter value ranges from **1** to **9**.
     When **period_type** is set to **year**, the parameter value ranges from **1** to **3**.
  --charge_info.period_type
    optional    string    body    Subscription type
     
     Value range:
     
     - **month**: indicates that the service is subscribed by month.
     - **year**: indicates that the service is subscribed by year.
  --collation
    optional    string    body    This parameter is available only to Microsoft SQL Server DB instances. Value range: character sets obtained in "Querying the Available SQL Server Character Set".
     Value range: character sets obtained in [Querying the Available SQL Server Character Set] (https://support.huaweicloud.com/intl/en-us/ae-ad-1-api-rds/rds_05_0010.html)
  --configuration_id
    optional    string    body    Parameter template ID. The value can be obtained by calling the API for [obtaining a parameter template list] (https://support.huaweicloud.com/intl/en-us/api-rds/rds_09_0301.html)
  --data_vip
    optional    string    body    Floating IP address of a DB instance. Currently, only IPv4 addresses are supported.
     To obtain this parameter value, use either of the following methods:
     - Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. View the subnet CIDR block and select an unoccupied IP address.
     - Method 2: Query the private IP addresses through the VPC API and select the IP address whose **device_owner** is left blank. For details, see [Querying Private IP Addresses] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_privateip_0003.html)
  --datastore.complete_version
    optional    string    body    Complete version number. This parameter is returned only when the DB engine is MySQL or PostgreSQL.
  --datastore.type
    optional    string    body    DB engine. Its value can be any of the following and is case-insensitive:
     - **MySQL**
     - **PostgreSQL**
     - **SQLServer**
     - **MariaDB**
  --datastore.version
    optional    string    body    DB engine version
     - MySQL: 5.6, 5.7, and 8.0 are supported. Example value: 5.7. MySQL 8.0 is available only for users with the required permission. You can contact customer service to apply for the permission.
     
     - PostgreSQL: 9.5, 9.6, 10, and 11 are supported. Example value: 9.6.
     
     - Microsoft SQL Server: 2017 Enterprise Edition, 2017 Standard Edition, 2017 Web Edition, 2014 Standard Edition, 2014 Enterprise Edition, 2016 Standard Edition, 2016 Enterprise Edition, 2012 Enterprise Edition, 2012 Standard Edition, 2012 Web Edition, 2008 R2 Enterprise Edition, 2008 R2 Web Edition, 2014 Web Edition, and 2016 Web Edition are supported. Example value: 2014_SE.
     For example, enter 2017_SE for 2017 Standard Edition, 2017_EE for 2017 Enterprise Edition, and 2017_WEB for 2017 Web Edition.
  --disk_encryption_id
    optional    string    body    Key ID for disk encryption. This parameter is left blank by default.
  --dry_run
    optional    boolean    body    Whether DB instances will not be created after the request is checked. This parameter is supported with MySQL only.
     - **true**: DB instances will not be created after the request is checked.
     - If the check is successful, status code 202 is returned.
     - If the check fails, an error code is returned. For details, see "Error Codes".
     - **false**: DB instances will be created after the check is successful.
  --dsspool_id
    optional    string    body    DSS pool ID of DeC users. The DSS pool configured for each AZ is different. When DeC users create DB instances other than single instances or read replicas, DSS pool IDs must be specified for all nodes of the DB instances and must be separated by commas (,).
     To obtain this parameter value, use either of the following methods:
     - Method 1: Log in to the DSS console, view the DSS pool list, and select the desired DSS ID in the AZ.
     - Method 2: Query the DSS pool ID using the DSS API. For details, see [Obtaining Details of DSS Storage Pools] (https://support.huaweicloud.com/intl/en-us/api-dss/dss_02_1002.html).
  --enterprise_project_id
    optional    string    body    Enterprise project ID
     For details, see **id** in the enterprise_project field data structure table in [Querying the Enterprise Project List] (https://support.huaweicloud.com/intl/en-us/api-em/en-us_topic_0121230880.html) of the *Enterprise Management API Reference*.
  --ha.mode
    optional    string    body    HA mode. The value is **Ha** (primary/standby) and is case-insensitive.
  --ha.replication_mode
    optional    string    body    Replication mode of the standby instance. This parameter is valid only for primary/standby instances.
     Valid value:
     For MySQL, the value is **async** or **semisync**.
     For PostgreSQL, the value is **async** or **sync**.
     For Microsoft SQL Server, the value is **sync**.
  --is_auto_upgrade
    optional    boolean    body    Whether to enable automatic minor version upgrades. The default is false and only PostgreSQL is supported.
    - true: Enable automatic minor version upgrades.
    - false: Do not enable automatic minor version upgrades.
  --password
    optional    string    body    Database password. This parameter is unavailable when you create a read replica and is mandatory in other scenarios.
    
     Value range:
    
     The value cannot be empty and should contain 8 to 32 characters, including uppercase and lowercase letters, digits, and special characters ~!@#%^*-_=+?
    
     Different DB engines support different special characters.
     - MySQL: ~!@#$%^*-_=+?,
     - SQL Server: ~!@#$%^*-_+?,
     - PostgreSQL: ~!@#%^*-_=+?,
    
     Enter a strong password to improve security, preventing security risks such as brute force cracking.
  --port
    optional    string    body    Database port
    
     - A MySQL database can use port 1024 to 65535, excluding 12017 and 33071, which are reserved for RDS system use.
    
     - A PostgreSQL database can use port 2100 to 9500.
    
     - A Microsoft SQL Server database can use port 1433 or port 2100 to 9500, excluding 5355 and 5985. For Microsoft SQL Server 2017 Enterprise, Standard, and Web editions, the database port cannot be 5050, 5353, or 5986.
    
    
     If this parameter is not set, the default value is as follows:
    
    
     - For MySQL, the default value is **3306**.
    
     - For PostgreSQL, the default value is **5432**.
    
     - For Microsoft SQL Server, the default value is **1433**.
  --region
    optional    string    body    Region ID. This parameter is mandatory for creating a primary DB instance and is unavailable in other scenarios.
     For details about the value, see OpenAPI Querying Database Specifications (https://console.huaweicloud.com/apiexplorer/#/openapi/RDS/doc?. api=ListFlavors) az_desc field in the response body.
    This parameter is mandatory when you restore a SQL Server or PostgreSQL database backup to a new DB instance.
  --restore_point.backup_id
    optional    string    body    ID of the backup to be restored. This parameter must be specified when the backup file is used for restoration.
  --restore_point.database_name.{*}
    optional    string    body    This parameter applies only to Microsoft SQL Server databases. If this parameter is specified, you can restore all or specific databases and rename new databases.
     
     - New database names must be different from the database names on the original instance. If you do not customize the database names, data will be restored to the original databases by default.
     Notes:
     If this parameter is not specified, all databases are restored by default.
     
     Example: "database_name":{"Original database name":"New database name"}
     
     - New database names cannot contain the following fields (case-insensitive): rdsadmin, master, msdb, tempdb, model, and resource.
     - Each database name can consist of 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --restore_point.instance_id
    optional    string    body    Source instance ID
  --restore_point.restore_time
    optional    integer    body    Time point of data restoration in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
  --restore_point.type
    optional    string    body    Restoration mode. Enumerated values include:
     
     - **backup**: indicates using backup files for restoration. In this mode, **type** is optional and **backup_id** is mandatory.
     - **timestamp**: indicates the point-in-time restoration mode. In this mode, **type** is mandatory and **restore_time** is mandatory.
  --security_group_id
    optional    string    body    Security group ID. This parameter is unavailable when you create a read replica (the network attribute of the read replica is the same as that of the primary DB instance by default). It is mandatory in other scenarios.
     To obtain this parameter value, use either of the following methods:
     - Method 1: Log in to VPC console. Choose **Access Control** > **Security Groups** in the navigation pane on the left. On the displayed page, click the target security group. You can view the security group ID on the displayed page.
     - Method 2: Query the security group ID through the VPC API. For details, see [Querying Security Groups] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_sg01_0003.html).
    This parameter is mandatory when you restore a SQL Server or PostgreSQL database backup to a new DB instance.
  --serverless_info.max_cap
    optional    string    body    Maximum compute power of a serverless instance, in RCU. The value ranges from 0.5 to 8 and the step is 0.5.
  --serverless_info.min_cap
    optional    string    body    Minimum compute power of a serverless instance, in RCU. The value ranges from 0.5 to 8 and the step is 0.5.
  --subnet_id
    optional    string    body    Network ID of the subnet. This parameter is unavailable when you create a read replica (the network attribute of the read replica is the same as that of the primary DB instance by default). It is mandatory in other scenarios.
     To obtain this parameter value, use either of the following methods:
     - Method 1: Log in to VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
     - Method 2: Query the network ID through the VPC API. For details, see [Querying Subnets] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html)
    This parameter is mandatory when you restore a SQL Server or PostgreSQL database backup to a new DB instance.
  --tags.[N].key
    optional    string    body    Tag key. Each tag key contains 1 to 128 Unicode characters.
    It can contain letters, digits, spaces, and special characters _.:=+-@, but cannot start or end with a space or start with **sys**.
  --tags.[N].value
    optional    string    body    Tag value. Each tag value contains a maximum of 255 Unicode characters.
    It can be an empty string. It can contain letters, digits, spaces, and special characters _.:=+-@.
  --time_zone
    optional    string    body    Time zone
    
     - If this parameter is not specified, the time zone of each engine is as follows:
     - MySQL: Chinese mainland site and international site use UTC by default.
     - PostgreSQL: Chinese mainland site and international site use UTC by default.
     - Microsoft SQL Server: Chinese mainland site and international site use China Standard Time and UTC, respectively.
     - For MySQL or PostgreSQL, the value range is from UTC-12:00 to UTC+12:00 on the hour. For example, the parameter can be UTC+08:00 rather than UTC+08:30.
     - For Microsoft SQL Server, enter the time zone string, for example, China Standard Time. For details, see [Table 10 Mapping between time zones and UTC offsets] (https://support.huaweicloud.com/intl/en-us/api-rds/rds_01_0002.html#rds_01_0002__table613473883617) in "Creating a DB Instance".
  --vpc_id
    optional    string    body    VPC ID. This parameter is unavailable when you create a read replica (the network attribute of the read replica is the same as that of the primary DB instance by default). It is mandatory in other scenarios.
     To obtain this parameter value, use either of the following methods:
     - Method 1: Log in to VPC console and view the VPC ID in the VPC details.
     - Method 2: Query the VPC ID through the VPC API. For details, see [Querying VPCs] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html)
    This parameter is mandatory when you restore a SQL Server or PostgreSQL database backup to a new DB instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateRestoreInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateRestoreInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "cn-north-4a,cn-north-4b",
    "backup_strategy": {
      "keep_days": 1,
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "collation": "value",
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "data_vip": "value",
    "datastore": {
      "complete_version": "value",
      "type": "value",
      "version": "value"
    },
    "disk_encryption_id": "value",
    "dry_run": true,
    "dsspool_id": "value",
    "enterprise_project_id": "value",
    "flavor_ref": "rds.mysql.s1.large",
    "ha": {
      "mode": "Ha",
      "replication_mode": "value"
    },
    "is_auto_upgrade": true,
    "name": "value",
    "password": "value",
    "port": "3306",
    "region": "value",
    "restore_point": {
      "backup_id": "value",
      "database_name": {
        "{*}": {
          "dbName1": "tableName1",
          "dbName2": "tableName2"
        }
      },
      "instance_id": "value",
      "restore_time": 1,
      "type": "value"
    },
    "security_group_id": "value",
    "serverless_info": {
      "max_cap": "value",
      "min_cap": "value"
    },
    "subnet_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "time_zone": "value",
    "volume": {
      "size": 1,
      "type": "value"
    },
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS CreateRestoreInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance": {
    "availability_zone": "bbb",
    "backup_strategy": {
      "keep_days": 12,
      "start_time": "08:15-09:15"
    },
    "charge_info": {
      "charge_mode": "postPaid"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "datastore": {
      "type": "MySQL",
      "version": "5.6"
    },
    "disk_encryption_id": "2gfdsh-844a-4023-a776-fc5c5fb71fb4",
    "enterprise_project_id": "fdsa-3rds",
    "flavor_ref": "rds.mysql.s1.large",
    "name": "rds-instance-rep2",
    "password": "Test@12345678",
    "port": "8635",
    "region": "aaa",
    "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
    "subnet_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
    "time_zone": "UTC+04:00",
    "volume": {
      "size": 100,
      "type": "ULTRAHIGH"
    },
    "vpc_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce"
  },
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
