# CreateDesktop

Creates and assigns a desktop to a user. After the desktop is created, the user can log in to the desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_type
    required    string    body    Specifies the cloud desktop type.
    - DEDICATED: dedicated desktop for a single user.
    - SHARED: Multiple users share the desktop.
  --image_id
    required    string    body    Image ID. This parameter is used together with **product_id** for creating desktops using custom images.
  --image_type
    required    string    body    Image type. The default value is **private**.
    
    - private: a private image
    - gold: a public image
  --product_id
    required    string    body    Package ID.
  --root_volume.size
    required    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --root_volume.type
    required    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --apply_shared_vpc_dedicated_param.address
    optional    string    body    Shared VPC Direct Connect address specified by the tenant.
  --apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --apply_shared_vpc_dedicated_param.port
    optional    integer    body    Shared VPC Direct Connect address port specified by the tenant.
  --availability_zone
    optional    string    body    AZ. Desktops are created in the specified AZ.
  --buy_type
    optional    string    body    Purchase option on the console. The default value is **custom**.
    
    - **speed**: quick purchase
    - **custom**: custom purchase
  --data_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --data_volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --data_volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --data_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --data_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --desktop_ips.[N]
    optional    array<string>    body    IP addresses assigned to the desktop. The value ranges from 0 to 100.
  --desktop_name
    optional    string    body    This parameter is used together with **size**. If **size** is set to **1**, this parameter indicates the desktop name, which consists of 1 to 15 characters. If **size** is set to a value greater than **1**, this parameter indicates the desktop name prefix, which consists of 1 to 13 characters.
  --desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify the desktop name generation policy. If a desktop name is specified, the specified desktop name is used preferentially.
  --desktops.[N].computer_name
    optional    string    body    Desktop name, which must be unique. The desktop name can contain 1 to 15 characters in letters, digits, and hyphens (-). It must start with a letter or digit and cannot end with a hyphen (-).
  --desktops.[N].copy_volume_desktop_id
    optional    string    body    ID of the desktop whose data disk needs to be copied. If this parameter is specified, **copy_volume_ids** cannot be empty.
  --desktops.[N].copy_volume_ids.[N]
    optional    array<string>    body    List of IDs of the data disks that need to be copied. If this parameter is specified, **copy_volume_desktop_id** cannot be empty, and the disks must belong to the desktop.
  --desktops.[N].desktop_name_prefix
    optional    string    body    Desktop name prefix. This parameter takes effect when **computer_name** is not specified.
  --desktops.[N].domain
    optional    string    body    Domain to which the user belongs.
  --desktops.[N].if_delete_old_desktop
    optional    boolean    body    Whether to delete the old desktop that is billed on a pay-per-use basis. If this parameter is set to **true**, the old desktop is deleted after the new desktop is provisioned and the disk is copied.
  --desktops.[N].os_host_name
    optional    string    body    Computer name in the OS.
  --desktops.[N].user_email
    optional    string    body    Valid user email. After a desktop is created, the system informs users through emails.
  --desktops.[N].user_group
    optional    string    body    User group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --desktops.[N].user_name
    optional    string    body    User to whom a desktop belongs. After a desktop is created, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 32 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 32 characters.
  --desktops.[N].user_phone
    optional    string    body    Mobile number of a valid user.
  --domain
    optional    string    body    Domain assigned to the desktop.
  --eip.bandwidth_size
    optional    integer    body    Bandwidth size.
  --eip.charge_mode
    optional    string    body    EIP bandwidth billing mode.
    - **TRAFFIC**: billed by traffic.
    - **BANDWIDTH**: billed by bandwidth.
  --eip.id
    optional    string    body    ID of the EIP bound to the desktop. If this parameter is specified, the EIP is preferentially bound.
  --eip.type
    optional    string    body    EIP type.
  --email_notification
    optional    boolean    body    Whether to send an email to notify the desktop user after a desktop is created. The default value is **true**.
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --hour_package_offering_id
    optional    string    body    Offering ID of an hourly desktop package.
  --hour_package_product_id
    optional    string    body    Hourly desktop package ID.
  --if_mount_old_desktop_disk
    optional    boolean    body    Whether to mount the disk of the old desktop as a data disk when a new desktop is provisioned.
  --nics.[N].subnet_id
    optional    string    body    ID of the subnet on which the NIC works.
  --ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --root_volume.iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --root_volume.kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --root_volume.throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --security_groups.[N].id
    optional    string    body    Security group ID.
  --size
    optional    integer    body    Number of desktops that are not assigned to users. This parameter cannot be used together with **desktops**. It is used together with **desktop_name**.
  --tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateDesktop --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktop --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apply_shared_vpc_dedicated_param": {
      "address": "string",
      "availability_zone": [
        {}
      ],
      "port": 0
    },
    "availability_zone": "string",
    "buy_type": "string",
    "data_volumes": [
      {
        "iops": 0,
        "kms_id": "string",
        "size": 0,
        "throughput": 0,
        "type": "string"
      }
    ],
    "desktop_ips": [
      {}
    ],
    "desktop_name": "string",
    "desktop_name_policy_id": "string",
    "desktop_type": "DEDICATED",
    "desktops": [
      {
        "computer_name": "string",
        "copy_volume_desktop_id": "string",
        "copy_volume_ids": [
          {}
        ],
        "desktop_name_prefix": "string",
        "domain": "string",
        "if_delete_old_desktop": true,
        "os_host_name": "string",
        "user_email": "string",
        "user_group": "string",
        "user_name": "string",
        "user_phone": "string"
      }
    ],
    "domain": "string",
    "eip": {
      "bandwidth_size": 0,
      "charge_mode": "TRAFFIC",
      "id": "string",
      "type": "string"
    },
    "email_notification": true,
    "enterprise_project_id": "string",
    "hour_package_offering_id": "string",
    "hour_package_product_id": "string",
    "if_mount_old_desktop_disk": true,
    "image_id": "string",
    "image_type": "string",
    "nics": [
      {
        "subnet_id": "string"
      }
    ],
    "ou_name": "string",
    "product_id": "string",
    "root_volume": {
      "iops": 0,
      "kms_id": "string",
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
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateDesktop --cli-profile=profileName --cli-jsonInput=request.json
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
