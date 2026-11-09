# CreateGaussMySqlInstance

This API is used to create a TaurusDB instance.

- Service: GaussDB (GaussDB)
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
  --availability_zone_mode
    required    string    body    AZ type. The value can be **single** or **multi**.
  --backup_strategy.start_time
    required    string    body    Automated backup start time. The automated backup will be triggered within one hour after the time specified by this parameter. 
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format. 
    
    The **HH** value must be 1 greater than the **hh** value. 
    The values of **mm** and **MM** must be the same and must be set to **00**.
  --charge_info.charge_mode
    required    string    body    Billing mode. 
    
    Vaule:
    
    - **prePaid**: yearly/monthly. 
    - **postPaid**: pay-per-use.
  --datastore.type
    required    string    body    DB engine. Currently, only **gaussdb-mysql** is supported.
  --datastore.version
    required    string    body    Compatible three-number open-source database version.
    
    To obtain the version, see the **version** field returned in [Querying Version Information About a DB Engine] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlEngineVersion.html).
  --flavor_ref
    required    string    body    Specification code.
  --mode
    required    string    body    **Definition**
    
    Instance type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **Cluster**: cluster instance
    - **StandSingle**: single-node instance
    
    **Default Value**
    
    N/A
  --name
    required    string    body    Instance name. Instances of the same type can have same names under the same tenant.
    
    The name must start with a letter and consist of 4 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), and underscores (_) are allowed.
  --password
    required    string    body    Database password. 
    The password is 8 to 32 characters and must contain at least three types of the following: uppercase letters, lowercase letters, digits, and special characters (~!@#$%^*-_=+?,()&).
    You are advised to enter a strong password to improve security and prevent security risks such as brute force cracking. If you enter a weak password, the system automatically determines that the password is invalid.
  --region
    required    string    body    Region ID.
  --slave_count
    required    integer    body    Number of read replicas. A maximum of nine read replicas can be created at a time. If **mode** is set to **StandSingle**, the value must be **0**.
  --subnet_id
    required    string    body    Subnet network ID.
  --vpc_id
    required    string    body    VPC ID.
  --backup_strategy.keep_days
    optional    string    body    Automated backup retention days. Range: 1–732
  --charge_info.is_auto_pay
    optional    string    body    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment method of automatic renewal.
    
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
  --charge_info.is_auto_renew
    optional    string    body    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid.
    
    - **true**: Automatic renewal is enabled.
    - **false** (default value): Automatic renewal is disabled.
  --charge_info.period_num
    optional    integer    body    Subscription period. This parameter is only valid and mandatory when **charge_mode** is set to **prePaid**.
    
    Value:
    
    If **period_type** is set to **month**, the parameter value ranges from 1 to 9
    If **period_type** is set to **year**, the parameter value ranges from 1 to 3.
  --charge_info.period_type
    optional    string    body    Subscription period. 
    
    Value:
    
    - **month**: by month. 
    - **year**: by year. 
    
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
  --configuration_id
    optional    string    body    Parameter template ID.
  --datastore.kernel_version
    optional    string    body    Database kernel version. If you need to specify a kernel version, contact customer service.
    
    To obtain a complete four-number database kernel version, see the **kernel_version** field returned in [Querying Version Information About a DB Engine] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlEngineVersion.html).
  --dedicated_resource_id
    optional    string    body    Dedicated resource pool ID. This parameter is only available when the dedicated resource pool is enabled.
  --enable_binlog
    optional    boolean    body    Whether to enable the local Binlog.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is mandatory when the enterprise project is enabled.
  --lower_case_table_names
    optional    integer    body    Whether table names are case-sensitive. The default value is **1**.
    
    Value:
    -**0**: Table names are fixed and case-sensitive.
    -**1**: Table names are stored in lowercase and are case-insensitive.
  --master_availability_zone
    optional    string    body    Primary AZ.
  --restore_point.backup_id
    optional    string    body    Backup file ID.
  --restore_point.restore_time
    optional    integer    body    PITR. Time point to be restored.
  --restore_point.source_instance_id
    optional    string    body    Source instance ID.
  --restore_point.type
    optional    string    body    Backup type. If this parameter is left blank, **backup_id** cannot be left blank and data is restored using backups by default.
    If this parameter is not left blank, the value can be:
    - **backup**: Data is restored using backups.
    - **timestamp**: Data is restored to a point in time.
  --security_group_id
    optional    string    body    Security group ID. If the network ACL is enabled for the subnet used by the created DB instance, this parameter is optional. If the network ACL is not enabled, this parameter is mandatory.
  --tags.[N].key
    optional    string    body    Tag key. It can contain up to 36 Unicode characters. 
    The value cannot be an empty string, a space, or left blank. 
    Character set: A-Z, a-z, 0-9, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags.[N].value
    optional    string    body    Tag value. It can contain up to 43 Unicode characters. 
    It can be an empty string. 
    Character set: A-Z, a-z, 0-9, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tde_info.enable_tde
    optional    boolean    body    Whether to enable TDE.
  --tde_info.encryption_type
    optional    string    body    TDE algorithm. The AES-256 and SM4 algorithms are supported.
  --time_zone
    optional    string    body    Time zone. The default time zone is UTC.
  --volume.size
    optional    string    body    **Definition**
    
    Storage space, in GB.
    
    **Constraints**
    
    The value must be an integer multiple of 10. It is not available for pay-per-use instances.
    
    **Range**
    
    10–128000
    
    **Default Value**
    
    10
  --volume.type
    optional    string    body    **Definition**
    
    Storage type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - DL6
    - DL5
    
    **Default Value**
    
    DL6
  --volume_auto_expand.limit_size
    optional    integer    body    The upper limit for automatic storage expansion must be a multiple of 10, with the unit being GB.
  --volume_auto_expand.step_percent
    optional    integer    body    Percentage of the capacity expansion step.
  --volume_auto_expand.trigger_available_percent
    optional    integer    body    Available storage space rate.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone_mode": "string",
    "backup_strategy": {
      "keep_days": "string",
      "start_time": "23:00-00:00"
    },
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": "string",
      "is_auto_renew": "string",
      "period_num": 0,
      "period_type": "month"
    },
    "configuration_id": "452408-ef4b-44c5-94be-305145fg",
    "datastore": {
      "kernel_version": "string",
      "type": "string",
      "version": "string"
    },
    "dedicated_resource_id": "string",
    "enable_binlog": true,
    "enterprise_project_id": "string",
    "flavor_ref": "rds.mysql.s1.large",
    "lower_case_table_names": 0,
    "master_availability_zone": "string",
    "mode": "string",
    "name": "string",
    "password": "string",
    "region": "string",
    "restore_point": {
      "backup_id": "string",
      "restore_time": 0,
      "source_instance_id": "string",
      "type": "string"
    },
    "security_group_id": "string",
    "slave_count": 0,
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tde_info": {
      "enable_tde": true,
      "encryption_type": "string"
    },
    "time_zone": "string",
    "volume": {
      "size": "string",
      "type": "string"
    },
    "volume_auto_expand": {
      "limit_size": 0,
      "step_percent": 0,
      "trigger_available_percent": 0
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
hcloud GaussDB CreateGaussMySqlInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  instance.id
    string    Instance ID.
  instance.name
    string    Instance name. Instances of the same type can have same names under the same tenant.
    
    The value must consist of 4 to 64 characters and start with a letter. It is case-insensitive and contains only letters, digits, hyphens (-), and underscores (_).
    It cannot contain other special characters.
  instance.status
    string    Instance status.
  instance.datastore.type
    string    DB engine. Currently, only **gaussdb-mysql** is supported.
  instance.datastore.version
    string    Compatible three-number open-source database version.
    
    To obtain the version, see the **version** field returned in [Querying Version Information About a DB Engine] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlEngineVersion.html).
  instance.datastore.kernel_version
    string    Database kernel version.
    
    To obtain a complete four-number database kernel version, see the **kernel_version** field returned in [Querying Version Information About a DB Engine] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlEngineVersion.html).
  instance.mode
    string    DB instance type. Currently, only the cluster type is supported.
  instance.configuration_id
    string    Parameter template ID.
  instance.port
    string    Database port.
  instance.backup_strategy.start_time
    string    Automated backup start time. The automated backup will be triggered within one hour after the time specified by this parameter. 
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format. 
    
    The **HH** value must be 1 greater than the **hh** value. 
    The values of **mm** and **MM** must be the same and must be set to **00**.
  instance.backup_strategy.keep_days
    string    Automated backup retention days. Range: 1–732
  instance.enterprise_project_id
    string    Enterprise project ID.
  instance.region
    string    Region ID, which is the same as the request parameter.
  instance.availability_zone_mode
    string    AZ type, which is the same as the request parameter.
  instance.master_availability_zone
    string    Primary AZ ID.
  instance.vpc_id
    string    VPC ID, which is the same as the request parameter.
  instance.security_group_id
    string    Security group ID, which is the same as the request parameter.
  instance.subnet_id
    string    Subnet ID, which is the same as the request parameter.
  instance.flavor_ref
    string    Specification code, which is the same as the request parameter.
  instance.charge_info.charge_mode
    string    Billing mode. 
    
    Vaule:
    
    - **prePaid**: yearly/monthly. 
    - **postPaid**: pay-per-use.
  instance.charge_info.period_type
    string    Subscription period. 
    
    Value:
    
    - **month**: by month. 
    - **year**: by year. 
    
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
  instance.charge_info.period_num
    integer    Subscription period. This parameter is only valid and mandatory when **charge_mode** is set to **prePaid**.
    
    Value:
    
    If **period_type** is set to **month**, the parameter value ranges from 1 to 9
    If **period_type** is set to **year**, the parameter value ranges from 1 to 3.
  instance.charge_info.is_auto_renew
    string    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid.
    
    - **true**: Automatic renewal is enabled.
    - **false** (default value): Automatic renewal is disabled.
  instance.charge_info.is_auto_pay
    string    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment method of automatic renewal.
    
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
  instance.volume.size
    integer    Storage space, in GB.
    
    Value range: 10–128000. The value must be a multiple of 10.
  job_id
    string    Instance creation task ID.
    
    This parameter is returned only when pay-per-use DB instances are created.
  order_id
    string    Order ID. This parameter is returned only when yearly/monthly DB instances are created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
