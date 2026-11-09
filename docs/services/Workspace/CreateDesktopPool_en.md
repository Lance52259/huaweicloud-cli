# CreateDesktopPool

Creates and assigns a desktop pool to a user or user group. When the user logs in, the user is bound to one of the desktops.
To use this function, you need to authorize the cloud service by calling the API for enabling the agency function.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    body    Image ID. This parameter is used together with **product_id** for creating desktops using custom images.
  --image_type
    required    string    body    Specifies the image type. The default value is **private**.
    
    - private: Private image.
    - gold: Public image.
  --name
    required    string    body    Desktop pool name, which must be unique. The desktop name can contain 1 to 64 characters, including uppercase letters, lowercase letters, digits, and hyphens (-).
  --product_id
    required    string    body    Package ID.
  --root_volume.size
    required    integer    body    Disk capacity in GB.
  --root_volume.type
    required    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  --size
    required    integer    body    Desktop pool size: number of desktops to be created in the current desktop pool.
  --subnet_ids.[N]
    required    array<string>    body    ID of the subnet used for creating a desktop.
  --type
    required    string    body    Desktop pool type. The options are **DYNAMIC** (dynamic pool) and **STATIC** (static pool).
  --authorized_objects.[N].created_at
    optional    string    body    Creation time.
  --authorized_objects.[N].domain
    optional    string    body    Domain name of the user/user group.
  --authorized_objects.[N].object_id
    optional    string    body    User ID or user group ID.
  --authorized_objects.[N].object_name
    optional    string    body    Username or user group name.
  --authorized_objects.[N].object_type
    optional    string    body    Enumeration of bound object types.
    
    - USER: user
    - USER_GROUP: user group
  --authorized_objects.[N].user_group
    optional    string    body    Specifies the user permission group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: Standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --autoscale_policy.auto_isolation_enable
    optional    boolean    body    Automatic fault isolation switch.
  --autoscale_policy.auto_isolation_max_num
    optional    integer    body    Maximum number of desktops that can be automatically isolated. The default value is **1000**.
  --autoscale_policy.autoscale_type
    optional    string    body    Auto scaling type. The options are as follows: ACCESS_CREATED: created during access; AUTO_CREATED: auto scaling.
  --autoscale_policy.idle_retention_duration
    optional    integer    body    Idle desktop reservation duration, in minutes.
  --autoscale_policy.max_auto_created
    optional    integer    body    Maximum number of desktops that can be automatically created.
  --autoscale_policy.min_idle
    optional    integer    body    Number of reserved idle desktops.
  --autoscale_policy.min_retention
    optional    integer    body    Minimum number of desktops.
  --autoscale_policy.once_auto_created
    optional    integer    body    Number of desktops that can be automatically created at a time. (deprecated)
  --availability_zone
    optional    string    body    AZ. Desktops are created in the specified AZ.
  --data_volumes.[N].id
    optional    string    body    Specifies the IDs of the disks to be operated in batches.
  --data_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --data_volumes.[N].kms_id
    optional    string    body    KMS key ID.
  --data_volumes.[N].resource_spec_code
    optional    string    body    Specifications.
  --data_volumes.[N].size
    optional    integer    body    Disk capacity in GB.
  --data_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --data_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  --description
    optional    string    body    Desktop pool description.
  --desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify the desktop name generation policy.
  --disconnected_retention_period
    optional    integer    body    Number of minutes within which the binding relationship between a user and a desktop is retained when the dynamic pool desktop is disconnected. After the binding relationship times out, the user is automatically unbound.
  --domain
    optional    string    body    Domain assigned to the desktop.
  --enable_autoscale
    optional    boolean    body    Specifies whether to enable auto scaling for the desktop pool. The value **false** indicates that auto scaling is disabled, and the value **true** indicates that auto scaling is enabled.
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --flavor_id
    optional    string    body    Product specification ID.
  --ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --root_volume.id
    optional    string    body    Specifies the IDs of the disks to be operated in batches.
  --root_volume.iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --root_volume.kms_id
    optional    string    body    KMS key ID.
  --root_volume.resource_spec_code
    optional    string    body    Specifications.
  --root_volume.throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --security_groups.[N].id
    optional    string    body    Security group ID.
  --tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --user_reset_policy.enable
    optional    boolean    body    Switch.
  --user_reset_policy.reset_count_per_day
    optional    integer    body    Number of automatic retries per day. The number of resets is updated at 00:00 every day.
  --vpc_id
    optional    string    body    Specifies the VPC ID when the desktop is created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateDesktopPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktopPool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authorized_objects": [
      {
        "created_at": "string",
        "domain": "string",
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER",
        "user_group": "string"
      }
    ],
    "autoscale_policy": {
      "auto_isolation_enable": true,
      "auto_isolation_max_num": 0,
      "autoscale_type": "ACCESS_CREATED",
      "idle_retention_duration": 0,
      "max_auto_created": 0,
      "min_idle": 0,
      "min_retention": 0,
      "once_auto_created": 0
    },
    "availability_zone": "string",
    "data_volumes": [
      {
        "id": "string",
        "iops": 0,
        "kms_id": "string",
        "resource_spec_code": "string",
        "size": 0,
        "throughput": 0,
        "type": "string"
      }
    ],
    "description": "string",
    "desktop_name_policy_id": "string",
    "disconnected_retention_period": 0,
    "domain": "string",
    "enable_autoscale": true,
    "enterprise_project_id": "string",
    "flavor_id": "string",
    "image_id": "string",
    "image_type": "string",
    "name": "string",
    "ou_name": "string",
    "product_id": "string",
    "root_volume": {
      "id": "string",
      "iops": 0,
      "kms_id": "string",
      "resource_spec_code": "string",
      "size": 0,
      "throughput": 0,
      "type": "string"
    },
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "size": 0,
    "subnet_ids": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "type": "DYNAMIC",
    "user_reset_policy": {
      "enable": true,
      "reset_count_per_day": 0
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
hcloud Workspace CreateDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the cloud desktop creation task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3979904c-7beb-4f34-835f-2fa989a5550a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
