# ListInstances

This API is used to query DCS instances of a tenant, and allows you to specify query criteria.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --capacity
    optional    string    query    DCS instance cache capacity. Unit: GB.
  --include_delete
    optional    string    query    Whether to return the number of instances that have been deleted.
     If the value is **true**, the number of instances that have been deleted is returned. If the value is not **true**, the number is not returned.
  --include_failure
    optional    string    query    Whether to return the number of instances that fail to be created.
     If the value is **true**, the number of instances that failed to be created is returned. If the value is not **true**, the number is not returned.
  --instance_id
    optional    string    query    Instance ID.
  --ip
    optional    string    query    IP address for connecting to the DCS instance.
  --limit
    optional    integer    query    Number of records displayed on each page. The minimum value is **1**. The maximum value is **1000***. If this parameter is not specified, 10 records are displayed on each page by default.
  --name
    optional    string    query    Instance name.
  --name_equal
    optional    string    query    Whether to search for the instance that precisely matches a specified instance name.
    
     The default value is *false**, indicating that a fuzzy search is performed based on a specified instance name. If the value is **true**, the instance that precisely matches a specified instance name is queried.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --status
    optional    string    query    Instance status. For details, see [DCS Instance Statuses] (https://support.huaweicloud.com/en-us/api-dcs/dcs-api-0312047.html).
  --tags
    optional    string    query    The query is based on the instance tag key and value. *{key}* indicates the tag key, and *{value}* indicates the tag value.
    
     To query instances with multiple tag keys and values, separate key-value pairs with commas (,).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "capacity": "value",
    "include_delete": "value",
    "include_failure": "value",
    "instance_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "name_equal": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_num
    integer    Number of instances.
  instances.[N].publicip_id
    string    ID of the EIP bound to the DCS Redis instance.
     The value of this parameter is **null** if public access is disabled.
  instances.[N].vpc_name
    string    VPC name.
  instances.[N].charging_mode
    integer    Billing mode. **0**: pay-per-use. **1**: yearly/monthly.
  instances.[N].vpc_id
    string    VPC ID.
  instances.[N].subnet_id
    string    Subnet ID.
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].created_at
    string    Creation time. Format: 2017-03-31T12:24:46.297Z
  instances.[N].updated_at
    string    Update time. Format: 2017-03-31T19:24:46.297Z
  instances.[N].enable_ssl
    boolean    Whether to enable SSL for public access to a DCS Redis instance.
     - **true**: enable
     - **false**: disable
  instances.[N].max_memory
    integer    Total memory size in MB.
  instances.[N].used_memory
    integer    Used memory size in MB.
  instances.[N].publicip_address
    string    EIP bound to the DCS Redis instance.
     The value of this parameter is **null** if public access is disabled.
  instances.[N].capacity
    integer    Cache capacity (GB).
  instances.[N].capacity_minor
    string    Small-specs cache capacity (GB).
  instances.[N].order_id
    string    Order ID, which is returned only when a yearly/monthly instance is created. The value is null for pay-per-use instances.
  instances.[N].maintain_begin
    string    UTC Time when the maintenance time window starts. The format is HH:mm:ss.
  instances.[N].maintain_end
    string    UTC Time when the maintenance time window ends. The format is HH:mm:ss.
  instances.[N].engine
    string    Cache engine.
  instances.[N].engine_version
    string    Cache version.
  instances.[N].service_upgrade
    boolean    Whether the instance has an upgrade task.
     - **true**: yes
     - **false**: no
  instances.[N].no_password_access
    string    Whether the instance can be accessed without a password.
     - **true**: The instance can be accessed without a password.
     - **false**: The instance can be accessed only after password authentication.
  instances.[N].service_task_id
    string    Upgrade task ID.
     - If the value of **service_upgrade** is set to **true**, the value of this parameter is the ID of the upgrade task.
     - If the value of **service_upgrade** is set to **false**, the value of this parameter is empty.
  instances.[N].ip
    string    IP address for connecting to the DCS instance. For a cluster instance, multiple IP addresses are returned and separated by commas (,). For example, 192.168.0.1,192.168.0.2.
  instances.[N].access_user
    string    Username used for accessing a DCS instance with password authentication.
  instances.[N].instance_id
    string    Instance ID.
  instances.[N].enable_publicip
    boolean    Whether to enable public network access for the DCS Redis instance.
     - **true**: enable
     - **false**: disable
  instances.[N].port
    integer    Port of the DCS instance.
  instances.[N].user_id
    string    User ID.
  instances.[N].user_name
    string    Username.
  instances.[N].domain_name
    string    Domain name of the instance.
  instances.[N].readonly_domain_name
    string    The read-only domain name of the instance. Only the active and standby instances have this field.
  instances.[N].name
    string    Instance name.
  instances.[N].spec_code
    string    Product flavor.
  instances.[N].status
    string    Instance status. For details, see [DCS Instance Statuses] (https://support.huaweicloud.com/en-us/api-dcs/dcs-api-0312047.html).
  instances.[N].tags.[N].key
    string    Tag key.
     - This field cannot be left blank.
     - The key value of a resource must be unique.
     - The tag key can contain a maximum of 36 characters.
     - The tag key must be unique and cannot be empty.
  instances.[N].tags.[N].value
    string    Tag value.
     - This parameter is mandatory when **action** is set to **create** and is optional when **action** is set to **delete**.
     - The tag value can contain a maximum of 43 characters.
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].description
    string    Description about the instance.
  instances.[N].cpu_type
    string    CPU type of the instance. Generally, the value is **x86_64** or **aarch64**.
  instances.[N].az_codes.[N]
    array<string>    AZs where there are available resources.
  instances.[N].features.support_acl
    boolean    Whether ACL is supported
    - true
    - false
  instances.[N].features.support_transparent_client_ip
    boolean    Whether the instance supports client IP transparent transmission
    - true
    - false
  instances.[N].features.support_ssl
    boolean    Whether SSL is supported
    - true
    - false
  instances.[N].features.support_audit_log
    boolean    Whether SSL is supported audit log
    - true: 是
    - false: 否
  instances.[N].sub_status
    string    Real example state.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_num": 1,
  "instances": [
    {
      "access_user": null,
      "az_codes": [
        {
          "az_code": "cn-north-4a"
        }
      ],
      "capacity": 4,
      "capacity_minor": null,
      "charging_mode": 0,
      "cpu_type": "x86_64",
      "created_at": "2019-05-31T03:15:40.631Z",
      "description": "Description about the instance.",
      "domain_name": null,
      "enable_publicip": false,
      "enable_ssl": false,
      "engine": "Redis",
      "engine_version": "3.0",
      "enterprise_project_id": 0,
      "instance_id": "12073516-dab2-40a8-a285-4c5da07891ae",
      "ip": "192.168.0.82",
      "maintain_begin": "02:00:00",
      "maintain_end": "06:00:00",
      "max_memory": 3277,
      "name": "dcs-single-test-1",
      "no_password_access": "false",
      "order_id": "CS2005271528ZYJH2",
      "port": 6379,
      "publicip_address": null,
      "publicip_id": {},
      "security_group_id": "0cc8fdb7-872a-49da-a062-88ccc39463b5",
      "service_task_id": "",
      "service_upgrade": false,
      "spec_code": "dcs.single_node",
      "status": "RUNNING",
      "subnet_id": "b9848bd2-5557-4855-8fac-36fc6e43d16a",
      "tags": [
        {
          "key": 1,
          "value": "DCS"
        }
      ],
      "used_memory": 1,
      "user_id": "d53977d1adfb49c5b025ba7d33a13fd7",
      "user_name": "hwclouduser",
      "vpc_id": "f963ebe1-0346-4ab6-ad35-4d56154fb4ab",
      "vpc_name": "vpc-weihuazu"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid offset in the request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
