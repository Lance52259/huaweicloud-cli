# ListProtectable

This API is used to query the list of resources that can be protected.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/protectables/{{protectable_type}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --protectable_type
    required    string    path    Object type
  --id
    optional    string    query    Filters by resource ID.
  --limit
    optional    integer    query    Number of records displayed per page. A maximum of 50 records can be displayed on each page.
  --marker
    optional    string    query    ID of the last record displayed on the previous page
  --name
    optional    string    query    Filters by resource name.
  --offset
    optional    integer    query    Offset value
  --server_id
    optional    string    query    Filters all disks that belong to the server based on the server ID. This parameter is mandatory only for users who have enabled enterprise multi-project.
  --status
    optional    string    query    Resource status, such as **available** and **error**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ListProtectable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ListProtectable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "protectable_type": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "server_id": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ListProtectable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].children.[N]
    array<object>    Child resource
  instances.[N].detail
    object    Resource details
  instances.[N].id
    string    id
  instances.[N].name
    string    Resource name
  instances.[N].protectable.code
    string    Error code returned indicating backup is not supported
  instances.[N].protectable.reason
    string    Reason why backup is not supported
  instances.[N].protectable.result
    boolean    Whether backup is supported
  instances.[N].protectable.vault.billing.allocated
    integer    Allocated capacity, in MB.
  instances.[N].protectable.vault.billing.charging_mode
    string    Creation mode
  instances.[N].protectable.vault.billing.cloud_type
    string    [Cloud type, which can be **public** or **hybrid**](tag: hws, hws_hk, ctc)
     [Cloud platform](tag: fcs_vm, cmcc)
     [Cloud type, which is **public**](tag:dt,ocb,tlf,sbc,g42,tm,hk-g42)
  instances.[N].protectable.vault.billing.consistent_level
    string    [Backup specifications, which can be **crash_consistent** (crash consistent backup) or **app_consistent** (application consistency backup)](tag:hws,hws_hk,fcs_vm,ctc,g42,hk-g42)
     [Backup specifications. The value is **crash_consistent** by default (crash consistent backup).](tag:dt,ocb,tlf,sbc,tm)
  instances.[N].protectable.vault.billing.object_type
    string    [Object type, which can be **server**, **disk**, **turbo**, **workspace**, **vmware**, **rds**, or **file**](tag:hws,hws_hk)
    [Object type, which can be **server**, **disk**, **turbo** or **workspace**](tag:dt,ctc,fcs_vm,ocb,g42,hk-g42,sbc,tm)
    
    [Object type, which can be **server** or **disk**](tag:tlf)
  instances.[N].protectable.vault.billing.order_id
    string    Order ID
  instances.[N].protectable.vault.billing.product_id
    string    Product ID
  instances.[N].protectable.vault.billing.protect_type
    string    [Protection type, which can be **backup** or **replication**](tag:hws,hws_hk,ocb,ctc)
     [Protection type, which is **backup**](tag:tlf,tm,cmcc,fcs_vm,g42,dt,hk-g42,sbc)
  instances.[N].protectable.vault.billing.size
    integer    Capacity, in GB
  instances.[N].protectable.vault.billing.spec_code
    string    Specification code, which can be **vault.backup.server.normal** (server vault), **vault.backup.volume.normal** (disk vault), or **vault.backup.turbo.normal** (file system vault)
  instances.[N].protectable.vault.billing.status
    string    Vault status
  instances.[N].protectable.vault.billing.storage_unit
    string    Name of the bucket for the vault
  instances.[N].protectable.vault.billing.used
    integer    Used capacity, in MB.
  instances.[N].protectable.vault.billing.frozen_scene
    string    Scenario when an account is frozen
  instances.[N].protectable.vault.billing.is_multi_az
    boolean    Multi-AZ attribute of a vault
  instances.[N].protectable.vault.description
    string    User-defined vault description
  instances.[N].protectable.vault.id
    string    Vault ID
  instances.[N].protectable.vault.name
    string    Vault name
  instances.[N].protectable.vault.project_id
    string    Project ID
  instances.[N].protectable.vault.provider_id
    string    ID of the vault resource type
  instances.[N].protectable.vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    OS type
  instances.[N].protectable.vault.resources.[N].id
    string    ID of the resource to be backed up
  instances.[N].protectable.vault.resources.[N].name
    string    Name of the resource to be backed up
  instances.[N].protectable.vault.resources.[N].protect_status
    string    Protection status
  instances.[N].protectable.vault.resources.[N].size
    integer    Allocated capacity for the associated resources, in GB
  instances.[N].protectable.vault.resources.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,g42,hk-g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  instances.[N].protectable.vault.resources.[N].backup_size
    integer    Backup size
  instances.[N].protectable.vault.resources.[N].backup_count
    integer    Number of backups
  instances.[N].protectable.vault.tags.[N].key
    string    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     Spaces before and after a key will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  instances.[N].protectable.vault.tags.[N].value
    string    Value
     It is mandatory when a tag is added and optional when a tag is deleted.
     It consists of up to 43 characters.
     It can be an empty string.
     Spaces before and after a value will be deprecated.
     It cannot contain ASCII (0-31) or the following characters: =*<>\,|/
     [It can contain only Chinese characters, letters, digits, hyphens, underscores, and periods.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  instances.[N].protectable.vault.enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
  instances.[N].protectable.vault.auto_bind
    boolean    Indicates whether automatic association is enabled. Its default value is **false** (not enabled).
  instances.[N].protectable.vault.bind_rules.tags.[N].key
    string    The key cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\\,|/
    [The key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  instances.[N].protectable.vault.bind_rules.tags.[N].value
    string    The value cannot contain non-printable ASCII characters (0–31) and the following characters: =*<>\,|/
    
    [The value can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc)
    [The value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt)
  instances.[N].protectable.vault.user_id
    string    User ID
  instances.[N].protectable.vault.created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  instances.[N].protectable.vault.auto_expand
    boolean    [Whether to enable auto capacity expansion for the vault. Only pay-per-use vaults support this function.](tag:hws,hws_hk)
     [Whether to enable auto capacity expansion for the vault.](tag:dt,ocb,tlf,sbc,fcs_vm,ctc,g42,tm,cmcc,tm)
  instances.[N].protectable.vault.smn_notify
    boolean    Exception notification function
  instances.[N].protectable.vault.threshold
    integer    Vault capacity threshold. If the vault capacity usage exceeds this threshold, an exception notification is sent.
  instances.[N].protectable.vault.sys_lock_source_service
    string    Identifies the SMB service.
  instances.[N].protectable.vault.locked
    boolean    Whether the vault is locked. A locked vault cannot be unlocked.
  instances.[N].protectable.vault.availability_zone
    string    Availability zone of the vault. The value can contain a maximum of 32 characters.
  instances.[N].protectable.vault.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  instances.[N].protectable.vault.resources.[N].extra_info.include_volumes.[N].os_version
    string    OS type
  instances.[N].protectable.vault.resources.[N].id
    string    ID of the resource to be backed up
  instances.[N].protectable.vault.resources.[N].name
    string    Name of the resource to be backed up
  instances.[N].protectable.vault.resources.[N].protect_status
    string    Protection status
  instances.[N].protectable.vault.resources.[N].size
    integer    Allocated capacity for the associated resources, in GB
  instances.[N].protectable.vault.resources.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,g42,hk-g42,sbc)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  instances.[N].protectable.vault.resources.[N].backup_size
    integer    Backup size
  instances.[N].protectable.vault.resources.[N].backup_count
    integer    Number of backups
  instances.[N].protectable.vault.updated_at
    string    Update time, for example, **2020-02-05T10:38:34.209782**
  instances.[N].protectable.vault.version
    string    Version
  instances.[N].protectable.vault.sys_lock_source_service
    string    Identifies the SMB service.
  instances.[N].protectable.vault.locked
    boolean    Whether the vault is locked. A locked vault cannot be unlocked.
  instances.[N].protectable.message
    string    Reason why the resource cannot be backed up. This field is returned only if the resource protectability check fails.
  instances.[N].size
    integer    Size of the resource, in GB
  instances.[N].status
    string    Resource status
  instances.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,hk-g42,g42)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,sbc,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "children": [
        {
          "children": [],
          "detail": {
            "attachments": [
              {
                "attached_at": "2019-05-08T06:55:26.563986",
                "attachment_id": "e16631fa-0522-4ac8-8f78-19db435caf68",
                "device": "/dev/vda",
                "host_name": null,
                "id": "13eb535f-8635-4faf-9f08-584d21e78f0a",
                "server_id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
                "volume_id": "13eb535f-8635-4faf-9f08-584d21e78f0a"
              }
            ],
            "availability_zone": "cn-cmcc1a-01",
            "bootable": "true",
            "consistencygroup_id": null,
            "created_at": "2019-05-08T06:54:58.477749",
            "description": null,
            "encrypted": false,
            "id": "13eb535f-8635-4faf-9f08-584d21e78f0a",
            "links": [
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/v2/3aec9116a6a5487ca14987121d2818fe/volumes/13eb535f-8635-4faf-9f08-584d21e78f0a",
                "rel": "self"
              },
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/3aec9116a6a5487ca14987121d2818fe/volumes/13eb535f-8635-4faf-9f08-584d21e78f0a",
                "rel": "bookmark"
              }
            ],
            "metadata": {
              "attached_mode": "rw",
              "policy": "2ecbcffd-08ba-43f7-bf8d-95daba753464",
              "readonly": "False"
            },
            "multiattach": false,
            "name": "no_delete_for_cbr_interface-volume-0000",
            "os-vol-host-attr:host": "cn-cmcc1a-03.cn-cmcc1#kvm_fusionstorage",
            "os-vol-mig-status-attr:migstat": null,
            "os-vol-mig-status-attr:name_id": null,
            "os-vol-tenant-attr:tenant_id": "3aec9116a6a5487ca14987121d2818fe",
            "replication_status": "disabled",
            "shareable": false,
            "size": 40,
            "snapshot_id": null,
            "source_volid": null,
            "status": "in-use",
            "updated_at": "2019-05-08T08:33:07.855484",
            "user_id": "3204777a731c4ebea330350c04f41b92",
            "volume_image_metadata": {
              "__account_code": "",
              "__backup_id": "",
              "__data_origin": "file,jingxiang:CentOS-7.2-64bit.zvhd2",
              "__description": "",
              "__image_location": "172.100.45.130:443:pcsimsf8bd00bf6c304d2e8cf4e2beb0aed702:703eb90a-a65f-4c72-b4c1-f070a55d068b",
              "__image_size": "3295645696",
              "__image_source_type": "uds",
              "__imagetype": "gold",
              "__isregistered": "true",
              "__originalimagename": "703eb90a-a65f-4c72-b4c1-f070a55d068b",
              "__os_bit": "64",
              "__os_type": "Linux",
              "__os_version": "CentOS 7.2 64bit",
              "__platform": "CentOS",
              "__productcode": "",
              "__quick_start": "true",
              "__root_origin": "file",
              "__support_diskintensive": "true",
              "__support_kvm": "true",
              "__support_xen": "true",
              "checksum": "99914b932bd37a50b983c5e7c90ae93b",
              "container_format": "bare",
              "disk_format": "vhd",
              "image_id": "703eb90a-a65f-4c72-b4c1-f070a55d068b",
              "image_name": "CentOS7.2-cloudinit",
              "min_disk": "40",
              "min_ram": "0",
              "size": "2",
              "virtual_env_type": "FusionCompute"
            },
            "volume_type": "SATA"
          },
          "id": "13eb535f-8635-4faf-9f08-584d21e78f0a",
          "name": "no_delete_for_cbr_interface-volume-0000",
          "size": 40,
          "status": "in-use",
          "type": "OS::Cinder::Volume"
        },
        {
          "children": [],
          "detail": {
            "attachments": [
              {
                "attached_at": "2019-05-08T06:56:25.891730",
                "attachment_id": "3b32cb75-bd96-493b-8fb2-13f063c876d5",
                "device": "/dev/vdb",
                "host_name": null,
                "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
                "server_id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
                "volume_id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99"
              }
            ],
            "availability_zone": "cn-cmcc1a-01",
            "bootable": "false",
            "consistencygroup_id": null,
            "created_at": "2019-03-26T09:30:46.783578",
            "description": null,
            "encrypted": false,
            "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
            "links": [
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/v2/3aec9116a6a5487ca14987121d2818fe/volumes/8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
                "rel": "self"
              },
              {
                "href": "https://volume.region.cn-cmcc1.internal.cmclouds.com/3aec9116a6a5487ca14987121d2818fe/volumes/8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
                "rel": "bookmark"
              }
            ],
            "metadata": {
              "attached_mode": "rw",
              "hw:passthrough": "false",
              "policy": "cf3274fc-d23e-4c12-8be7-1e41b3c2faea",
              "readonly": "False"
            },
            "multiattach": false,
            "name": "volume-f926-0001",
            "os-vol-host-attr:host": "cn-cmcc1a-01.cn-cmcc1#FusionStorage",
            "os-vol-mig-status-attr:migstat": null,
            "os-vol-mig-status-attr:name_id": null,
            "os-vol-tenant-attr:tenant_id": "3aec9116a6a5487ca14987121d2818fe",
            "replication_status": "disabled",
            "shareable": false,
            "size": 10,
            "snapshot_id": null,
            "source_volid": null,
            "status": "in-use",
            "updated_at": "2019-05-08T06:56:26.207240",
            "user_id": "f3d66502790d4ddaadef5056059ed8f4",
            "volume_type": "SATA"
          },
          "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99",
          "name": "volume-f926-0001",
          "size": 10,
          "status": "in-use",
          "type": "OS::Cinder::Volume"
        }
      ],
      "detail": {
        "OS-DCF:diskConfig": "MANUAL",
        "OS-EXT-AZ:availability_zone": "cn-cmcc1a-01",
        "OS-EXT-SRV-ATTR:host": "cn-cmcc1a-03.cn-cmcc1",
        "OS-EXT-SRV-ATTR:hostname": "no-delete-for-cbr-interface",
        "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova003@36",
        "OS-EXT-SRV-ATTR:instance_name": "instance-0004456e",
        "OS-EXT-SRV-ATTR:kernel_id": "",
        "OS-EXT-SRV-ATTR:launch_index": 0,
        "OS-EXT-SRV-ATTR:ramdisk_id": "",
        "OS-EXT-SRV-ATTR:reservation_id": "r-kpb5xckf",
        "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
        "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiQ5c1FaeXIkdnk5N1pGYXg5WUpRTUpPRElGdGdjYnovTUdEZ1dad3E4VTM1dWE4MjQxTmtDTG1GRjJUUm1BdnZSQnNCLy93VER0aFVRNUt0Z1p6dUlrenp2NmQwYTAnIHwgY2hwYXNzd2QgLWU7",
        "OS-EXT-STS:power_state": 1,
        "OS-EXT-STS:task_state": null,
        "OS-EXT-STS:vm_state": "active",
        "OS-SRV-USG:launched_at": "2019-05-08T06:55:38.000000",
        "OS-SRV-USG:terminated_at": null,
        "accessIPv4": "",
        "accessIPv6": "",
        "addresses": {
          "94b88790-c906-4450-b7c2-1c2b1ea639bf": [
            {
              "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:9b:9d:af",
              "OS-EXT-IPS:port_id": "f22f531a-d38a-480b-b59e-f7e5db0dcdcc",
              "OS-EXT-IPS:type": "fixed",
              "addr": "192.168.1.44",
              "version": 4
            },
            {
              "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:9b:9d:af",
              "OS-EXT-IPS:port_id": "f22f531a-d38a-480b-b59e-f7e5db0dcdcc",
              "OS-EXT-IPS:type": "floating",
              "addr": "100.78.0.199",
              "version": 4
            }
          ]
        },
        "config_drive": "",
        "created": "2019-05-08T06:55:22Z",
        "description": "",
        "enterprise_project_id": "0",
        "flavor": {
          "disk": "0",
          "id": "s3.small.1",
          "name": "s3.small.1",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "179f22cafe6b951921bd6deb3b13a978df620427fb37bbb7c619de98",
        "host_status": "UP",
        "id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
        "image": "",
        "key_name": null,
        "locked": false,
        "metadata": {
          "cascaded.instance_extrainfo": "",
          "charging_mode": "0",
          "image_name": "CentOS7.2-cloudinit",
          "metering.cloudServiceType": "sys.service.type.ec2",
          "metering.image_id": "703eb90a-a65f-4c72-b4c1-f070a55d068b",
          "metering.imagetype": "gold",
          "metering.resourcespeccode": "s3.small.1.linux",
          "metering.resourcetype": "1",
          "os_bit": "64",
          "os_type": "Linux",
          "virtual_env_type": "FusionCompute",
          "vpc_id": "94b88790-c906-4450-b7c2-1c2b1ea639bf"
        },
        "name": "no_delete_for_cbr_interface",
        "os-extended-volumes:volumes_attached": [
          {
            "bootIndex": 0,
            "delete_on_termination": false,
            "device": "/dev/vda",
            "id": "13eb535f-8635-4faf-9f08-584d21e78f0a"
          },
          {
            "bootIndex": null,
            "delete_on_termination": false,
            "device": "/dev/vdb",
            "id": "8d3d519f-d409-4be3-8a1f-9f7a5ecb7a99"
          }
        ],
        "os:scheduler_hints": {},
        "progress": 0,
        "security_groups": [
          {
            "name": "default"
          }
        ],
        "status": "ACTIVE",
        "sys_tags": [
          {
            "key": "_sys_enterprise_project_id",
            "value": "0"
          }
        ],
        "tags": [],
        "tenant_id": "3aec9116a6a5487ca14987121d2818fe",
        "updated": "2019-05-08T06:57:02Z",
        "user_id": "f3d66502790d4ddaadef5056059ed8f4"
      },
      "id": "55ecd8b8-1457-4a2a-a9df-53756a690082",
      "name": "no_delete_for_cbr_interface",
      "protectable": {
        "code": "",
        "reason": "",
        "result": true,
        "vault": null
      },
      "size": 50,
      "status": "ACTIVE",
      "type": "OS::Nova::Server"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
