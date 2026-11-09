# CreateScalingConfig

This API is used to create an AS configuration.An AS configuration is a template specifying specifications for the instances to be added to an AS group.The AS configuration is decoupled from the AS group. An AS configuration can be used by multiple AS groups.Up to 100 AS configurations can be created for each user.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/scaling_configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_config.cpu_options.hw_cpu_threads
    optional    integer    body    Specifies whether to enable CPU hyper-threading. The value can be 1 or 2.
  --instance_config.dedicated_host_id
    optional    string    body    Specifies the ID of a DeH.NOTE:This parameter is valid only when tenancy is set to dedicated.If this parameter is specified, ECSs will be created on a specified DeH.If this parameter is not specified, the system automatically selects the DeH with the maximum available memory size from the DeHs that meet specifications requirements to create the ECSs, thereby balancing load of the DeHs.
  --instance_config.disk.[N].data_disk_image_id
    optional    string    body    Specifies the ID of a data disk image used to export data disks of an ECS.
  --instance_config.disk.[N].dedicated_storage_id
    optional    string    body    Specifies a DSS device ID for creating an ECS disk.NOTE:Specify DSS devices for all disks in an AS configuration or not. If DSS devices are specified, all the data stores must belong to the same AZ, and the disk types supported by a DSS device for a disk must be the same as the volume_type value.
  --instance_config.disk.[N].disk_type
    optional    string    body    Specifies a disk type. The options are as follows:
    
    DATA: indicates a data disk.
    SYS: indicates a system disk.
    NOTE:
    System disk encryption is not supported.
  --instance_config.disk.[N].iops
    optional    integer    body    Specifies the IOPS configured for an EVS disk. This parameter is mandatory only when volume_type is set to GPSSD2 or ESSD2.
  --instance_config.disk.[N].metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.NOTE:System disk encryption is not supported.For details about how to obtain the CMK ID, see Querying the List of CMKs(https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --instance_config.disk.[N].metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).If this parameter does not exist, the disk will not be encrypted by default.NOTE:System disk encryption is not supported.
  --instance_config.disk.[N].size
    optional    integer    body    Specifies the disk size. The unit is GB.The system disk size ranges from 1 to 1024 and must be greater than or equal to the minimum size (min_disk value) of the system disk specified in the image.The data disk size ranges from 10 to 32768.
  --instance_config.disk.[N].snapshot_id
    optional    string    body    Specifies the disk backup snapshot ID for restoring the system disk and data disks using a full-ECS backup when a full-ECS image is used.NOTE:Each disk in an AS configuration must correspond to a disk backup in the full-ECS backup by snapshot_id.
  --instance_config.disk.[N].throughput
    optional    integer    body    Specifies the throughput of an EVS disk. The unit is MiB/s. This parameter is mandatory when volumetype is set to GPSSD2 and cannot be configured when volume_type is set to other values.
  --instance_config.disk.[N].volume_type
    optional    string    body    Specifies the ECS system disk type. The disk type must match the available disk type.SATA: common I/O disk typeSAS: high I/O disk typeSSD: ultra-high I/O disk typeGPSSD: general-purpose SSD disk typeco-p1: high I/O (performance-optimized I) disk typeuh-l1: ultra-high I/O (latency-optimized) disk typeIf the specified disk type is not available in the AZ, the disk will fail to create.NOTE:For HANA, HL1, and HL2 ECSs, use co-p1 and uh-l1 disks. For other ECSs, do not use co-p1 or uh-l1 disks.For details about disk types, see[Disk Types and Disk Performance.](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html)。
  --instance_config.flavorRef
    optional    string    body    Specifies the ECS flavor ID. A maximum of 10 flavors can be selected. Use a comma (,) to separate multiple flavor IDs. You can obtain its value from the API for querying details about flavors and extended flavor information.
  --instance_config.imageRef
    optional    string    body    Specifies the image ID. Its value is the same as that of image_id for specifying the image selected during ECS creation. Obtain the value using the API for querying images. .
  --instance_config.instance_id
    optional    string    body    Specifies the ECS ID. When using the existing ECS specifications as the template to create AS configurations, specify this parameter. In this case, the flavorRef, imageRef, disk, tenancy, dedicated_host_id, and security_groups fields do not take effect.If the instance_id field is not specified, flavorRef, imageRef, and disk fields are mandatory.
  --instance_config.key_name
    optional    string    body    Specifies the name of the SSH key pair used to log in to the ECS.NOTE:If both key_name and user_data are specified, user_data only injects user data.
  --instance_config.market_type
    optional    string    body    Specifies a billing mode for an ECS. The options are as follows:
    
    Pay-per-use, which is not specified
    Spot pricing
  --instance_config.metadata.admin_pass
    optional    string    body    Specifies the initial login password of the administrator account for logging in to an ECS using password authentication. The Linux administrator is root, and the Windows administrator is Administrator.Password complexity requirements:Consists of 8 to 26 characters.Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./?The password cannot contain the username or the username in reversed order.The Windows ECS password cannot contain the username, the username in reversed order, or more than two consecutive characters in the username.
  --instance_config.multi_flavor_priority_policy
    optional    string    body    Specifies the priority policy used when there are multiple flavors and instances to be created using an AS configuration.PICK_FIRST (default): When an ECS is added for capacity expansion, the target flavor is determined in the order in the flavorRef list.COST_FIRST: When an ECS is added for capacity expansion, the target flavor is determined for minimal expenses.
  --instance_config.personality.[N].content
    optional    string    body    Specifies the content of the injected file.The value must be the information after the content of the injected file is encoded using Base64.
  --instance_config.personality.[N].path
    optional    string    body    Specifies the path of the injected file.For Linux OSs, specify the path, for example, /etc/foo.txt, for storing the injected file.For Windows, the injected file is automatically stored in the root directory of drive C. You only need to specify the file name, for example, foo. The file name contains only letters and digits.
  --instance_config.public_ip.eip.bandwidth.charging_mode
    optional    string    body    Specifies the bandwidth billing mode.The options are as follows:bandwidth: billed by bandwidth.traffic: billed by traffic.If the parameter value is out of the preceding options, creating the ECS will fail.NOTE:If share_type is set to PER, this parameter is mandatory.If share_type is set to WHOLE, this parameter is invalid.
  --instance_config.public_ip.eip.bandwidth.id
    optional    string    body    Specifies the bandwidth ID. When using a shared bandwidth, you can select an existing shared bandwidth to create an EIP.NOTE:If share_type is set to PER, this parameter is invalid.If share_type is set to WHOLE, this parameter is mandatory.
  --instance_config.public_ip.eip.bandwidth.share_type
    optional    string    body    Specifies the bandwidth sharing type.
    
    Enumerated values of the sharing type:
    
    PER: dedicated
    WHOLE: shared
  --instance_config.public_ip.eip.bandwidth.size
    optional    integer    body    Specifies the bandwidth (Mbit/s). The value range for bandwidth billed by duration is 1 to 2000 and that for bandwidth billed by traffic is 1 to 300.NOTE:If share_type is set to PER, this parameter is mandatory. If share_type is set to WHOLE, this parameter is invalid.The specific range may vary depending on the configuration in each region. You can see the bandwidth range of each region on the management console.The minimum unit for bandwidth varies depending on the bandwidth range.The minimum unit is 1 Mbit/s if the allowed bandwidth size ranges from 0 to 300 Mbit/s (with 300 Mbit/s included).The minimum unit is 50 Mbit/s if the allowed bandwidth size ranges 300 Mbit/s to 1000 Mbit/s (with 1000 Mbit/s included).The minimum unit is 500 Mbit/s if the allowed bandwidth size is greater than 1000 Mbit/s.
  --instance_config.public_ip.eip.ip_type
    optional    string    body    Specifies the EIP type.
    
    Enumerated values of the IP address type:
    
    5_bgp: indicates the dynamic BGP.
    5_sbgp: indicates the static BGP.
    5_telcom: indicates China Telecom.
    5_union: indicates China Unicom.
  --instance_config.security_groups.[N].id
    optional    string    body    Specifies the ID of the security group.
  --instance_config.server_group_id
    optional    string    body    Specifies the ECS group ID.
  --instance_config.tag_transmission_policy
    optional    string    body    Tag transmission policy. OVERRIDE indicates that scaling configuration tags are used during scaling. SUPPRESS indicates that scaling group tags are used during scaling. Default value: SUPPRESS.
  --instance_config.tags.[N].key
    optional    string    body    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  --instance_config.tags.[N].value
    optional    string    body    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
  --instance_config.tenancy
    optional    string    body    Specifies that ECSs are created on DeHs. Options:
    
    dedicated: Specifies that ECSs are created on DeHs.
    This parameter is not specified.
  --instance_config.user_data
    optional    string    body    Specifies the user data to be injected during the ECS creation process. Text, text files, and gzip files can be injected.Constraints:The content to be injected must be encoded with base64. The maximum size of the content to be injected (before encoding) is 32 KB.If key_name is not specified, the data injected by user_data is the password of user root for logging in to the ECS by default.This parameter is mandatory when you create a Linux ECS using the password authentication mode. Its value is the initial user root password.Password complexity requirements:Consists of 8 to 26 characters.Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?).NOTE:Data injection is not supported for ECSs that use a Linux image and the password login mode.
  --scaling_configuration_name
    optional    string    body    Specifies the AS configuration name. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 64 characters.
  --source_scaling_configuration_id
    optional    string    body    Specifies the ID of the source AS configuration, which will be used together with instance_config to create a new AS configuration.
    If instance_id is specified in instance_config, instance_id is preferentially used to create the new AS configuration, and source_scaling_configuration_id does not take effect.
    If instance_id is not specified in instance_config, source_scaling_configuration_id and instance_config are used together to create the new AS configuration.
    If a parameter in instance_config is set to null, the corresponding setting of the source AS configuration takes effect.
    If a parameter in instance_config is not set to null or left empty, this parameter overwrites the corresponding setting of the source AS configuration.
    If source_scaling_configuration_id is not specified, scaling_configuration_name and instance_config are mandatory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS CreateScalingConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateScalingConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_config": {
      "cpu_options": {
        "hw_cpu_threads": 0
      },
      "dedicated_host_id": "string",
      "disk": [
        {
          "data_disk_image_id": "string",
          "dedicated_storage_id": "string",
          "disk_type": "SYS",
          "iops": 0,
          "metadata": {
            "__system__cmkid": "string",
            "__system__encrypted": "string"
          },
          "size": 0,
          "snapshot_id": "string",
          "throughput": 0,
          "volume_type": "SATA"
        }
      ],
      "flavorRef": "string",
      "imageRef": "string",
      "instance_id": "string",
      "key_name": "string",
      "market_type": "spot",
      "metadata": {
        "admin_pass": "string"
      },
      "multi_flavor_priority_policy": "PICK_FIRST",
      "personality": [
        {
          "content": "string",
          "path": "string"
        }
      ],
      "public_ip": {
        "eip": {
          "bandwidth": {
            "charging_mode": "bandwidth",
            "id": "string",
            "share_type": "PER",
            "size": 0
          },
          "ip_type": "5_bgp"
        }
      },
      "security_groups": [
        {
          "id": "6c22a6c0-b5d2-4a84-ac56-51090dcc33be"
        }
      ],
      "server_group_id": "string",
      "tag_transmission_policy": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tenancy": "dedicated",
      "user_data": "string"
    },
    "scaling_configuration_name": "as-config-tlzq",
    "source_scaling_configuration_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS CreateScalingConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  scaling_configuration_id
    string    Specifies the AS configuration ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scaling_configuration_id": "f8327883-6a07-4497-9a61-68c03e8e72a2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
