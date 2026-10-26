# ListGaussMySqlInstancesUnifyStatus

This API is used to query instances based on specified criteria.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --datastore_type
    optional    string    query    Database type. Only **gaussdb-mysql** is supported.
  --id
    optional    string    query    Instance ID.The asterisk (*) is reserved for the system. If the instance ID starts with *, it indicates that fuzzy match is performed based on the value following *. Otherwise, the exact match is performed based on the instance ID. The value cannot contain only asterisks (*).
  --limit
    optional    integer    query    Number of records returned by a query. The default value is **100**. The value must be a positive integer ranging from **1** to **100**.
  --name
    optional    string    query    Instance name.
    
    The asterisk (*) is reserved for the system. If the instance name starts with an asterisk (*), the value following asterisk (*) is used for fuzzy matching. Otherwise, the instance name is used for exact matching. The value cannot contain only asterisks (*).
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --private_ip
    optional    string    query    Private IP address.
  --proxy_ip
    optional    string    query    Proxy IP address.
  --readonly_private_ip
    optional    string    query    Private IP address for read.
  --subnet_id
    optional    string    query    Subnet ID.
  --tags
    optional    string    query    Tag key–value pairs of the instance.
    - **{key}** indicates the tag key.
    - **{value}** indicates the tag value.
    
    To query instances with multiple tag keys and values, separate key-value pairs with commas (,). The key must be unique. Multiple keys are in AND relationship.
  --type
    optional    string    query    Instance type. Currently, only the cluster type is supported.
  --vpc_id
    optional    string    query    VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "private_ip": "value",
    "proxy_ip": "value",
    "readonly_private_ip": "value",
    "subnet_id": "value",
    "tags": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID, which is compliant with the UUID format.
  instances.[N].name
    string    Instance name.
  instances.[N].status
    string    Instance status.
    
    **Range**
    - **creating**: The instance is being created.
    - **normal**: The instance is running properly.
    - **abnormal**: The instance is abnormal.
    - **createfail**: The instance failed to be created.
  instances.[N].private_ips.[N]
    array<string>    Private IP addresses for write. This parameter is left blank until an ECS is created.
  instances.[N].proxy_ips.[N]
    array<string>    Proxy IP addresses. This parameter is left blank until proxy instances are created for a TaurusDB instance.
  instances.[N].readonly_private_ips.[N]
    array<string>    Private IP addresses for read. This parameter is left blank until an ECS is created.
  instances.[N].public_ips.[N]
    array<string>    Public IP addresses.
  instances.[N].port
    string    Database port.
  instances.[N].type
    string    Instance type. The value is **Cluster**.
  instances.[N].region
    string    Region where an instance is deployed.
  instances.[N].datastore.type
    string    DB engine. Currently, only gaussdb-mysql is supported.
  instances.[N].datastore.version
    string    Compatible open-source DB version. A three-number open-source version is returned.
  instances.[N].datastore.kernel_version
    string    Database kernel version.
  instances.[N].created
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  instances.[N].updated
    string    Update time. The format is the same as that of the **created** field.
  instances.[N].db_user_name
    string    Default username.
  instances.[N].vpc_id
    string    VPC ID.
  instances.[N].subnet_id
    string    Subnet ID.
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].flavor_ref
    string    Specification code.
  instances.[N].flavor_info.vcpus
    string    Number of vCPUs.
  instances.[N].flavor_info.ram
    string    Memory size in GB.
  instances.[N].volume.type
    string    Disk type.
  instances.[N].volume.size
    string    Used disk size in GB.
  instances.[N].backup_strategy.start_time
    string    Automated backup start time. The automated backup will be triggered within one hour after the time specified by this parameter. 
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format. 
    
    The **HH** value must be 1 greater than the **hh** value. 
    The values of **mm** and **MM** must be the same and must be set to **00**.
  instances.[N].backup_strategy.keep_days
    string    Automated backup retention days. Range: 1–732
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].time_zone
    string    Time zone.
  instances.[N].charge_info.charge_mode
    string    Billing mode. 
    
    Vaule:
    
    - **prePaid**: yearly/monthly. 
    - **postPaid**: pay-per-use.
  instances.[N].charge_info.period_type
    string    Subscription period. 
    
    Value:
    
    - **month**: by month. 
    - **year**: by year. 
    
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
  instances.[N].charge_info.period_num
    integer    Subscription period. This parameter is only valid and mandatory when **charge_mode** is set to **prePaid**.
    
    Value:
    
    If **period_type** is set to **month**, the parameter value ranges from 1 to 9
    If **period_type** is set to **year**, the parameter value ranges from 1 to 3.
  instances.[N].charge_info.is_auto_renew
    string    Whether automatic renewal is enabled for yearly/monthly instances. The renewal period is the same as the original period and the order will be automatically paid.
    
    - **true**: Automatic renewal is enabled.
    - **false** (default value): Automatic renewal is disabled.
  instances.[N].charge_info.is_auto_pay
    string    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment method of automatic renewal.
    
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
  instances.[N].dedicated_resource_id
    string    Dedicated resource pool ID. This parameter is only returned when the instance belongs to a dedicated resource pool.
  instances.[N].tags.[N].key
    string    Tag key.
  instances.[N].tags.[N].value
    string    Tag value.
  instances.[N].eos_tag
    boolean    Is the current kernel version EOS.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2018-08-20T02:33:49_0800",
      "datastore": {
        "kernel_version": "2.0.29.1",
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "db_user_name": "root",
      "enterprise_project_id": 0,
      "flavor_info": {
        "ram": 16,
        "vcpus": 8
      },
      "flavor_ref": "gaussdb.mysql.c3.small.4",
      "id": "61a4ea66210545909d74a05c27a7179ein07",
      "name": "gaussdb-mysql-instance01",
      "port": 3306,
      "private_ips": [
        "192.168.0.142"
      ],
      "proxy_ips": [
        "192.168.0.15"
      ],
      "readonly_private_ips": [
        "192.168.0.228",
        "192.168.0.165"
      ],
      "region": "cn-north-4",
      "security_group_id": "fc577a1a-f202-424a-977f-24faec3fdd55",
      "status": "normal",
      "subnet_id": "c1cfa53c-65d3-431e-8552-326bf310c7ad",
      "tags": [
        {
          "key": "taurusKey1",
          "value": "value1"
        }
      ],
      "time_zone": "UTC",
      "type": "Cluster",
      "updated": "2018-08-20T02:33:49_0800",
      "volume": {
        "size": 100,
        "type": "POOL"
      },
      "vpc_id": "3cedfc54-b105-4652-a4e0-847b11576b58"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
