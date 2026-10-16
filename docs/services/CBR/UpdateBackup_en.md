# UpdateBackup

This API is used to modify a backup name based on a given backup ID.

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/backups/{{backup_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    backup ID
  --backup.name
    optional    string    body    Backup name
```

## Examples

```bash
hcloud CBR UpdateBackup --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup.checkpoint_id
    string    Restore point ID
  backup.created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  backup.description
    string    Backup description
  backup.expired_at
    string    Expiration time, for example, **2020-02-05T10:38:34.209782**
  backup.extend_info.auto_trigger
    boolean    Whether the backup is automatically generated
  backup.extend_info.bootable
    boolean    Whether the backup is a system disk backup
  backup.extend_info.snapshot_id
    string    Snapshot ID of the disk backup
  backup.extend_info.support_lld
    boolean    Whether to allow **lazyloading** for fast restoration
  backup.extend_info.supported_restore_mode
    string    Restoration mode. Possible values are **na**, **snapshot**, and **backup**. **snapshot** indicates the backup can be used to create a full-server image. **backup** indicates the data is restored from backups of the EVS disks of the server. **na** indicates the backup cannot be used for restoration.
  backup.extend_info.os_images_data.[N].image_id
    string    -
  backup.extend_info.contain_system_disk
    boolean    Whether the VM backup data contains system disk data
  backup.extend_info.encrypted
    boolean    Whether the backup is encrypted
  backup.extend_info.system_disk
    boolean    Whether the disk is a system disk
  backup.extend_info.is_multi_az
    boolean    Multi-AZ attribute of a vault
  backup.id
    string    Backup ID
  backup.image_type
    string    [Backup type, which can be **backup** or **replication**.](tag:hws,hws_hk,ocb)
    [Backup type, which is **backup**.](tag:g42,hk_g42,sbc,dt,fcs_vm,ctc,tm,tlf,cmcc,hcso_dt)
  backup.name
    string    Backup name
  backup.parent_id
    string    Parent backup ID
  backup.project_id
    string    Project ID
  backup.protected_at
    string    Backup time
  backup.resource_az
    string    Resource availability zone
  backup.resource_id
    string    Resource ID
  backup.resource_name
    string    Resource name
  backup.resource_size
    integer    Resource size, in GB
  backup.resource_type
    string    [Resource type, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, **OS::Sfs::Turbo**, or **OS::Workspace::DesktopV2**](tag:hws,hws_hk)
    [Resource type, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:g42,hk_g42,sbc,dt)
    [Resource type, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
    [Resource type, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc,hcso_dt)
  backup.scheduled_operation_id
    string    Policy ID. Range: N/A
  backup.status
    string    Backup status
  backup.updated_at
    string    Update time, for example, **2020-02-05T10:38:34.209782**
  backup.vault_id
    string    Vault ID
  backup.replication_records.[N].created_at
    string    Start time of the replication
  backup.replication_records.[N].destination_backup_id
    string    ID of the destination backup used for replication
  backup.replication_records.[N].destination_checkpoint_id
    string    Record ID of the destination backup used for replication
  backup.replication_records.[N].destination_project_id
    string    ID of the replication destination project
  backup.replication_records.[N].destination_region
    string    Replication destination region
  backup.replication_records.[N].destination_vault_id
    string    Destination vault ID
  backup.replication_records.[N].extra_info.progress
    integer    Replication progress
  backup.replication_records.[N].extra_info.fail_code
    string    Error code. This field is empty if the operation is successful.
  backup.replication_records.[N].extra_info.fail_reason
    string    Error cause
  backup.replication_records.[N].extra_info.auto_trigger
    boolean    Whether replication is automatically scheduled
  backup.replication_records.[N].extra_info.destination_vault_id
    string    Destination vault ID
  backup.replication_records.[N].id
    string    Replication record ID
  backup.replication_records.[N].source_backup_id
    string    ID of the source backup used for replication
  backup.replication_records.[N].source_checkpoint_id
    string    ID of the source backup record used for replication
  backup.replication_records.[N].source_project_id
    string    ID of the replication source project
  backup.replication_records.[N].source_region
    string    Replication source region
  backup.replication_records.[N].status
    string    Replication status
  backup.replication_records.[N].vault_id
    string    ID of the vault where the backup resides
  backup.enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
  backup.provider_id
    string    Backup provider ID, which is used to distinguish backup objects. The value can be as follows:
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks; **3f3c3220-245c-4805-b811-758870015881** indicates that backup objects are SFS Turbo file systems; **a13639de-00be-4e94-af30-26912d75e4a2** indicates that backup objects are hybrid cloud VMware backups.](tag:hws,hws_hk)
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks; **3f3c3220-245c-4805-b811-758870015881** indicates that backup objects are SFS Turbo file systems.](tag:ocb,tlf,sbc,fcs_vm,g42,tm,dt,cmcc)
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks; **3f3c3220-245c-4805-b811-758870015881** indicates that backup objects are SFS Turbo file systems; **86a80900-71bf-4961-956a-d52df944f84a** indicates that backup objects are Workspace desktops.](tag:ctc)
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks.](tag:hcso_dt)
  backup.incremental
    boolean    Whether incremental backup is used.
  backup.version
    integer    Backup snapshot type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup": {
    "checkpoint_id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
    "children": [
      {
        "checkpoint_id": "8b0851a8-adf3-4f4c-a914-dead08bf9664",
        "children": [],
        "created_at": "2019-05-10T07:59:59.450700",
        "description": null,
        "expired_at": null,
        "extend_info": {
          "app_consistency": null,
          "auto_trigger": true,
          "bootable": true,
          "encrypted": true,
          "os_images_data": null,
          "progress": null,
          "snapshot_id": "5230a977-1a94-4092-8edd-519303a44cda",
          "support_lld": null,
          "supported_restore_mode": null
        },
        "id": "5d822633-2bbf-4af8-a16e-5ab1c7705235",
        "image_type": "backup",
        "name": "autobk_a843_ecs-1f0f-0002",
        "parent_id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
        "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
        "protected_at": null,
        "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
        "replication_records": [],
        "resource_az": null,
        "resource_id": "eccbcfdd-f843-4bbb-b2c0-a5ce861f9376",
        "resource_name": "ecs-1f0f-0002",
        "resource_size": 40,
        "resource_type": "OS::Cinder::Volume",
        "status": "available",
        "updated_at": null,
        "vault_id": "3b5816b5-f29c-4172-9d9a-76c719a659ce"
      }
    ],
    "created_at": "2019-05-10T07:59:12.084695",
    "description": "backup_description",
    "enterprise_project_id": "0",
    "expired_at": null,
    "extend_info": {
      "app_consistency": {
        "app_consistency": "0",
        "app_consistency_error_code": "0",
        "app_consistency_error_message": "",
        "app_consistency_status": "0"
      },
      "auto_trigger": true,
      "bootable": null,
      "contain_system_disk": true,
      "os_images_data": null,
      "progress": null,
      "snapshot_id": null,
      "support_lld": true,
      "supported_restore_mode": "backup"
    },
    "id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
    "image_type": "backup",
    "name": "backup-name02",
    "parent_id": null,
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "protected_at": null,
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "replication_records": [],
    "resource_az": "az1.dc1",
    "resource_id": "94eba8b2-acc9-4d82-badc-127144cc5526",
    "resource_name": "ecs-1f0f-0002",
    "resource_size": 40,
    "resource_type": "OS::Nova::Server",
    "status": "available",
    "updated_at": null,
    "vault_id": "3b5816b5-f29c-4172-9d9a-76c719a659ce"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
