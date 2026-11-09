# CreateDesktopOrder

Creates a desktop order.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/orders/subscribe`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agency_urn
    optional    string    body    URN of the agency authorized to billing services. This parameter is required when you create a yearly/monthly desktop or add a yearly/monthly disk using the RAM shared key.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. The default value is **0**.
  --extend_param.is_auto_pay
    optional    string    body    Whether to automatically pay. **true**: yes; **false** (default value): no
  --hour_package_resources.[N].create_desktops.apply_shared_vpc_dedicated_param.address
    optional    string    body    Shared VPC Direct Connect address specified by the tenant.
  --hour_package_resources.[N].create_desktops.apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --hour_package_resources.[N].create_desktops.apply_shared_vpc_dedicated_param.port
    optional    integer    body    Shared VPC Direct Connect address port specified by the tenant.
  --hour_package_resources.[N].create_desktops.availability_zone
    optional    string    body    AZ. Desktops are created in the specified AZ.
  --hour_package_resources.[N].create_desktops.buy_type
    optional    string    body    Purchase option on the console. The default value is **custom**.
    
    - **speed**: quick purchase
    - **custom**: custom purchase
  --hour_package_resources.[N].create_desktops.data_volumes.[N].iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --hour_package_resources.[N].create_desktops.data_volumes.[N].kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --hour_package_resources.[N].create_desktops.data_volumes.[N].size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --hour_package_resources.[N].create_desktops.data_volumes.[N].throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --hour_package_resources.[N].create_desktops.data_volumes.[N].type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --hour_package_resources.[N].create_desktops.desktop_ips.[N]
    optional    array<string>    body    IP addresses assigned to the desktop. The value ranges from 0 to 100.
  --hour_package_resources.[N].create_desktops.desktop_name
    optional    string    body    This parameter is used together with **size**. If **size** is set to **1**, this parameter indicates the desktop name, which consists of 1 to 15 characters. If **size** is set to a value greater than **1**, this parameter indicates the desktop name prefix, which consists of 1 to 13 characters.
  --hour_package_resources.[N].create_desktops.desktop_name_policy_id
    optional    string    body    Policy ID, which is used to specify the desktop name generation policy. If a desktop name is specified, the specified desktop name is used preferentially.
  --hour_package_resources.[N].create_desktops.desktop_type
    optional    string    body    Specifies the cloud desktop type.
    - DEDICATED: dedicated desktop for a single user.
    - SHARED: Multiple users share the desktop.
  --hour_package_resources.[N].create_desktops.desktops.[N].computer_name
    optional    string    body    Desktop name, which must be unique. The desktop name can contain 1 to 15 characters in letters, digits, and hyphens (-). It must start with a letter or digit and cannot end with a hyphen (-).
  --hour_package_resources.[N].create_desktops.desktops.[N].copy_volume_desktop_id
    optional    string    body    ID of the desktop whose data disk needs to be copied. If this parameter is specified, **copy_volume_ids** cannot be empty.
  --hour_package_resources.[N].create_desktops.desktops.[N].copy_volume_ids.[N]
    optional    array<string>    body    List of IDs of the data disks that need to be copied. If this parameter is specified, **copy_volume_desktop_id** cannot be empty, and the disks must belong to the desktop.
  --hour_package_resources.[N].create_desktops.desktops.[N].desktop_name_prefix
    optional    string    body    Desktop name prefix. This parameter takes effect when **computer_name** is not specified.
  --hour_package_resources.[N].create_desktops.desktops.[N].domain
    optional    string    body    Domain to which the user belongs.
  --hour_package_resources.[N].create_desktops.desktops.[N].if_delete_old_desktop
    optional    boolean    body    Whether to delete the old desktop that is billed on a pay-per-use basis. If this parameter is set to **true**, the old desktop is deleted after the new desktop is provisioned and the disk is copied.
  --hour_package_resources.[N].create_desktops.desktops.[N].os_host_name
    optional    string    body    Computer name in the OS.
  --hour_package_resources.[N].create_desktops.desktops.[N].user_email
    optional    string    body    Valid user email. After a desktop is created, the system informs users through emails.
  --hour_package_resources.[N].create_desktops.desktops.[N].user_group
    optional    string    body    User group to which the desktop user belongs.
    
    - sudo: Linux administrator group.
    - default: Default Linux user group.
    - administrators: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - users: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  --hour_package_resources.[N].create_desktops.desktops.[N].user_name
    optional    string    body    User to whom a desktop belongs. After a desktop is created, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 32 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 32 characters.
  --hour_package_resources.[N].create_desktops.desktops.[N].user_phone
    optional    string    body    Mobile number of a valid user.
  --hour_package_resources.[N].create_desktops.domain
    optional    string    body    Domain assigned to the desktop.
  --hour_package_resources.[N].create_desktops.eip.bandwidth_size
    optional    integer    body    Bandwidth size.
  --hour_package_resources.[N].create_desktops.eip.charge_mode
    optional    string    body    EIP bandwidth billing mode.
    - **TRAFFIC**: billed by traffic.
    - **BANDWIDTH**: billed by bandwidth.
  --hour_package_resources.[N].create_desktops.eip.id
    optional    string    body    ID of the EIP bound to the desktop. If this parameter is specified, the EIP is preferentially bound.
  --hour_package_resources.[N].create_desktops.eip.type
    optional    string    body    EIP type.
  --hour_package_resources.[N].create_desktops.email_notification
    optional    boolean    body    Whether to send an email to notify the desktop user after a desktop is created. The default value is **true**.
  --hour_package_resources.[N].create_desktops.enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
  --hour_package_resources.[N].create_desktops.hour_package_offering_id
    optional    string    body    Offering ID of an hourly desktop package.
  --hour_package_resources.[N].create_desktops.hour_package_product_id
    optional    string    body    Hourly desktop package ID.
  --hour_package_resources.[N].create_desktops.if_mount_old_desktop_disk
    optional    boolean    body    Whether to mount the disk of the old desktop as a data disk when a new desktop is provisioned.
  --hour_package_resources.[N].create_desktops.image_id
    optional    string    body    Image ID. This parameter is used together with **product_id** for creating desktops using custom images.
  --hour_package_resources.[N].create_desktops.image_type
    optional    string    body    Image type. The default value is **private**.
    
    - private: a private image
    - gold: a public image
  --hour_package_resources.[N].create_desktops.nics.[N].subnet_id
    optional    string    body    ID of the subnet on which the NIC works.
  --hour_package_resources.[N].create_desktops.ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --hour_package_resources.[N].create_desktops.product_id
    optional    string    body    Package ID.
  --hour_package_resources.[N].create_desktops.root_volume.iops
    optional    integer    body    Number of read/write operations performed by an EVS disk per second.
  --hour_package_resources.[N].create_desktops.root_volume.kms_id
    optional    string    body    KMS key ID, which is used to encrypt the created disk.
  --hour_package_resources.[N].create_desktops.root_volume.size
    optional    integer    body    Disk capacity in GB. The system disk size ranges from 80 to 32760, and the data disk size ranges from 10 to 32760. The value must be a multiple of 10.
  --hour_package_resources.[N].create_desktops.root_volume.throughput
    optional    integer    body    Amount of data read from and written to an EVS disk per second.
  --hour_package_resources.[N].create_desktops.root_volume.type
    optional    string    body    Desktop data disk type, which must be the same as the disk type provided by the system.
    
    - **SAS**: high I/O
    - **SSD**: ultra-high I/O
    - **GPSSD**: general-purpose SSD
  --hour_package_resources.[N].create_desktops.security_groups.[N].id
    optional    string    body    Security group ID.
  --hour_package_resources.[N].create_desktops.size
    optional    integer    body    Number of desktops that are not assigned to users. This parameter cannot be used together with **desktops**. It is used together with **desktop_name**.
  --hour_package_resources.[N].create_desktops.tags.[N].key
    optional    string    body    Key of a tag, which cannot be empty and can contain a maximum of 128 Unicode characters. A key can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
  --hour_package_resources.[N].create_desktops.tags.[N].value
    optional    string    body    Value of a tag, which can contain a maximum of 43 Unicode characters. A value can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space.
  --hour_package_resources.[N].is_auto_renew
    optional    integer    body    Whether auto-renewal is enabled.
  --hour_package_resources.[N].period_num
    optional    integer    body    Number of subscription periods.
  --hour_package_resources.[N].period_type
    optional    integer    body    Subscription period type. The value can be **2** (monthly) or **3** (yearly). This parameter is mandatory.
  --hour_package_resources.[N].used_up_policy
    optional    string    body    Duration exhaustion policy:
    - **SHUTDOWN_OR_HIBERNATE**: automatic shutdown or hibernation
    - **PAY_PER_USE**: automatic pay-per-use billing
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateDesktopOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateDesktopOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_urn": "string",
    "enterprise_project_id": "string",
    "extend_param": {
      "is_auto_pay": "string"
    },
    "hour_package_resources": [
      {
        "create_desktops": {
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
        "is_auto_renew": 0,
        "period_num": 0,
        "period_type": 0,
        "used_up_policy": "SHUTDOWN_OR_HIBERNATE"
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
hcloud Workspace CreateDesktopOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID, which is returned when an order is successfully placed.
  job_id
    string    Task ID, which is returned when an order is successfully placed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
