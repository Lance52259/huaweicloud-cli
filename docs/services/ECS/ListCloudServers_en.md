# ListCloudServers

Querying the ECS list

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1.1/{{project_id}}/cloudservers/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    AZ where the ECS resides, which is fuzzily matched.
  --availability_zone_eq
    optional    string    query    AZ where the ECS resides, which is exactly matched.
  --charging_mode
    optional    string    query    ECS billing mode.
  --enterprise_project_id
    optional    string    query    Filters ECSs that are associated with an enterprise project.
    To obtain the ECSs associated with all enterprise projects of the user, specify all_granted_eps.
  --expect-fields
    optional    array<string>    query    Controls the query output. Select whether to query based on the default field.
      launched_at：ECS startup time
      key_name：The name of the key pair used to authenticate the ECS.
      locked：Whether the ECS is locked
      root_device_name：System disk device name of the ECS
      tenancy：Creates ECSs on a DeH or in a shared pool
      dedicated_host_id：DeH ID.
      enterprise_project_id：Queries the ECS that is associated with an enterprise project.
      tags：ECS tag list.
      metadata：ECS metadata.
      addresses：Network address of the ECS.
      security_groups：Information about the security group of the ECS.
      volumes_attached：Information about the disks attached to the ECS.
      image：image of ECS
      power_state：ECS power status.
      cpu_options：Custom CPU Options
      market_info：ECS billing information, including the billing type and expiration time.
  --flavor_name
    optional    string    query    ECS flavor name.
  --id
    optional    string    query    ECS ID in the UUID format, which is exactly matched.
  --image_id
    optional    string    query    Image ID.
  --in_recycle_bin
    optional    boolean    query    Whether the ECS is in the recycle bin.
  --key_name
    optional    string    query    The name of the key pair used to authenticate the ECS.
  --launched_since
    optional    string    query    Filters ECSs that are started after the time specified by launched_since. The parameter is in ISO 8601 time format, for example, 2013-06-09T06:42:18Z.
  --limit
    optional    integer    query    Maximum number of VMs that can be queried.
    The default value is 10, and the maximum value is 100.
  --marker
    optional    string    query    The ID of the last server on a page is used as the pagination mark.
  --metadata
    optional    string    query    Metadata filtered by key=value format.
  --metadata-key
    optional    string    query    Metadata filtered by key.
  --name
    optional    string    query    ECS name, which is fuzzily matched.
  --not-tags
    optional    string    query    Queries ECSs whose tag does not contain the specified value.
  --spod_id
    optional    string    query    ID of the batch of ECSs provisioned by cabinet in the same resource pool.
  --status
    optional    string    query    ECS status.
    
    Value:
    ACTIVE, BUILD, ERROR, HARD_REBOOT, MIGRATING, REBOOT, RESIZE, REVERT_RESIZE, SHELVED, SHELVED_OFFLOADED, SHUTOFF, UNKNOWN, or VERIFY_RESIZE
    For details about ECS statuses, see [ECS Statuses](https://support.huaweicloud.com/en-us/api-ecs/ecs_08_0002.html).
  --tags
    optional    string    query    Queries ECSs whose tag contains the specified value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListCloudServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListCloudServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "availability_zone_eq": "value",
    "charging_mode": "value",
    "enterprise_project_id": "value",
    "expect-fields": [
      "value1"
    ],
    "flavor_name": "value",
    "id": "value",
    "image_id": "value",
    "in_recycle_bin": true,
    "key_name": "value",
    "launched_since": "value",
    "limit": 1,
    "marker": "value",
    "metadata": "value",
    "metadata-key": "value",
    "name": "value",
    "not-tags": "value",
    "spod_id": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListCloudServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].id
    string    Unique ID of the ECS.
  servers.[N].name
    string    ECS name.
  servers.[N].status
    string    ECS status.
  servers.[N].tenant_id
    string    ID of the tenant which the ECS belongs to, which specifies the same meaning as the project ID specified by project_id.
  servers.[N].user_id
    string    ID of the user which the ECS belongs to.
  servers.[N].market_info.charge_mode
    string    Billing mode.
  servers.[N].market_info.prepaid_info.expired_time
    string    -
  servers.[N].availability_zone
    string    Availability zone.
  servers.[N].vm_state
    string    ECS status.
  servers.[N].task_state
    string    ECS task status.
  servers.[N].power_state
    integer    ECS power status.
  servers.[N].created
    string    ECS creation time, which is in the format of 2020-05-22T07:48:53Z.
  servers.[N].updated
    string    ECS update time, which is in the format of 2020-05-22T07:48:53Z.
  servers.[N].in_recycle_bin
    boolean    Whether the ECS is in the recycle bin.
  servers.[N].spod_id
    string    ID of the batch of ECSs provisioned by cabinet in the same resource pool.
  servers.[N].launched_at
    string    ECS startup time, which is in the format of 2020-05-22T07:48:53.000000.
  servers.[N].description
    string    Description of the ECS.
  servers.[N].key_name
    string    The name of the key pair used to authenticate the ECS.
  servers.[N].locked
    boolean    Whether the ECS is locked.
    true: The ECS is locked.
    false: The ECS is not locked.
  servers.[N].root_device_name
    string    System disk device name of the ECS, for example, if the system disk device type is VDB, the device name is /dev/vda.
  servers.[N].tenancy
    string    Creates ECSs on a DeH or in a shared pool. Value: shared (default value) or dedicated.
    
    shared: ECSs are created in a shared pool.
    dedicated: ECSs are created on a DeH.
  servers.[N].dedicated_host_id
    string    DeH ID. This parameter is valid only when tenancy is dedicated. If this parameter is not specified, the system automatically allocates a DeH for the tenant to deploy ECSs.
  servers.[N].enterprise_project_id
    string    Queries the ECS that is associated with an enterprise project.
    To obtain the ECSs associated with all enterprise projects of the user, specify all_granted_eps.
  servers.[N].metadata.{*}
    string    ECS metadata.
  servers.[N].tags.[N]
    array<string>    ECS tag list.
  servers.[N].addresses.{*}.[N].addr
    string    IP address.
  servers.[N].addresses.{*}.[N].version
    integer    IP address type, which can be 4 (IPv4) or 6 (IPv6).
    
      4: The IP address type is IPv4.
      6: The IP address type is IPv6.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    ID of the port bound to the IP address.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC address. This is an extended attribute.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    IP address assignment mode. This is an extended attribute.
    
    fixed: a private IP address
    floating: a floating IP address
  servers.[N].addresses.{*}.[N].primary
    boolean    Indicates whether the network adapter is the active network adapter.
    true: indicates that the NIC is the primary NIC.
    false: secondary NIC.
  servers.[N].security_groups.[N].name
    string    Security group name
  servers.[N].security_groups.[N].id
    string    Security group id
  servers.[N].volumes_attached.[N].id
    string    EVS disk ID.
  servers.[N].volumes_attached.[N].delete_on_termination
    boolean    Specifies whether to delete additional disks when deleting the ECS.
    By default, the value is False.
  servers.[N].volumes_attached.[N].device
    string    Device name.
  servers.[N].volumes_attached.[N].bootIndex
    string    Sequence in which disks are attached to the ECS. 0 indicates that the disk is a boot disk.
  servers.[N].volumes_attached.[N].size
    integer    Size of the cloud disk (GB)
  servers.[N].image.id
    string    Image ID.
  servers.[N].flavor.id
    string    ECS type ID.
  servers.[N].flavor.name
    string    ECS flavor name.
  servers.[N].flavor.vcpus
    integer    Number of vCPUs defined by the ECS flavor.
  servers.[N].flavor.ram
    integer    Memory size (MiB) defined by the ECS flavor.
  servers.[N].flavor.disk
    integer    System disk size required by the ECS flavor. The value 0 indicates that there are no limitations on the system disk size.
  servers.[N].flavor.gpus.[N].name
    string    Specifies the name of the GPU device.
  servers.[N].flavor.gpus.[N].count
    integer    Specifies the number of the GPU device.
  servers.[N].flavor.gpus.[N].memory_mb
    integer    Specifies the memory size (MB) of the GPU device.
  servers.[N].flavor.asic_accelerators.[N].name
    string    Specifies the name of the ASIC device.
  servers.[N].flavor.asic_accelerators.[N].count
    integer    Specifies the number of the ASIC device.
  servers.[N].flavor.asic_accelerators.[N].memory_mb
    integer    Specifies the memory size (MB) of the ASIC device.
  servers.[N].fault.code
    integer    Error code.
  servers.[N].fault.created
    string    Time when the exception occurs.
  servers.[N].fault.message
    string    Exception description.
  servers.[N].fault.details
    string    Exception details.
  servers.[N].cpu_options.hw:cpu_threads
    integer    Specifies the number of CPU hyperthreads, which determines whether to enable CPU hyper-threading.
    
    Values: 1 and 2
    
    1: Disable hyper-threading.
    2: Enable hyper-threading.
    The value of this parameter is the hw:cpu_threads value in extra_specs of the flavor. Both hw:cpu_policy and hw:cpu_threads must exist in the target flavor and must be set to dedicated and 2, respectively.
  servers_links.[N].href
    string    Provides the corresponding shortcut link.
  servers_links.[N].rel
    string    Specifies the shortcut link marker name.
  request_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
