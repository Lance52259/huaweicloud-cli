# ChangeBaremetalServerName

Changing the BMS Name

- Service: BMS (BMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/baremetalservers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
  --server.name
    required    string    body    Specifies the new BMS name.
```

## Examples

```bash
hcloud BMS ChangeBaremetalServerName --cli-profile=profileName --project_id=value --server_id=value --server.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server.name
    string    Specifies the BMS name.
  server.id
    string    Specifies the BMS ID in UUID format.
  server.status
    string    Specifies the BMS status.Value range:ACTIVE: Running, Stopping, Deleting BUILD: Creating ERROR: Faulty HARD_REBOOT: Forcibly Restarting REBOOT: Restarting SHUTOFF: Stopped, Starting, Deleting, Rebuilding, Reinstalling OS, OS Reinstallation Failed, Frozen
  server.created
    string    Specifies the time when the BMS was created. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T03:30:52Z.
  server.updated
    string    Specifies the time when the BMS was updated.The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T04:30:52Z.
  server.flavor.id
    string    Specifies the flavor ID of the BMS.
  server.flavor.links.[N].rel
    string    Specifies the shortcut link marker name.
  server.flavor.links.[N].href
    string    Specifies the corresponding shortcut link.
  server.image.id
    string    Specifies the image ID in UUID format.
  server.image.links.[N].rel
    string    Specifies the shortcut link marker name.
  server.image.links.[N].href
    string    Specifies the corresponding shortcut link.
  server.tenant_id
    string    Specifies the ID of the tenant owning the BMS. The value is in UUID format.This parameter specifies the same meaning as project_id.
  server.key_name
    string    Specifies the key pair that is used to authenticate the BMS.
  server.user_id
    string    Specifies the ID of the user to which the BMS belongs. The value is in UUID format.
  server.metadata.key
    string    Specifies a key-value pair.key:It contains a maximum of 255 Unicode characters which can be letters, digits, hyphens (-), underscores (_), colons (:), and periods (.). key cannot be left blank. value: It contains a maximum of 255 Unicode characters.
  server.hostId
    string    Specifies the host ID of the BMS.
  server.addresses.vpc_id.[N].version
    integer    Specifies the IP address version.4:indicates IPv4. 6:indicates IPv6.
  server.addresses.vpc_id.[N].addr
    string    Specifies the IP address.
  server.addresses.vpc_id.[N].OS-EXT-IPS:type
    string    Specifies the IP address type.fixed:indicates the private IP address.floating:indicates the EIP.
  server.addresses.vpc_id.[N].OS-EXT-IPS-MAC:mac_addr
    string    Specifies the MAC address.
  server.addresses.vpc_id.[N].OS-EXT-IPS:port_id
    string    Specifies the port ID corresponding to the IP address.
  server.security_groups.[N].name
    string    Specifies the security group name.
  server.links.[N].rel
    string    Specifies the shortcut link marker name.
  server.links.[N].href
    string    Specifies the corresponding shortcut link.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration. This is an extended attribute. The value can be:MANUAL: The API uses the partitioning scheme in the image and the file system to create a BMS. If the target flavor has a large disk, the API does not partition the remaining disk space.AUTO: The API uses a single partition with the same size as the disk of the target flavor to create a BMS. The API automatically adjusts the file system to adapt to the entire partition.
  server.OS-EXT-AZ:availability_zone
    string    Specifies the AZ where the BMS is located.
  server.OS-EXT-SRV-ATTR:host
    string    Specifies the host name of the BMS. This is an extended attribute.
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    Specifies the name of the host on which the BMS is deployed.
  server.OS-EXT-SRV-ATTR:instance_name
    string    Specifies the BMS alias. This is an extended attribute.
  server.OS-EXT-STS:power_state
    integer    Specifies the power status of the BMS. This is an extended attribute. Examples:0:indicates NO STATE.1:indicates RUNNING.4:indicates SHUTDOWN.
  server.OS-EXT-STS:task_state
    string    Specifies the task status of the BMS. This is an extended attribute. Examples:rebooting: The BMS is being restarted.reboot_started: The BMS is normally restarted.reboot_started_hard: The BMS is forcibly restarted.powering-off: The BMS is being powered off.powering-on: The BMS is being powered on.rebuilding: The BMS is being rebuilt.scheduling: The BMS is being scheduled.deleting: The BMS is being deleted.
  server.OS-EXT-STS:vm_state
    string    Specifies the stable BMS status. This is an extended attribute. Examples:active:The BMS is running.shutoff:The BMS is stopped.reboot:The BMS is restarted.
  server.OS-SRV-USG:launched_at
    string    Specifies the time when the BMS was started.The timestamp format is ISO 8601, for example, 2019-05-22T03:23:59.000000.
  server.OS-SRV-USG:terminated_at
    string    Specifies the time when the BMS was deleted.The timestamp format is ISO 8601, for example, 2019-05-22T04:23:59.000000.
  server.os-extended-volumes:volumes_attached.[N].id
    string    Specifies the disk ID in UUID format.
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    boolean    Specifies whether to delete the disk when deleting the BMS. true:Yes false:No
  server.accessIPv4
    string    This is a reserved attribute.
  server.accessIPv6
    string    This is a reserved attribute.
  server.fault.message
    string    Specifies the fault information.
  server.fault.code
    integer    Specifies the fault code.
  server.fault.details
    string    Specifies the fault details.
  server.fault.created
    string    Specifies the time when the fault occurred. The time is in ISO 8601 format.
  server.config_drive
    string    Specifies whether to configure the config drive partition for the BMS.The value can be True or an empty string.
  server.progress
    integer    This is a reserved attribute.
  server.description
    string    Specifies BMS information.
  server.host_status
    string    Specifies the status of the host that accommodates the BMS. UP: The nova-compute status is normal.UNKNOWN: The nova-compute status is unknown.DOWN: the nova-compute status is abnormal.MAINTENANCE: The nova-compute is in the maintenance state.Empty string: The BMS does not have host information.
  server.OS-EXT-SRV-ATTR:hostname
    string    Specifies the hostname of the BMS.
  server.OS-EXT-SRV-ATTR:reservation_id
    string    Specifies the reserved BMS IDs in the batch creation scenario.When BMSs are created in a batch, they have the same reservation_id.
  server.OS-EXT-SRV-ATTR:launch_index
    integer    Specifies the BMS startup sequence in the batch creation scenario.
  server.OS-EXT-SRV-ATTR:kernel_id
    string    Specifies the UUID of the kernel image when the AMI image is used. In other scenarios, leave this parameter blank.
  server.OS-EXT-SRV-ATTR:ramdisk_id
    string    Specifies the UUID of the Ramdisk image when the AMI image is used. In other scenarios, leave this parameter blank.
  server.OS-EXT-SRV-ATTR:root_device_name
    string    Specifies the device name of the BMS system disk, for example, /dev/sda.
  server.OS-EXT-SRV-ATTR:user_data
    string    Specifies the user_data specified during BMS creation. The value is encoded using Base64 or an empty string.
  server.locked
    boolean    Specifies whether the BMS is locked.true:The BMS is locked.false:The BMS is not locked.
  server.tags.[N]
    array<string>    Specifies tags of the BMS.
  server.sys_tags.[N].key
    string    Specifies the tag key.It contains a maximum of 36 Unicode characters.It cannot be left blank.It cannot contain ASCII characters (0–31) or special characters. The tag key of a BMS must be unique.
  server.sys_tags.[N].value
    string    Specifies the tag value.A tag value contains a maximum of 43 Unicode characters and can be left blank.It cannot contain ASCII characters (0–31) or special characters.
  server.enterprise_project_id
    string    Specifies the ID of the enterprise project to which the BMS belongs.
  server.os:scheduler_hints.group.[N]
    array<string>    Specifies the BMS group ID in UUID format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "OS-DCF:diskConfig": "MANUAL",
  "OS-EXT-AZ:availability_zone": "az-dc-1",
  "OS-EXT-SRV-ATTR:host": "bms.az-dc-1",
  "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova004@2",
  "OS-EXT-SRV-ATTR:instance_name": "instance-0000ebd3",
  "OS-EXT-STS:power_state": 1,
  "OS-EXT-STS:task_state": null,
  "OS-EXT-STS:vm_state": "active",
  "OS-SRV-USG:launched_at": "2017-05-25T03:40:25.066078",
  "OS-SRV-USG:terminated_at": null,
  "accessIPv4": "",
  "accessIPv6": "",
  "addresses": {
    "08a7715f-7de6-4ff9-a343-95ba4209f24a": [
      {
        "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:0e:c4:77",
        "OS-EXT-IPS:type": "fixed",
        "addr": "192.168.0.107",
        "version": "4"
      }
    ]
  },
  "config_drive": "",
  "created": "2017-05-24T06:14:05Z",
  "flavor": {
    "id": "physical.83.medium",
    "links": [
      {
        "href": "https://bms.az0.dc1.domainname.com/c685484a8cc2416b97260938705deb65/flavors/physical.83.medium",
        "rel": "bookmark"
      }
    ]
  },
  "hostId": "e9c3ee0fcc58ab6085cf30df70b5544eab958858fb50d925f023e53e",
  "id": "95bf2490-5428-432c-ad9b-5e3406f869dd",
  "image": {
    "id": "1a6635d8-afea-4f2b-abb6-27a202bad319",
    "links": [
      {
        "href": "https://bms.az0.dc1.domainname.com/c685484a8cc2416b97260938705deb65/images/1a6635d8-afea-4f2b-abb6-27a202bad319",
        "rel": "bookmark"
      }
    ]
  },
  "key_name": "KeyPair-JX",
  "links": [
    {
      "href": "https://bms.az0.dc1.domainname.com/v2.1/c685484a8cc2416b97260938705deb65/servers/95bf2490-5428-432c-ad9b-5e3406f869dd",
      "rel": "self"
    },
    {
      "href": "https://bms.az0.dc1.domainname.com/c685484a8cc2416b97260938705deb65/servers/95bf2490-5428-432c-ad9b-5e3406f869dd",
      "rel": "bookmark"
    }
  ],
  "metadata": {
    "op_svc_userid": "1311c433dd9b408886f57d695c229cbe"
  },
  "name": "bms-83",
  "os-extended-volumes:volumes_attached": [
    {
      "id": "dfa375b5-9856-44ad-a937-a4802b6434c3"
    },
    {
      "id": "bb9f1b27-843b-4561-b62e-ca18eeaec417"
    },
    {
      "id": "86e801c3-acc6-465d-890c-d43ba493f553"
    },
    {
      "id": "0994d3ac-3c6a-495c-a439-c597a4f08fa6"
    }
  ],
  "progress": 0,
  "security_groups": [
    {
      "name": "0011b620-4982-42e4-ad12-47c95ca495c4"
    }
  ],
  "status": "ACTIVE",
  "tenant_id": "c685484a8cc2416b97260938705deb65",
  "updated": "2017-05-25T03:40:25Z",
  "user_id": "1311c433dd9b408886f57d695c229cbe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
