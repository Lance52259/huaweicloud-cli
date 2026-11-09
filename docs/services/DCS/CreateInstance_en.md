# CreateInstance

This API is used to create a DCS instance which is billed in pay-per-use mode.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --az_codes.[N]
    required    array<string>    body    ID of the AZ where the cache node resides and which has available resources. For details, see [Querying AZs] (https://support.huaweicloud.com/en-us/api-dcs/ListAvailableZones.html). Check whether the desired AZ has available resources.
    
     Master/Standby, Proxy Cluster, and Redis Cluster DCS instances support cross-AZ deployment. You can specify an AZ for the standby node. When specifying AZs for nodes, use commas (,) to separate multiple AZs. For details, see the example request.
  --capacity
    required    number    body    Cache capacity (GB).
     - For a single-node or master/standby DCS Redis 3.0 instance, the value can be **2**, **4**, **8**, **16**, **32**, or **64**. For a Proxy Cluster DCS Redis 3.0 instance, the value can be **64**, **128**, **256**, **512**, or **1024**.
     - For a single-node or master/standby DCS Redis 4.0 or 5.0 instance, the value can be **0.125**, **0.25**, **0.5**, **1**, **2**, **4**, **8**, **16**, **32**, or **64**. For a Redis Cluster DCS Redis 4.0 or 5.0 instance, the value can be **24**, **32**, **48**, **64**, **96**, **128**, **192**, **256**, **384**, **512**, **768**, or **1024.
     - For a single-node or master/standby DCS Memcached instance, the value can be **2**, **4**, **8**, **16**, **32**, or **64**.
  --engine
    required    string    body    Cache engine. Options: **Redis** or **Memcached**.
  --name
    required    string    body    Instance name.
    
     An instance name can contain letters, digits, underscores (_), and hyphens (-), and must start with a letter.
    
     When you create only one instance at a time, the value of this parameter can contain 4 to 64 characters. When you create multiple instances at a time, the value of this parameter can contain 4 to 56 characters. The instances are named in the format of *custom name*-*n*, where *n* starts from 000 and is incremented by 1. For example, if you create two instances and set the custom name to **dcs_demo**, the two instances are respectively named **dcs_demo-000** and **dcs_demo-001**.
  --spec_code
    required    string    body    Product flavor. The query method is as follows:
    
     - Method 1: Read the Service Overview document (https://support.huaweicloud.com/en-us/productdesc-dcs/dcs-pd-0522002.html).
     - Method 2: Log in to the DCS console, click **Buy DCS Instance**, and check the instance flavor.
     - Method 3: Call the API used to query product flavors (https://support.huaweicloud.com/en-us/api-dcs/ListFlavors.html).
  --subnet_id
    required    string    body    Subnet network ID.
    
     You can obtain the value in either of the following ways:
     - Method 1: Log in to the VPC console and click the target subnet on the **Subnets** page. You can view the network ID on the displayed page.
     - Method 2: Call the API used to query subnets. For details, see [Querying Subnets] (https://support.huaweicloud.com/en-us/api-vpc/vpc_subnet01_0003.html).
  --vpc_id
    required    string    body    VPC ID.
    
     You can obtain the value in either of the following ways:
     - Method 1: Log in to the VPC console, and click the name of a VPC to view the VPC ID on the displayed details page.
     - Method 2: Call the API used to query VPCs. For details, see [Querying VPCs] (https://support.huaweicloud.com/en-us/api-vpc/vpc_api01_0003.html).
  --access_user
    optional    string    body    If the cache engine is Redis, you do not need to set this parameter.
    
     If the cache engine is Memcached and **no_password_access** is set to **false**, this parameter is required, indicating that you need to access the DCS instance in password mode.
    
     An instance name starts with a letter, consists of 1 to 64 characters, and can contain only letters, digits, underscores (_), and hyphens (-).
     >
     - This parameter is optional when the cache engine is Memcached.
     - If the cache engine is Redis, you do not need to set this parameter.
  --bss_param.charging_mode
    optional    string    body    Function Description: payment method (prepaid, pay as needed [; prepaid, i.e. package cycle Payment] (tag: HC, CMC, CTC)).
    Value range:
    [- prePaid: prepayment, i.e. annual and monthly package;](tag:hc,cmc,ctc)
    - postPaid: post payment, i.e. payment on demand;
    The default value is:postPaid。
    [In the postpaid scenario,Other fields of the bss_param parameter will be ignored.](tag:hc,cmc,ctc)
  --bss_param.is_auto_pay
    optional    string    body    Function Description: whether to automatically pay from the customer's account after placing an order; The default is "no automatic payment".
    
    Value range:
    - true：Yes (automatic payment, automatic deduction from account balance)
    - false：No (default value: Only orders are submitted without payment, and the customer needs to pay manually)
    
    Constraints:
    During automatic payment, only cash in the account can be used for payment; If you want to use vouchers, please choose not to pay automatically, and then in the user fee center, select voucher payment.
    
    **If it is not set to automatic payment, that is, if it is set to false, after the instance is created, the instance status is "paying". The user must complete the order payment in "expense center > my order". Otherwise, the order is always paying, and the instance is not created successfully.**。
  --bss_param.is_auto_renew
    optional    string    body    This field is required when monthly / annual subscription is selected, which indicates whether to renew the resource automatically.
    Value range:
    - false:Do not renew automatically;
    - true:Automatic renewal;
    The default value is:false
    Constraints:
    If it is set to automatic renewal, it will be automatically renewed for one month after expiration (the automatic renewal time may change later). For details, please contact customer service.
  --bss_param.period_num
    optional    integer    body    Function Description: number of ordering cycles
    This field is not required when on demand is selected.
    Value range:(it will change with the operation strategy in the future)
    - When period_type is month, it is [1,9],
    - When period_type is year, it is [1,3]
    
    Constraints:Same as period_type.
  --bss_param.period_type
    optional    string    body    When monthly / annual package is selected, this field is required and indicates the cycle type of the subscribed resources.
    
    Value range:
    - month
    - year
  --description
    optional    string    body    Instance description.
    
     The description can contain a maximum of 1024 characters.
     > The backslash (\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\) before the characters, for example, **\\** and **\"**.
  --enable_publicip
    optional    boolean    body    Whether to enable public network access for the DCS Redis instance.
     - **true**: enable
     - **false**: disable
  --enable_ssl
    optional    boolean    body    Whether to enable SSL for public access to a DCS Redis instance.
     - **true**: enable
     - **false**: disable
  --engine_version
    optional    string    body    Cache version.
    
     If the cache engine is Redis, the value can be **3.0**, **4.0**, or **5.0**.
    
     If the cache engine is Memcached, this parameter is optional and can be left blank.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --enterprise_project_name
    optional    string    body    Name of an enterprise project.
  --instance_backup_policy.backup_type
    optional    string    body    Backup type.
     - **auto**: automatic backup
     - **manual**: manual backup
  --instance_backup_policy.periodical_backup_plan.backup_at.[N]
    optional    array<integer>    body    Day in a week on which backup starts. The value ranges from **1** to **7**, where **1** indicates Monday, and **7** indicates Sunday.
  --instance_backup_policy.periodical_backup_plan.begin_at
    optional    string    body    Time at which backup starts. **00:00-01:00** indicates that the backup starts at 00:00.
  --instance_backup_policy.periodical_backup_plan.period_type
    optional    string    body    Interval at which backup is performed, which supports only **weekly** currently.
  --instance_backup_policy.periodical_backup_plan.timezone_offset
    optional    string    body    Time zone in which backup is performed. Range: GMT –12:00 to GMT +12:00. If this parameter is left blank, the current time zone of the DCS-Server VM is used by default.
  --instance_backup_policy.save_days
    optional    integer    body    This parameter is mandatory when **backup_type** is set to **auto**.
     Retention period, in days. The value ranges from 1 to 7.
  --instance_num
    optional    integer    body    Number of instances to be created in batches. This parameter is available for DCS Redis and Memcached instances.
    
     Default value: **1**
    
     Value range: 1–100
  --maintain_begin
    optional    string    body    UTC Time when the maintenance time window starts. The format is HH:mm:ss.
     - The start time and end time of the maintenance time window must indicate the time segment of a supported maintenance time window. For details, see [Listing Maintenance Time Windows] (https://support.huaweicloud.com/en-us/api-dcs/ListMaintenanceWindows.html).
     - The start time must be set to 22:00:00, 02:00:00, 06:00:00, 10:00:00, 14:00:00, or 18:00:00.
     - The start time and end time must be set in pairs. If the start time is left blank, the end time must also be left blank. In this case, the system automatically sets the start time to 02:00:00.
  --maintain_end
    optional    string    body    UTC Time when the maintenance time window ends. The format is HH:mm:ss.
     - The start time and end time of the maintenance time window must indicate the time segment of a supported maintenance time window. For details, see [Listing Maintenance Time Windows] (https://support.huaweicloud.com/en-us/api-dcs/ListMaintenanceWindows.html).
     - The end time is four hours later than the start time. For example, if the start time is 22:00:00, the end time is 02:00:00.
     - The start time and end time must be set in pairs. If the end time is left blank, the start time is also left blank. In this case, the system automatically sets the end time to 06:00:00.
  --no_password_access
    optional    boolean    body    Whether the instance can be accessed without a password.
     - **true**: The instance can be accessed without a password.
     - **false**: The instance can be accessed only after password authentication.
     If this parameter is not set, the default value **false** is used.
  --password
    optional    string    body    DCS instance authentication information.
     > When **no_password_access** is set to **false** or not specified, the request must contain the **password** parameter.
     The password of a DCS Redis instance must meet the following complexity requirements:
     - Can be 8 to 32 characters long.
     - The new password must be different from the old password.
     - Contains at least three of the following character types:
     - Lowercase letters
     - Uppercase letters
     - Digits
     - Special characters `~!@#$%^&*()-_=+\|[{}]:'"",<.>/?
  --port
    optional    integer    body    Port customization, which is supported only by Redis 4.0 and Redis 5.0 instances and not by Redis 3.0 and Memcached instances.
    
     If this parameter is not sent or is left empty when you create a Redis 4.0 or 5.0 instance, the default port 6379 will be used. To customize a port, specify a port number in the range from 1 to 65535.
  --private_ip
    optional    string    body    IP address that is manually specified for a DCS instance. This parameter is available for DCS Redis and Memcached instances.
  --publicip_id
    optional    string    body    ID of the EIP bound to the DCS Redis instance.
    
     This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
  --rename_commands
    optional    object    body    Critical command renaming, which is supported only by Redis 4.0 and Redis 5.0 instances and not by Redis 3.0 and Memcached instances.
    
     If this parameter is not sent or is left empty when you create a Redis 4.0 or 5.0 instance, no critical commands will be renamed. Currently, only **COMMAND**, **KEYS**, **FLUSHDB**, **FLUSHALL**, and **HGETALL** commands can be renamed.
  --security_group_id
    optional    string    body    ID of the security group to which the instance belongs.
    
     This parameter is mandatory when the **engine** is **Redis** and **engine_version** is **3.0**, or when **engine** is to **Memcached**. DCS Redis 3.0 and Memcached instances support security group access control.
    
     This parameter is optional when the **engine** is **Redis** and **engine_version** is **4.0** or **5.0**. DCS Redis 4.0 and 5.0 instances do not support security group access control. They support only whitelist-based access control.
    
     You can obtain the value in either of the following ways:
     - Method 1: Log in to the VPC console. Choose **Access Control** > **Security Groups** in the navigation pane. On the **Security Groups** page, click the target security group. You can view the security group ID on the displayed page.
     - Method 2: Call the API used to query security group details. For details, see [Querying Security Group Details] (https://support.huaweicloud.com/en-us/api-vpc/vpc_sg01_0002.html).
  --spec_param.cache_mode
    optional    string    body    Indicates the instance type.
  --spec_param.replica_count
    optional    integer    body    Specifies the number of instance copies.
  --spec_param.sharding_count
    optional    integer    body    Number of instance shards.
  --tags.[N].key
    optional    string    body    Tag key.
     - This field cannot be left blank.
     - The key value of a resource must be unique.
     - The tag key can contain a maximum of 36 characters.
     - The tag key must be unique and cannot be empty.
  --tags.[N].value
    optional    string    body    Tag value.
     - This parameter is mandatory when **action** is set to **create** and is optional when **action** is set to **delete**.
     - The tag value can contain a maximum of 43 characters.
  --template_id
    optional    string    body    Binding Template ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_user": "",
    "az_codes": [
      {}
    ],
    "bss_param": {
      "charging_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": false,
      "period_num": 1,
      "period_type": "month"
    },
    "capacity": 2,
    "description": "Test",
    "enable_publicip": false,
    "enable_ssl": false,
    "engine": "Redis",
    "engine_version": 3,
    "enterprise_project_id": "dcs-APITest",
    "enterprise_project_name": "dcs-APITest",
    "instance_backup_policy": {
      "backup_type": "auto",
      "periodical_backup_plan": {
        "backup_at": [
          {}
        ],
        "begin_at": "16:00-17:00",
        "period_type": "weekly",
        "timezone_offset": "+0800"
      },
      "save_days": 1
    },
    "instance_num": 1,
    "maintain_begin": "02:00:00",
    "maintain_end": "06:00:00",
    "name": "dcs-APITest",
    "no_password_access": false,
    "password": "********",
    "port": 6379,
    "private_ip": "192.168.0.133",
    "publicip_id": "",
    "rename_commands": {},
    "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
    "spec_code": "redis.single.au1.large.1",
    "spec_param": {
      "cache_mode": "string",
      "replica_count": 0,
      "sharding_count": 0
    },
    "subnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "template_id": "b3ecc9c7-1133-4c47-a06a-21366e227d61",
    "vpc_id": "0402ea19-5457-4032-9d1b-eb48b98f6c66"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID, which is returned only when a yearly/monthly instance is created.
  instances.[N].instance_id
    string    DCS instance ID.
  instances.[N].instance_name
    string    DCS instance name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "instance_id": "3c49fd6b-fc7c-419e-9644-b6cce008653f",
      "instance_name": "dcs-test005"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
