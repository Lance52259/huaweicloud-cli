# ListFlavors

This API is used to query details about ECS flavors and extended flavor information.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    Specify an AZ. If this parameter is not left blank, flavors in the normal, obt, or promotion state are returned.
    
    See [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?ECS)
  --flavor_id
    optional    string    query    specifications
  --limit
    optional    integer    query    The query returns the number of cloud server specification lists on the current page. The default value is 1000
  --marker
    optional    string    query    Start querying from the next data of flavor_id specified by marker
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListFlavors --skeleton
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
    "flavor_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].id
    string    Specifies the ID of the ECS flavor.
  flavors.[N].name
    string    Specifies the name of the ECS flavor.
  flavors.[N].vcpus
    string    Specifies the number of vCPUs in the ECS flavor.
  flavors.[N].ram
    integer    Specifies the memory size (MB) in the ECS flavor.
  flavors.[N].disk
    string    Specifies the system disk size in the ECS flavor.
    
    This parameter has not been used. Its default value is 0.
  flavors.[N].swap
    string    Specifies the swap partition size required by the ECS flavor.
    
    This parameter has not been used. Its default value is "".
  flavors.[N].OS-FLV-EXT-DATA:ephemeral
    integer    Specifies the temporary disk size. This is an extended attribute.
    
    This parameter has not been used. Its default value is 0.
  flavors.[N].OS-FLV-DISABLED:disabled
    boolean    Specifies whether the ECS flavor has been disabled. This is an extended attribute.
    
    This parameter has not been used. Its default value is false.
  flavors.[N].rxtx_factor
    number    Specifies the ratio of the available network bandwidth to the network hardware bandwidth of the ECS.
    
    This parameter has not been used. Its default value is 1.0.
  flavors.[N].rxtx_quota
    string    Specifies the software constraints of the network bandwidth that can be used by the ECS.
    
    This parameter has not been used. Its default value is null.
  flavors.[N].rxtx_cap
    string    Specifies the hardware constraints of the network bandwidth that can be used by the ECS.
    This parameter has not been used. Its default value is null."
  flavors.[N].os-flavor-access:is_public
    boolean    Specifies whether a flavor is available to all tenants. This is an extended attribute.
    
    true: indicates that a flavor is available to all tenants.
    false: indicates that a flavor is available only to certain tenants.
    Default value: true
  flavors.[N].links.[N].href
    string    Provides the corresponding shortcut link.
  flavors.[N].links.[N].rel
    string    Specifies the shortcut link marker name.
  flavors.[N].links.[N].type
    string    Specifies the shortcut link type. This parameter has not been used. Its default value is null.
  flavors.[N].os_extra_specs.ecs:performancetype
    string    Specifies the ECS flavor type:
    
    normal: general computing
    cpuv1: computing I
    cpuv2: computing II
    computingv3: general computing-plus
    highmem: memory-optimized
    saphana: large-memory HANA ECS
    diskintensive: disk-intensive
  flavors.[N].os_extra_specs.hw:numa_nodes
    string    Specifies the number of physical CPUs of the host. The ECS flavor determines whether to return the parameter value.
  flavors.[N].os_extra_specs.resource_type
    string    Specifies the resource type. resource_type is used to differentiate between the types of the physical servers accommodating ECSs.
  flavors.[N].os_extra_specs.hpet_support
    string    Specifies whether to enable the high-precision clock on the ECS. true indicates to enable the function, and false indicates to disable the function. The ECS specifications determine whether to return the parameter value.
  flavors.[N].os_extra_specs.instance_vnic:type
    string    Specifies the NIC type. The value of this parameter is consistently enhanced, indicating that network enhancement ECSs are to be created.
  flavors.[N].os_extra_specs.instance_vnic:instance_bandwidth
    string    Specifies the maximum bandwidth in the unit of Mbit/s. The maximum value of this parameter is 10000.
  flavors.[N].os_extra_specs.instance_vnic:max_count
    string    Specifies the maximum number of NICs. The maximum value of this parameter is 4.
  flavors.[N].os_extra_specs.quota:local_disk
    string    The value of this parameter is in format of "{type}:{count}:{size}:{safeFormat}", where,
    
    type: indicates the disk type, which can only be HDD.
    count: indicates the number of local disks.
    For D1 ECSs, the value can be 3, 6, 12, or 24.
    For D2 ECSs, the value can be 2, 4, 8, 12, 16, or 24.
    For D3 ECSs, the value can be 2, 4, 8, 12, 16, 24, or 28.
    size: indicates the capacity of a single disk, in GB. Currently, only 1675 is supported. The actual disk size is 1800, and the available size after formatting is 1675.
    safeFormat: indicates whether the local disks of the ECS are securely formatted.
    For D1 ECSs, the value is FALSE.
    For D2 or D3 ECSs, the value is True.
    NOTE:
    This field is dedicated for disk-intensive ECSs.
  flavors.[N].os_extra_specs.quota:nvme_ssd
    string    The value of this parameter is in the format of {type}:{spec}:{num}:{size}:{safeFormat}:.
    
    type: indicates the capacity of a single NVME SSD disk attached to the ECS, which can only be 1.6 TB or 3.2 TB.
    spec: indicates the specification of the NVME SSD disk, which can be large or small.
    If the value is large, only I3 ECSs are supported.
    
    num: indicates the number of partitions on the disk.
    size: indicates the capacity, in the unit of GB, of the disk used by the guest user. If the spec value is large, the value of this parameter is the size of a single disk attached to the ECS. If the spec value is small, the value of this parameter is 1/4 or 1/2 of the specification.
    safeFormat: indicates whether the local disks of the ECS are securely formatted.
    If the value is True, only I3 ECSs are supported.
    
    NOTE:
    This field is dedicated for ultra-high I/O ECSs.
  flavors.[N].os_extra_specs.extra_spec:io:persistent_grant
    string    Specifies whether persistence is supported. The value of this parameter is true.
    
    This parameter indicates that the ECS is persistently authorized to access the storage.
    
    NOTE:
    This field is dedicated for disk-intensive D1 ECSs.
  flavors.[N].os_extra_specs.ecs:generation
    string    Specifies the generation of an ECS type.
    
    For example, 3 in s3 indicates the general-purpose third-generation ECSs. For details about flavors and generations, see ECS Specifications in Elastic Cloud Server User Guide.
  flavors.[N].os_extra_specs.ecs:virtualization_env_types
    string    Specifies a virtualization type.
    
    If the parameter value is FusionCompute, the ECS uses Xen virtualization.
    If the parameter value is CloudCompute, the ECS uses KVM virtualization.
    NOTE:
    This field is optional.
  flavors.[N].os_extra_specs.pci_passthrough:enable_gpu
    string    Indicates whether the GPU is passthrough.
    If the value is true, the GPU is passthrough.
  flavors.[N].os_extra_specs.cond:operation:status
    string    This parameter takes effect region-wide. If an AZ is not configured in the cond:operation:az parameter, the value of this parameter is used by default. If this parameter is not set or used, the meaning of normal applies. Options:
    
    normal: indicates normal commercial use of the flavor.
    abandon: indicates that the flavor has been canceled (not displayed).
    sellout: indicates that the flavor has been sold out.
    obt: indicates that the flavor is under open beta testing (OBT).
    obt_sellout: indicates that the OBT resources are sold out.
    promotion: indicates the recommended flavor (commercial use, which is similar to normal).
  flavors.[N].os_extra_specs.cond:operation:az
    string    This parameter takes effect AZ-wide. If an AZ is not configured in this parameter, the value of the cond:operation:status parameter is used by default. This parameter is in the format of "az(xx)". The value in parentheses is the flavor status in an AZ. If the parentheses are left blank, the configuration is invalid. The cond:operation:az options are the same as the cond:operation:status options.
    
    For example, a flavor is for commercial use in AZs 0 and 3, sold out in AZ 1, for OBT in AZ 2, and is canceled in other AZs. Then, set parameters as follows:
    
    cond:operation:status: abandon
    cond:operation:az: az0(normal), az1(sellout), az2(obt), az3(normal)
    NOTE:
    Configure this parameter if the flavor status in an AZ is different from the cond:operation:status value.
  flavors.[N].os_extra_specs.quota:max_rate
    string    Specifies the maximum bandwidth.
    
    Unit: Mbit/s. If a bandwidth is in the unit of Gbit/s, it must be divided by 1000.
  flavors.[N].os_extra_specs.quota:min_rate
    string    Specified the assured bandwidth.
    
    Unit: Mbit/s. If a bandwidth is in the unit of Gbit/s, it must be divided by 1000.
  flavors.[N].os_extra_specs.quota:max_pps
    string    Specifies the maximum intranet PPS.
    
    Unit: number. If a value is in the unit of 10000, it must be divided by 10000.
  flavors.[N].os_extra_specs.cond:operation:charge
    string    Specifies a billing type.
    
    Both billing types are supported if this parameter is not set.
    Yearly/Monthly
    Pay-per-use
  flavors.[N].os_extra_specs.cond:operation:charge:stop
    string    Specifies whether fees are billed for a stopped ECS.
    
    No fees by default
    charge
    free
  flavors.[N].os_extra_specs.cond:spot:operation:az
    string    Specifies the AZ for the flavors in spot pricing billing mode.
  flavors.[N].os_extra_specs.cond:operation:roles
    string    Specifies the allowed roles.
    
    Matched user tag (roles op_gatexxx), which is available to all users if this parameter is not set
  flavors.[N].os_extra_specs.cond:spot:operation:status
    string    Specifies the status of a flavor in spot pricing billing mode.
    
    Equivalent to abandon if this parameter is not set.
    normal: indicates commercial use of the flavor.
    abandon: indicates that the flavor has been terminated.
    sellout: indicates that the flavor has been sold out.
    obt: indicates that the flavor is at OBT phase (not supported currently).
    private: indicates that the flavor is private, which is available only to specified users (not supported currently).
    test: indicates that the flavor is at free trial phase (not supported currently).
    promotion: indicates that the flavor is recommended.
  flavors.[N].os_extra_specs.cond:network
    string    Specifies network constraints.
    
    Network features are supported. If this parameter is not set, the default configuration on the console is used.
  flavors.[N].os_extra_specs.cond:storage
    string    Specifies storage constraints.
    
    Disk features are supported. If this parameter is not set, the default configuration on the console is used.
    scsi: indicates that SCSI is supported.
    localdisk: indicates that local disks are supported.
    ib: indicates that IB is supported.
  flavors.[N].os_extra_specs.cond:storage:type
    string    Specifies storage constraints.
    
    Disk features are supported.If this parameter is not set, the default configuration on the console is used.
  flavors.[N].os_extra_specs.cond:compute:live_resizable
    string    Specifies computing constraints.
    
    If the value of this parameter is true, online capacity expansion is supported.
    If this parameter does not exist or its value is set to false, online capacity expansion is not supported.
  flavors.[N].os_extra_specs.cond:compute
    string    Specifies computing constraints.
    
    autorecovery: indicates that automatic recovery is supported.
    If this parameter does not exist, automatic recovery is not supported.
  flavors.[N].os_extra_specs.info:gpu:name
    string    Specifies the number and names of GPUs.
  flavors.[N].os_extra_specs.info:cpu:name
    string    Specifies the CPU name.
  flavors.[N].os_extra_specs.quota:gpu
    string    Specifies the GPU name.
  flavors.[N].os_extra_specs.quota:vif_max_num
    string    Maximum number of supported elastic NICs
  flavors.[N].os_extra_specs.quota:sub_network_interface_max_num
    string    Maximum number of auxiliary elastic NICs
  flavors.[N].os_extra_specs.ecs:instance_architecture
    string    Specifies the CPU architecture corresponding to the flavor. This parameter is returned only for Kunpeng ECSs.
    
    The value arm64 indicates that the CPU architecture is Kunpeng.
  flavors.[N].os_extra_specs.network_interface:traffic_mirroring_supported
    string    Whether the Specification Supports Traffic Mirroring
  flavors.[N].os_extra_specs.security:enclave_supported
    string    Specifies whether the flavor supports QingTian Enclave.
  flavors.[N].os_extra_specs.info:gpus
    string    Specifies the GPU information of the flavor.
    
    name: GPU name
    memory_mb: GPU memory size
    count: number of GPUs
    alias_prefix: internal alias of the GPU
  flavors.[N].os_extra_specs.info:asic_accelerators
    string    Specifies the accelerator information of the specification.
    
    name: accelerator name
    memory_mb: memory size of the accelerator
    count: number of accelerator graphics cards
    alias_prefix: internal alias of the accelerator graphics card
  flavors.[N].os_extra_specs.info:features
    string    Specifications
  flavors.[N].os_extra_specs.hw:cpu_policy
    string    Specifies the CPU resource binding policy of the flavor. The ECS specifications determine whether to return the parameter value.
    
    dedicated: The value dedicated indicates that CPU resources are exclusively bound.
  flavors.[N].os_extra_specs.hw:cpu_threads
    string    Specifies the CPU hyper-threads (threads per core) of the flavor. The ECS specifications determine whether to return the parameter value.
    
    1: one thread per core, hyper-threading disabled.
    2: two threads per core, hyper-threading enabled.
  flavors.[N].attachableQuantity.free_scsi
    integer    Specifies the number of SCSI disks that can be attached.
  flavors.[N].attachableQuantity.free_blk
    integer    Specifies the number of VBD disks that can be attached.
  flavors.[N].attachableQuantity.free_disk
    integer    Specifies the number of disks that can be attached.
  flavors.[N].attachableQuantity.free_nic
    integer    Specifies the number of NICs that can be attached.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "attachableQuantity": {
        "free_blk": 12,
        "free_disk": 20,
        "free_nic": 4,
        "free_scsi": 20
      },
      "disk": "0",
      "id": "ai1.2xlarge.4",
      "links": [
        {
          "href": "https://compute-ext.region.eu-de.otc-tsi.de/v1.0/86a5a7d7a14c4cd19fec1acaa6666173/flavors/ai1.2xlarge.4",
          "rel": "self",
          "type": null
        },
        {
          "href": "https://compute-ext.region.eu-de.otc-tsi.de/86a5a7d7a14c4cd19fec1acaa6666173/flavors/ai1.2xlarge.4",
          "rel": "bookmark",
          "type": null
        }
      ],
      "name": "ai1.2xlarge.4",
      "os-flavor-access:is_public": true,
      "os_extra_specs": {
        "cond:image": "__support_kvm_ascend_310=true",
        "ecs:performancetype": "ascend",
        "ecs:virtualization_env_types": "CloudCompute",
        "hw:cpu_cores": "4",
        "hw:cpu_policy": "dedicated",
        "hw:cpu_sockets": "1",
        "hw:cpu_thread_policy": "require",
        "hw:cpu_threads": "2",
        "hw:mem_page_size": "1048576",
        "hw:numa_nodes": "1",
        "info:ascend:name": "4 * HUAWEI Ascend 310/4* 8G",
        "pci_passthrough:alias": "huawei-atlas600:4",
        "quota:conn_limit_total": "1000000",
        "quota:gpu": "huawei-atlas600",
        "quota:max_pps": "500000",
        "quota:max_rate": "10000",
        "quota:min_rate": "4000",
        "quota:physics_max_rate": "33000",
        "quota:vif_max_num": "4",
        "quota:vif_multiqueue_num": "4",
        "resource_type": "AI1-ASCEND-310"
      },
      "ram": 32768,
      "rxtx_cap": null,
      "rxtx_factor": 1,
      "rxtx_quota": null,
      "swap": "",
      "vcpus": "8"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
