# ListBareMetalServers

This API is used to query BMSs by filters and display details about the BMSs.The information that can be queried includes the BMS billing mode and whether the BMS is frozen.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --detail
    optional    string    query    Specifies the level for details about BMS query results. A higher level indicates more details about BMS query results.Available levels include 1, 2, 3, 4. The default level is 4.
  --enterprise_project_id
    optional    string    query    project id
  --flavor
    optional    string    query    Specifies the ID of the BMS flavor.
  --limit
    optional    integer    query    Specifies the number of BMSs displayed on each page.The default value is 25 and maximum value is 1000.
  --name
    optional    string    query    Specifies the BMS name.
  --offset
    optional    integer    query    This API is a pagination query API. offset indicates the page number (the start page number is 1). The returned value contains the number of BMSs and details about the BMSs. If offset is specified: BMSs are displayed by pages based on the limit value. By default, the limit value is 1000. The BMSs and total number of BMSs on the offset page are displayed. The maximum number of BMSs is the value of limit. If the number of BMSs is less than the value of limit, the actual number of BMSs is displayed. If offset is not specified: If limit is specified: The BMSs and total number of BMSs are displayed. The maximum number of BMSs is the value of limit. If the number of BMSs is less than the value of limit, the actual number of BMSs is displayed. If limit is not specified: 25 BMSs are displayed on each page. Details about the BMSs on the first page are displayed. If the number of BMSs is less than 25, the actual number of BMSs is displayed.
  --reservation_id
    optional    string    query    Specifies the reserved ID, which can be used to query BMSs created in a batch.
  --status
    optional    string    query    Specifies the BMS status.Value range:ACTIVE, BUILD, ERROR, HARD_REBOOT, REBOOT, REBUILD, SHUTOFF
  --tags
    optional    string    query    Specifies the BMS tag:__type_baremetal
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BMS ListBareMetalServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS ListBareMetalServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "detail": "value",
    "enterprise_project_id": "value",
    "flavor": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "reservation_id": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BMS ListBareMetalServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].id
    string    Specifies the BMS ID in UUID format.
  servers.[N].user_id
    string    Specifies the ID of the user to which the BMS belongs. The value is in UUID format.
  servers.[N].name
    string    Specifies the BMS name.
  servers.[N].created
    string    Specifies the time when the BMS was created. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T03:30:52Z.
  servers.[N].updated
    string    Specifies the time when the BMS was updated. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T04:30:52Z.
  servers.[N].tenant_id
    string    Specifies the ID of the tenant owning the BMS. The value is in UUID format. This parameter specifies the same meaning as project_id.
  servers.[N].hostId
    string    Specifies the host ID of the BMS.
  servers.[N].addresses.{*}.[N].version
    string    Specifies the IP address version.4: indicates IPv4. 6: indicates IPv6.
  servers.[N].addresses.{*}.[N].addr
    string    Specifies the IP address.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    Specifies the IP address type.fixed: indicates the private IP address.floating: indicates the EIP.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address.
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    Specifies the port ID corresponding to the IP address.
  servers.[N].key_name
    string    Specifies the key pair that is used to authenticate the BMS.
  servers.[N].image.id
    string    Specifies the image ID in UUID format.
  servers.[N].flavor.id
    string    Specifies the flavor ID of the BMS.
  servers.[N].flavor.name
    string    Specifies the flavor name of the BMS.
  servers.[N].flavor.disk
    string    Specifies the system disk size in the BMS flavor. The value 0 indicates that the disk size is not limited.
  servers.[N].flavor.vcpus
    string    Specifies the number of CPU cores in the BMS flavor.
  servers.[N].flavor.ram
    string    Specifies the memory size (MB) in the BMS flavor.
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
  servers.[N].security_groups.[N].name
    string    Specifies the security group name.
  servers.[N].security_groups.[N].id
    string    Specifies the security group ID
  servers.[N].accessIPv4
    string    This is a reserved attribute.
  servers.[N].accessIPv6
    string    This is a reserved attribute.
  servers.[N].status
    string    Specifies the BMS status. Value range:ACTIVE: Running, Stopping, Deleting BUILD: Creating ERROR: Faulty HARD_REBOOT: Forcibly Restarting REBOOT: Restarting DELETED: Deleted SHUTOFF: Stopped, Starting, Deleting, Rebuilding, Reinstalling OS, OS Reinstallation Failed, Frozen
  servers.[N].progress
    integer    This is a reserved attribute.
  servers.[N].config_drive
    string    Specifies whether to configure the config drive partition for the BMS. The value can be True or an empty string.
  servers.[N].metadata.EcmResStatus
    string    The frozen state of BMS
  servers.[N].metadata.chargingMode
    string    Specifies the billing type of the BMS. 1: yearly/monthly billing mode (pre-paid)
  servers.[N].metadata.metering.order_id
    string    Specifies the order ID for a yearly/monthly BMS.
  servers.[N].metadata.metering.product_id
    string    Specifies the product ID for a yearly/monthly BMS.
  servers.[N].metadata.vpc_id
    string    Specifies the ID of the VPC where the BMS is located.
  servers.[N].metadata.metering.image_id
    string    Specifies the image ID of the BMS.
  servers.[N].metadata.metering.imagetype
    string    Specifies the image type. The following types are supported:Public image: The value is gold.Private image: The value is private.Shared image: The value is shared.
  servers.[N].metadata.baremetalPortIDList
    string    Specifies NICs of the BMS.
  servers.[N].metadata.metering.resourcespeccode
    string    Specifies the flavor code of the BMS in {Flavor ID}.{os_type} format, for example,physical.o2.medium.linux.
  servers.[N].metadata.metering.resourcetype
    string    Specifies the resource type of the BMS. The value is __type_baremetal.
  servers.[N].metadata.image_name
    string    Specifies the image name of the BMS.
  servers.[N].metadata.op_svc_userid
    string    Specifies the user ID. You can obtain the user ID from My Credential on the management console.
  servers.[N].metadata.os_type
    string    Specifies the OS type. The value can be Linux or Windows.
  servers.[N].metadata.__bms_support_evs
    string    Specifies whether the BMS supports EVS disks.
  servers.[N].metadata.os_bit
    string    Specifies the number of bits in the OS: 32 or 64.
  servers.[N].OS-EXT-STS:task_state
    string    Specifies the task status of the BMS. This is an extended attribute. Examples:rebooting: The BMS is being restarted. reboot_started: The BMS is normally restarted. reboot_started_hard: The BMS is forcibly restarted. powering-off: The BMS is being powered off. powering-on: The BMS is being powered on. rebuilding: The BMS is being rebuilt. scheduling: The BMS is being scheduled. deleting: The BMS is being deleted.
  servers.[N].OS-EXT-STS:vm_state
    string    Specifies the stable BMS status. This is an extended attribute. Examples:active: The BMS is running.shutoff: The BMS is stopped.reboot: The BMS is restarted.
  servers.[N].OS-EXT-SRV-ATTR:host
    string    Specifies the host name of the BMS. This is an extended attribute.
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    Specifies the BMS alias. This is an extended attribute.
  servers.[N].OS-EXT-STS:power_state
    integer    Specifies the power status of the BMS. This is an extended attribute. Examples:0: indicates NO STATE.1: indicates RUNNING.4: indicates SHUTDOWN.
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the name of the host on which the BMS is deployed.
  servers.[N].OS-EXT-AZ:availability_zone
    string    Specifies the AZ where the BMS is located.
  servers.[N].OS-DCF:diskConfig
    string    Specifies the disk configuration. This is an extended attribute. The value can be:MANUAL: The API uses the partitioning scheme in the image and the file system to create a BMS. If the target flavor has a large disk, the API does not partition the remaining disk space. AUTO: The API uses a single partition with the same size as the disk of the target flavor to create a BMS. The API automatically adjusts the file system to adapt to the entire partition.
  servers.[N].fault.message
    string    Specifies the fault information.
  servers.[N].fault.code
    integer    Specifies the fault code.
  servers.[N].fault.details
    string    Specifies the fault details.
  servers.[N].fault.created
    string    Specifies the time when the fault occurred. The time is in ISO 8601 format.
  servers.[N].OS-SRV-USG:launched_at
    string    Specifies the time when the BMS was started.The timestamp format is ISO 8601, for example, 2019-05-22T03:23:59.000000.
  servers.[N].OS-SRV-USG:terminated_at
    string    Specifies the time when the BMS was deleted.The timestamp format is ISO 8601, for example, 2019-05-22T04:23:59.000000.
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    Specifies the disk ID in UUID format.
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    Specifies whether to delete the disk when deleting the BMS.true: Yes false: No
  servers.[N].os-extended-volumes:volumes_attached.[N].bootIndex
    string    Specifies whether it is a boot disk. 0 specifies a boot disk, and -1 specifies a non-boot disk.
  servers.[N].os-extended-volumes:volumes_attached.[N].device
    string    Specifies the device name of the disk, for example, /dev/sdb.
  servers.[N].description
    string    Specifies BMS information.
  servers.[N].host_status
    string    Specifies the status of the host that accommodates the BMS.UP: The nova-compute status is normal.UNKNOWN: The nova-compute status is unknown.DOWN: the nova-compute status is abnormal.MAINTENANCE: The nova-compute is in the maintenance state.Empty string: The BMS does not have host information.
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    Specifies the hostname of the BMS.
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the reserved BMS IDs in the batch creation scenario.When BMSs are created in a batch, they have the same reservation_id.
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the BMS startup sequence in the batch creation scenario.
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image when the AMI image is used. In other scenarios, leave this parameter blank.
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image when the AMI image is used. In other scenarios, leave this parameter blank.
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the BMS system disk, for example, /dev/sda.
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    Specifies the user_data specified during BMS creation. The value is encoded using Base64 or an empty string.
  servers.[N].locked
    boolean    Specifies whether the BMS is locked.true: The BMS is locked.false: The BMS is not locked.
  servers.[N].tags.[N]
    array<string>    Specifies tags of the BMS.
  servers.[N].os:scheduler_hints.dec_baremetal.[N]
    array<string>    Specifies whether to create the BMS in a DeC. The value can be share or dedicate. Constraints:If this parameter is not specified, the default value is share. To create a BMS in a DeC, set this parameter to dedicate.
  servers.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project to which the BMS belongs.
  servers.[N].sys_tags.[N].key
    string    Specifies the tag key.It contains a maximum of 36 Unicode characters.It cannot be left blank.It cannot contain ASCII characters (0–31) or special characters. The tag key of a BMS must be unique.
  servers.[N].sys_tags.[N].value
    string    Specifies the tag value.A tag value contains a maximum of 43 Unicode characters and can be left blank.It cannot contain ASCII characters (0–31) or special characters.
  count
    integer    Specifies the number of BMSs that match the filters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "servers": [
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "kvmxen.dc1",
      "OS-EXT-SRV-ATTR:host": "bms.dc1",
      "OS-EXT-SRV-ATTR:hostname": "bms-test1",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova002@2",
      "OS-EXT-SRV-ATTR:instance_name": "instance-0014bdc2",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-qjad3fv0",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2018-09-06T09:30:36.000000",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "5849fdf1-9d79-4589-80c2-fe557990c417": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:3a:8d:f1",
            "OS-EXT-IPS:port_id": "c79d2813-94c9-4135-973e-cbf5d23e78e6",
            "OS-EXT-IPS:type": "fixed",
            "addr": "192.168.1.63",
            "version": "4"
          }
        ]
      },
      "config_drive": "",
      "created": "2018-09-06T09:29:27Z",
      "description": "bms-test1",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "9309",
        "gpus": [],
        "id": "physical.s1.medium.ondemand",
        "name": "physical.s1.medium.ondemand",
        "ram": "193047",
        "vcpus": "32"
      },
      "hostId": "cd243addb5d2c64e89218180b7a3ed95abe6882e81c337cc563137df",
      "host_status": "UP",
      "id": "b544be62-1b3b-4982-ad98-572b002ac23b",
      "key_name": "KeyPair-dec-jx",
      "locked": false,
      "metadata": {
        "baremetalPortIDList": "[c79d2813-94c9-4135-973e-cbf5d23e78e6]",
        "chargingMode": 0
      },
      "name": "bms-test1",
      "os:scheduler_hints": {},
      "progress": 0,
      "status": "ACTIVE",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": [
        "__type_baremetal"
      ],
      "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
      "updated": "2018-09-10T01:20:58Z",
      "user_id": "0c50494c5816425eb05c40b5e81ab65a"
    },
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "kvmxen.dc1",
      "OS-EXT-SRV-ATTR:host": "bms.dc1",
      "OS-EXT-SRV-ATTR:hostname": "bms-test2",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova002@2",
      "OS-EXT-SRV-ATTR:instance_name": "instance-0014581b",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-i5w3yc9a",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-STS:power_state": 4,
      "OS-EXT-STS:vm_state": "stopped",
      "OS-SRV-USG:launched_at": "2018-08-30T12:42:10.000000",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "5849fdf1-9d79-4589-80c2-fe557990c417": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:8f:38:2c",
            "OS-EXT-IPS:port_id": "460aa585-9f83-4719-9527-fc39ebaca9aa",
            "OS-EXT-IPS:type": "fixed",
            "addr": "192.168.1.50",
            "version": "4"
          }
        ]
      },
      "config_drive": "",
      "created": "2018-08-30T12:40:47Z",
      "description": "bms-test2",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "9309",
        "gpus": [],
        "id": "physical.s1.medium",
        "name": "physical.s1.medium",
        "ram": "193047",
        "vcpus": "32"
      },
      "hostId": "cd243addb5d2c64e89218180b7a3ed95abe6882e81c337cc563137df",
      "host_status": "UP",
      "id": "a1541cfc-8ac3-43e9-a70d-b8d4b395b256",
      "key_name": "KeyPair-hec-tzy",
      "locked": false,
      "metadata": {
        "baremetalPortIDList": "[460aa585-9f83-4719-9527-fc39ebaca9aa]",
        "chargingMode": 1,
        "metering.order_id": "CS18083020422CNV9",
        "metering.product_id": "00301-167001-0--0"
      },
      "name": "bms-test2",
      "os:scheduler_hints": {},
      "status": "SHUTOFF",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": [
        "__type_baremetal",
        "_sys_enterprise_project_id=9dd1131d-71fd-40fe-8f14-3fe6b6b5ef8b",
        "key1=value1",
        "three=3",
        "two=2"
      ],
      "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
      "updated": "2018-09-06T10:00:25Z",
      "user_id": "3fc5ab2b0c544979abcaafd86edd80e6"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
