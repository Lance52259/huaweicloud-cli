# ListScalingConfigs

This API is used to query AS configurations based on search criteria. The results are displayed by page.Search criteria can be the AS configuration name, image ID, start line number, and number of records.If no search criteria are specified, a maximum of 20 AS configurations can be queried for a tenant by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    optional    string    query    Specifies the image ID. It is same as imageRef.
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value range is 0 to 100.
  --scaling_configuration_name
    optional    string    query    Specifies the AS configuration name.
    
    Supports fuzzy search.
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListScalingConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_id": "value",
    "limit": 1,
    "scaling_configuration_name": "value",
    "start_number": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListScalingConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Specifies the total number of query records.
  start_number
    integer    Specifies the start line number.
  limit
    integer    Specifies the number of query records.
  scaling_configurations.[N].scaling_configuration_id
    string    Specifies the AS configuration ID. This parameter is globally unique.
  scaling_configurations.[N].tenant
    string    Specifies the tenant ID.
  scaling_configurations.[N].scaling_configuration_name
    string    Specifies the AS configuration name.
  scaling_configurations.[N].instance_config.flavorRef
    string    Specifies the ECS flavor ID.
  scaling_configurations.[N].instance_config.imageRef
    string    Specifies the image ID. It is same as image_id.
  scaling_configurations.[N].instance_config.disk.[N].size
    integer    Specifies the disk size. The unit is GB.
  scaling_configurations.[N].instance_config.disk.[N].volume_type
    string    Specifies the disk type.
  scaling_configurations.[N].instance_config.disk.[N].disk_type
    string    Specifies whether the disk is a system disk or a data disk. DATA indicates a data disk. SYS indicates a system disk.
  scaling_configurations.[N].instance_config.disk.[N].dedicated_storage_id
    string    Specifies the ID of the DSS device for the disk.
  scaling_configurations.[N].instance_config.disk.[N].data_disk_image_id
    string    Specifies the ID of the data disk image for creating a data disk.
  scaling_configurations.[N].instance_config.disk.[N].snapshot_id
    string    Specifies the disk backup snapshot ID.
  scaling_configurations.[N].instance_config.disk.[N].metadata.__system__encrypted
    string    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).If this parameter does not exist, the disk will not be encrypted by default.NOTE:System disk encryption is not supported.
  scaling_configurations.[N].instance_config.disk.[N].metadata.__system__cmkid
    string    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.NOTE:System disk encryption is not supported.For details about how to obtain the CMK ID, see Querying the List of CMKs(https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  scaling_configurations.[N].instance_config.disk.[N].iops
    integer    Specifies the IOPS configured for an EVS disk.
  scaling_configurations.[N].instance_config.disk.[N].throughput
    integer    Specifies the throughput of an EVS disk.
  scaling_configurations.[N].instance_config.key_name
    string    Specifies the name of the SSH key pair used to log in to the ECS.
  scaling_configurations.[N].instance_config.key_fingerprint
    string    Specifies the fingerprint of the SSH key pair used to log in to the ECS.
  scaling_configurations.[N].instance_config.instance_name
    string    This parameter is reserved.
  scaling_configurations.[N].instance_config.instance_id
    string    This parameter is reserved.
  scaling_configurations.[N].instance_config.adminPass
    string    This parameter is reserved.
  scaling_configurations.[N].instance_config.personality.[N].path
    string    Specifies the path of the injected file.
  scaling_configurations.[N].instance_config.personality.[N].content
    string    Specifies the content of the file to be injected. The file content is encoded using Base64.
  scaling_configurations.[N].instance_config.public_ip.eip.ip_type
    string    Specifies the IP address type.
  scaling_configurations.[N].instance_config.public_ip.eip.bandwidth.size
    integer    Specifies the bandwidth (Mbit/s).
  scaling_configurations.[N].instance_config.public_ip.eip.bandwidth.share_type
    string    Specifies the bandwidth sharing type.
    
    Enumerated values of the sharing type:
    
    PER: dedicated
    WHOLE: shared
  scaling_configurations.[N].instance_config.public_ip.eip.bandwidth.charging_mode
    string    Specifies the bandwidth billing mode.
    
    traffic: billed by traffic.
  scaling_configurations.[N].instance_config.public_ip.eip.bandwidth.id
    string    Specifies the bandwidth ID. You can specify a shared bandwidth when applying for an EIP with the bandwidth whose type is set to WHOLE.
  scaling_configurations.[N].instance_config.user_data
    string    Specifies the Cloud-Init user data, which is encoded using Base64.
  scaling_configurations.[N].instance_config.metadata.admin_pass
    string    Specifies the initial login password of the administrator account for logging in to an ECS using password authentication. The Linux administrator is root, and the Windows administrator is Administrator.Password complexity requirements:Consists of 8 to 26 characters.Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters !@$%^-_=+[{}]:,./?The password cannot contain the username or the username in reversed order.The Windows ECS password cannot contain the username, the username in reversed order, or more than two consecutive characters in the username.
  scaling_configurations.[N].instance_config.security_groups.[N].id
    string    Specifies the ID of the security group.
  scaling_configurations.[N].instance_config.server_group_id
    string    Specifies the ECS group ID.
  scaling_configurations.[N].instance_config.tenancy
    string    Specifies that ECSs are created on DeHs.
  scaling_configurations.[N].instance_config.dedicated_host_id
    string    Specifies the ID of a DeH.
  scaling_configurations.[N].instance_config.market_type
    string    Specifies a billing mode for an ECS, which can be spot pricing or pay-per-use.
  scaling_configurations.[N].instance_config.multi_flavor_priority_policy
    string    Specifies the priority policy used when there are multiple flavors and instances to be created using an AS configuration.
  scaling_configurations.[N].instance_config.cpu_options.hw_cpu_threads
    integer    Specifies whether to enable CPU hyper-threading. The value can be 1 or 2.
  scaling_configurations.[N].instance_config.tags.[N].key
    string    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  scaling_configurations.[N].instance_config.tags.[N].value
    string    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
  scaling_configurations.[N].instance_config.tag_transmission_policy
    string    Tag transmission policy. OVERRIDE indicates that scaling configuration tags are used during scaling. SUPPRESS indicates that scaling group tags are used during scaling. Default value: SUPPRESS.
  scaling_configurations.[N].create_time
    string    Specifies the time when AS configurations are created. The time format complies with UTC.
  scaling_configurations.[N].scaling_group_id
    string    Specifies the ID of the AS group to which the AS configuration is bound.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "scaling_configurations": [
    {
      "create_time": "2021-04-17T07:44:24Z",
      "instance_config": {
        "adminPass": "***",
        "disk": [
          {
            "disk_type": "SYS",
            "size": 40,
            "volume_type": "SATA"
          }
        ],
        "flavorRef": "s2.medium.2",
        "imageRef": "4ffe0dc8-ac16-4d3a-a1e9-5640e4930cea",
        "key_fingerprint": "SHA256:eX6af8hJmcx0FPZu36+E7w8snfp1JwyLb7Qc7qADeIs",
        "key_name": "KeyPair-4671-test",
        "metadata": {},
        "multi_flavor_priority_policy": "PICK_FIRST",
        "security_groups": [
          {
            "id": "c7033a8e-77bd-41db-a6f4-5788c0bb7fa9"
          }
        ]
      },
      "scaling_configuration_id": "8249ba60-321c-4a02-a0ca-c38fdd54ab0f",
      "scaling_configuration_name": "as-config-9818",
      "scaling_group_id": "5294b80e-ee63-4116-bb71-4ea4cadba995",
      "tenant": "06057680f980d5762f0cc01cc6a3a509"
    },
    {
      "create_time": "2021-04-10T03:25:24Z",
      "instance_config": {
        "adminPass": "***",
        "disk": [
          {
            "disk_type": "SYS",
            "size": 40,
            "volume_type": "SATA"
          }
        ],
        "flavorRef": "s2.medium.2,s2.medium.4,s6.small.1",
        "imageRef": "4ffe0dc8-ac16-4d3a-a1e9-5640e4930cea",
        "key_fingerprint": "SHA256:eX6af8hJmcx0FPZu36+E7w8snfp1JwyLb7Qc7qADeIs",
        "key_name": "KeyPair-4671-test",
        "metadata": {},
        "multi_flavor_priority_policy": "PICK_FIRST",
        "security_groups": [
          {
            "id": "c7033a8e-77bd-41db-a6f4-5788c0bb7fa9"
          }
        ]
      },
      "scaling_configuration_id": "ad8ff7b8-eac8-4b91-8ca6-b0fa5391aceb",
      "scaling_configuration_name": "as-config-01",
      "scaling_group_id": "4201a1cd-461c-447e-aa7a-a85aeabea5a3",
      "tenant": "06057680f980d5762f0cc01cc6a3a509"
    }
  ],
  "start_number": 0,
  "total_number": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
