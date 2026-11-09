# ListInstancesByTag

This API is used to query instance by tags.

- Service: CBH (CBH)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cbs/instance/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    header    Specifies the number of records to be queried. This parameter is not available when action is set to count. If action is set to filter, the default value is 1000. The maximum value is 1000, and the minimum value is 1.
  --offset
    optional    string    header    Index position. This parameter is not available when **action** is set to **count**. If **offset** is set to *N*, the resource query starts from the N+1 piece of data. If **action** is set to **filter**, the value of **offset** is **0** by default, indicating that the query starts from the first piece of data. The **offset** value must be a number and cannot be a negative number.
  --matches.[N].key
    optional    string    body    Tag key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
  --not_tags.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --not_tags_any.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --sys_tags.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --sys_tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --tags.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --tags_any.[N].key
    optional    string    body    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  --tags_any.[N].values.[N]
    optional    array<string>    body    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
  --without_any_tag
    optional    boolean    body    Specifies any tag that is not contained. If this parameter is set to **true**, all resources without tags are queried.
    
    In this case, the tags, tags_any, not_tags, and not_tags_any fields are ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH ListInstancesByTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH ListInstancesByTag/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH ListInstancesByTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Instance ID.
  resources.[N].resource_detail.name
    string    CBH instance name.
  resources.[N].resource_detail.server_id
    string    ID of the server where the CBH instance is deployed..
  resources.[N].resource_detail.instance_id
    string    CBH instance ID.
  resources.[N].resource_detail.alter_permit
    boolean    Whether the CBH instance can be expanded.
    - **true**: Yes
    - **false**: No
  resources.[N].resource_detail.enterprise_project_id
    string    Project ID.
  resources.[N].resource_detail.period_num
    string    Number of subscription periods of a CBH instance.
  resources.[N].resource_detail.start_time
    string    Start time of the CBH instance, in timestamp format.
  resources.[N].resource_detail.end_time
    string    End time of the CBH instance, in timestamp format.
  resources.[N].resource_detail.created_time
    string    Time when the CBH instance was created, in UTC format.
  resources.[N].resource_detail.upgrade_time
    integer    Upgrade schedule of the CBH instance, in the format of timestamp.
  resources.[N].resource_detail.update
    string    Whether the CBH instance can be upgraded. 
    - **OLD**: The current version is the latest one.
    - **NEW**: Can be upgraded.
    - **CROSS_OS**: Can be upgraded to any later versions.
    - **ROLLBACK**: Can be rolled back.
  resources.[N].resource_detail.bastion_version
    string    Current version of the CBH instance.
  resources.[N].resource_detail.az_info.region
    string    ID of the AZ where the CBH instance locates.
  resources.[N].resource_detail.az_info.zone
    string    ID of the AZ where the CBH instance locates. (In primary/standby mode, the ID of the AZ where the primary instance locates is required.)
  resources.[N].resource_detail.az_info.availability_zone_display
    string    AZ where the CBH instance locates. (In primary/standby mode, the ID of the AZ where the primary instance locates is required. Name)
  resources.[N].resource_detail.az_info.slave_zone
    string    AZ where the standby CBH instance locates.
  resources.[N].resource_detail.az_info.slave_zone_display
    string    AZ where the standby CBH instance locates.
  resources.[N].resource_detail.status_info.status
    string    CBH instance status 
    - **SHOUTOFF**: Closed
    - **ACTIVE**: Running
    - **DELETING**: Deleting
    - **BUILD**: Creating
    - **DELETED**: Deleting
    - **ERROR**: Faulty
    - **HAWAIT**: Waiting for the standby node to be created
    - **FROZEN**: Frozen
    - **UPGRADING**: Upgrading
    - **UNPAID**: Pending Payment
    - **RESIZE**: Changing specifications
    - **DILATATION**: Expanding capacity
    - **HA**: Configuring HA
  resources.[N].resource_detail.status_info.task_status
    string    CBH instance status. 
    - powering-on: Started
    - powering-off: Stopped
    - rebooting: Rebooting
    - delete_wait: Deleting
    - frozen: Frozen
    - NO_TASK: Running
    - unfrozen: Unfrozen 
    - alter: Changing
    - updating: Upgrading
    - configuring-ha: Configuring HA
    - data-migrating: Migrating data
    - rollback: Rolling back to the previous version.
    - traffic-switchover: Traffic switching
  resources.[N].resource_detail.status_info.create_instance_status
    string    Status of a CBH instance during instance creation.
    - **Waiting for payment**: Waiting for payment
    - **creating-network**: Creating a network.
    - **creating-server**: Creating the service.
    - **tranfering-horizontal-network**: Establishing network connections.
    - **adding-policy-route**: Adding a routing policy.
    - **configing-dns**: Configuring DNS.
    - **starting-cbs-service**: The service is running.
    - **setting-init-conf**: Initializing
    - **buying-EIP**: Buying an EIP.
  resources.[N].resource_detail.status_info.instance_status
    string    CBH instance status. 
    - **building**: Creating
    - **deleting**: Deleting
    - **deleted**: Deleted
    - **unpaid**: Unpaid
    - **upgrading**: Upgrading
    - **resizing**: Resizing
    - **abnormal**: Abnormal
    - **error**: Faulty
    - **ok**: Normal
  resources.[N].resource_detail.status_info.instance_description
    string    CBH instance description.
  resources.[N].resource_detail.status_info.fail_reason
    string    Instance creation failure causes.
  resources.[N].resource_detail.resource_info.specification
    string    CBH instance specifications.
  resources.[N].resource_detail.resource_info.order_id
    string    Order ID.
  resources.[N].resource_detail.resource_info.resource_id
    string    CBH instance ID, in the UUID format.
  resources.[N].resource_detail.resource_info.data_disk_size
    number    Size of the data disk for the CBH instance, in TB.
  resources.[N].resource_detail.resource_info.disk_resource_id.[N]
    array<string>    ID of the data disk for the CBH instance.
  resources.[N].resource_detail.network.vip
    string    Floating IP address of the CBH instance (This field is returned when the instance is deployed in primary/standby mode.)
  resources.[N].resource_detail.network.web_port
    string    Port used for accessing the CBH instance with a web browser.
  resources.[N].resource_detail.network.public_ip
    string    EIP bound to the CBH instance.
  resources.[N].resource_detail.network.public_id
    string    ID of the EIP bound to the CBH instance, in the UUID format.
  resources.[N].resource_detail.network.private_ip
    string    Private IP address of the CBH instance
  resources.[N].resource_detail.network.vpc_id
    string    ID of the VPC where the CBH instance locates.
  resources.[N].resource_detail.network.subnet_id
    string    ID of the subnet where the CBH instance locates.
  resources.[N].resource_detail.network.security_group_id
    string    ID of the Security group where the CBH instance locates.
  resources.[N].resource_detail.ha_info.ha_id
    string    IDs of the primary and standby instances.
  resources.[N].resource_detail.ha_info.instance_type
    string    Instance type. The value can be: 
    - **master**: Primary instance
    - **slave**: Standby instance
  resources.[N].tags.[N].key
    string    Tag key. A tag key can contain up to 128 characters.
  resources.[N].tags.[N].value
    string    Tag value. Each value can contain a maximum of 255 characters.
  resources.[N].sys_tags.[N].key
    string    Tag key. A tag key can contain up to 128 characters.
  resources.[N].sys_tags.[N].value
    string    Tag value. Each value can contain a maximum of 255 characters.
  resources.[N].resource_name
    string    Resource name.
  total_count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "5aa119a8-xxxx-45a7-xxxx-88e12788xxxx"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
