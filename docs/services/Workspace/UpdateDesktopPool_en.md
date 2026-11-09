# UpdateDesktopPool

Modify desktop pool attributes.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/desktop-pools/{{pool_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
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
    optional    string    body    AZ of a desktop pool.
  --data_volumes.[N].id
    optional    string    body    Specifies the IDs of the disks to be operated in batches.
  --data_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by a disk per second.
  --data_volumes.[N].kms_id
    optional    string    body    KMS key ID. To change a key, enter the key ID. To delete a key, enter an empty string. The default value is **null**, indicating that the key is not changed.
  --data_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to a disk per second.
  --data_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  --description
    optional    string    body    Desktop pool description.
  --desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify the desktop name generation policy.
  --disconnected_retention_period
    optional    integer    body    Number of minutes within which the binding relationship between a user and a desktop is retained when the desktop is disconnected. After the binding relationship times out, the user is automatically unbound.
  --enable_autoscale
    optional    boolean    body    Specifies whether to enable auto scaling for the desktop pool. The value **false** indicates that auto scaling is disabled, and the value **true** indicates that auto scaling is enabled.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --in_maintenance_mode
    optional    boolean    body    In administrator maintenance mode or not.
  --name
    optional    string    body    Desktop pool name, which must be unique. The desktop name can contain 1 to 64 characters, including uppercase letters, lowercase letters, digits, and hyphens (-).
  --ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --root_volume.id
    optional    string    body    Specifies the IDs of the disks to be operated in batches.
  --root_volume.iops
    optional    integer    body    Number of read/write operations performed by a disk per second.
  --root_volume.kms_id
    optional    string    body    KMS key ID. To change a key, enter the key ID. To delete a key, enter an empty string. The default value is **null**, indicating that the key is not changed.
  --root_volume.throughput
    optional    integer    body    Amount of data read from and written to a disk per second.
  --root_volume.type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    - SAS: High I/O;
    - SSD: Ultra-high I/O
  --security_groups.[N].id
    optional    string    body    Security group ID.
  --subnet_ids.[N]
    optional    array<string>    body    List of desktop pool subnet IDs.
  --tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --user_reset_policy.enable
    optional    boolean    body    Switch.
  --user_reset_policy.reset_count_per_day
    optional    integer    body    Number of automatic retries per day. The number of resets is updated at 00:00 every day.
  --vpc_id
    optional    string    body    VPC ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateDesktopPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateDesktopPool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
        "throughput": 0,
        "type": "string"
      }
    ],
    "description": "string",
    "desktop_name_policy_id": "string",
    "disconnected_retention_period": 0,
    "enable_autoscale": true,
    "enterprise_project_id": "string",
    "in_maintenance_mode": true,
    "name": "string",
    "ou_name": "string",
    "root_volume": {
      "id": "string",
      "iops": 0,
      "kms_id": "string",
      "throughput": 0,
      "type": "string"
    },
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "subnet_ids": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "user_reset_policy": {
      "enable": true,
      "reset_count_per_day": 0
    },
    "vpc_id": "string"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
