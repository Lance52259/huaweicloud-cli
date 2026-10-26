# ListBackups

This API is used to query all backups.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --checkpoint_id
    optional    string    query    Restore point ID
  --dec
    optional    boolean    query    Dedicated cloud tag, which only takes effect in dedicated cloud scenarios
  --end_time
    optional    string    query    Time when the backup ends, in %YYYY-%mm-%ddT%HH:%MM:%SSZ format. For example, **2018-02-01T12:00:00Z**.
  --enterprise_project_id
    optional    string    query    Enterprise project ID or **all_granted_eps**. **all_granted_eps** indicates querying the IDs of all enterprise projects on which the user has permissions.
  --image_type
    optional    string    query    Backup type
  --incremental
    optional    boolean    query    Whether incremental backup is used
  --limit
    optional    integer    query    Number of records displayed per page. The value must be a positive integer.
  --marker
    optional    string    query    ID of the last record displayed on the previous page
  --member_status
    optional    string    query    Backup sharing status
  --name
    optional    string    query    Backup name
  --offset
    optional    integer    query    Offset value. The value must be a positive integer.
  --own_type
    optional    string    query    Owning type of a backup. **private** backups are queried by default.
  --parent_id
    optional    string    query    Parent backup ID
  --resource_az
    optional    string    query    AZ-based filtering is supported.
  --resource_id
    optional    string    query    Resource ID
  --resource_name
    optional    string    query    Resource name
  --resource_type
    optional    string    query    Resource type
  --show_replication
    optional    boolean    query    Whether to show replication records.
  --sort
    optional    string    query    A group of properties separated by commas (,) and sorting directions. The value format is <key1>[:<direction>],<key2>[:<direction>], where the value of direction is **asc** (in ascending order) or **desc** (in descending order). If the parameter direction is not specified, the default sorting direction is **desc**. The value of sort contains a maximum of 255 characters. The value range of key is as follows: **[created_at, updated_at, name, status, protected_at, id]**
  --start_time
    optional    string    query    Time when the backup starts, in %YYYY-%mm-%ddT%HH:%MM:%SSZ format. For example, **2018-02-01T12:00:00Z**.
  --status
    optional    string    query    Status.
     When the API is called, multiple statuses can be transferred for filtering, for example, **status=available&status=error**.
  --used_percent
    optional    string    query    Backups are filtered based on the occupied vault capacity. The value ranges from **1** to **100**. For example, if **used_percent** is set to **80**, all backups who occupied 80% or more of the vault capacity are displayed.
  --vault_id
    optional    string    query    Vault ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ListBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ListBackups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "checkpoint_id": "value",
    "dec": true,
    "end_time": "value",
    "enterprise_project_id": "value",
    "image_type": "value",
    "incremental": true,
    "limit": 1,
    "marker": "value",
    "member_status": "value",
    "name": "value",
    "offset": 1,
    "own_type": "value",
    "parent_id": "value",
    "resource_az": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "show_replication": true,
    "sort": "value",
    "start_time": "value",
    "status": "value",
    "used_percent": "value",
    "vault_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].checkpoint_id
    string    Restore point ID
  backups.[N].created_at
    string    Creation time, for example, **2020-02-05T10:38:34.209782**
  backups.[N].description
    string    Backup description
  backups.[N].expired_at
    string    Expiration time, for example, **2020-02-05T10:38:34.209782**
  backups.[N].extend_info.auto_trigger
    boolean    Whether the backup is automatically generated
  backups.[N].extend_info.bootable
    boolean    Whether the backup is a system disk backup
  backups.[N].extend_info.snapshot_id
    string    Snapshot ID of the disk backup
  backups.[N].extend_info.support_lld
    boolean    Whether to allow **lazyloading** for fast restoration
  backups.[N].extend_info.supported_restore_mode
    string    Restoration mode. Possible values are **na**, **snapshot**, and **backup**. **snapshot** indicates the backup can be used to create a full-server image. **backup** indicates the data is restored from backups of the EVS disks of the server. **na** indicates the backup cannot be used for restoration.
  backups.[N].extend_info.os_images_data.[N].image_id
    string    -
  backups.[N].extend_info.contain_system_disk
    boolean    Whether the VM backup data contains system disk data
  backups.[N].extend_info.encrypted
    boolean    Whether the backup is encrypted
  backups.[N].extend_info.system_disk
    boolean    Whether the disk is a system disk
  backups.[N].extend_info.is_multi_az
    boolean    Multi-AZ attribute of a vault
  backups.[N].id
    string    Backup ID
  backups.[N].image_type
    string    [Backup type, which can be **backup** or **replication**.](tag:hws,hws_hk,ocb)
    [Backup type, which is **backup**.](tag:g42,hk_g42,sbc,dt,fcs_vm,ctc,tm,tlf,cmcc,hcso_dt)
  backups.[N].name
    string    Backup name
  backups.[N].parent_id
    string    Parent backup ID
  backups.[N].project_id
    string    Project ID
  backups.[N].protected_at
    string    Backup time
  backups.[N].resource_az
    string    Resource availability zone
  backups.[N].resource_id
    string    Resource ID
  backups.[N].resource_name
    string    Resource name
  backups.[N].resource_size
    integer    Resource size, in GB
  backups.[N].resource_type
    string    [Resource type, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, **OS::Sfs::Turbo**, or **OS::Workspace::DesktopV2**](tag:hws,hws_hk)
    [Resource type, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:g42,hk_g42,sbc,dt)
    [Resource type, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
    [Resource type, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc,hcso_dt)
  backups.[N].scheduled_operation_id
    string    Policy ID. Range: N/A
  backups.[N].status
    string    Backup status
  backups.[N].updated_at
    string    Update time, for example, **2020-02-05T10:38:34.209782**
  backups.[N].vault_id
    string    Vault ID
  backups.[N].replication_records.[N].created_at
    string    Start time of the replication
  backups.[N].replication_records.[N].destination_backup_id
    string    ID of the destination backup used for replication
  backups.[N].replication_records.[N].destination_checkpoint_id
    string    Record ID of the destination backup used for replication
  backups.[N].replication_records.[N].destination_project_id
    string    ID of the replication destination project
  backups.[N].replication_records.[N].destination_region
    string    Replication destination region
  backups.[N].replication_records.[N].destination_vault_id
    string    Destination vault ID
  backups.[N].replication_records.[N].extra_info.progress
    integer    Replication progress
  backups.[N].replication_records.[N].extra_info.fail_code
    string    Error code. This field is empty if the operation is successful.
  backups.[N].replication_records.[N].extra_info.fail_reason
    string    Error cause
  backups.[N].replication_records.[N].extra_info.auto_trigger
    boolean    Whether replication is automatically scheduled
  backups.[N].replication_records.[N].extra_info.destination_vault_id
    string    Destination vault ID
  backups.[N].replication_records.[N].id
    string    Replication record ID
  backups.[N].replication_records.[N].source_backup_id
    string    ID of the source backup used for replication
  backups.[N].replication_records.[N].source_checkpoint_id
    string    ID of the source backup record used for replication
  backups.[N].replication_records.[N].source_project_id
    string    ID of the replication source project
  backups.[N].replication_records.[N].source_region
    string    Replication source region
  backups.[N].replication_records.[N].status
    string    Replication status
  backups.[N].replication_records.[N].vault_id
    string    ID of the vault where the backup resides
  backups.[N].enterprise_project_id
    string    Enterprise project ID. Its default value is **0**.
  backups.[N].provider_id
    string    Backup provider ID, which is used to distinguish backup objects. The value can be as follows:
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks; **3f3c3220-245c-4805-b811-758870015881** indicates that backup objects are SFS Turbo file systems; **a13639de-00be-4e94-af30-26912d75e4a2** indicates that backup objects are hybrid cloud VMware backups.](tag:hws,hws_hk)
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks; **3f3c3220-245c-4805-b811-758870015881** indicates that backup objects are SFS Turbo file systems.](tag:ocb,tlf,sbc,fcs_vm,g42,tm,dt,cmcc)
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks; **3f3c3220-245c-4805-b811-758870015881** indicates that backup objects are SFS Turbo file systems; **86a80900-71bf-4961-956a-d52df944f84a** indicates that backup objects are Workspace desktops.](tag:ctc)
    [**0daac4c5-6707-4851-97ba-169e36266b66** indicates that backup objects are cloud servers; **d1603440-187d-4516-af25-121250c7cc97** indicates that backup objects are cloud disks.](tag:hcso_dt)
  backups.[N].incremental
    boolean    Whether incremental backup is used.
  backups.[N].version
    integer    Backup snapshot type.
  count
    integer    Number of backups
  offset
    integer    Offset where the query starts
  limit
    integer    Number of records displayed on each page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "checkpoint_id": "1fced58b-2a31-4851-bcbb-96216f83ce99",
      "children": [],
      "created_at": "2020-02-21T07:00:54.065135",
      "description": "",
      "expired_at": "2020-05-21T07:00:54.060493",
      "extend_info": {
        "architecture": "x86_64",
        "auto_trigger": true,
        "bootable": null,
        "contain_system_disk": true,
        "os_images_data": null,
        "progress": null,
        "snapshot_id": null,
        "support_lld": true,
        "supported_restore_mode": "backup",
        "system_disk": false
      },
      "id": "b1c4afd9-e7a6-4888-9010-c2bac3aa7910",
      "image_type": "backup",
      "name": "autobk_b629",
      "parent_id": null,
      "project_id": "0605767b5780d5762fc5c0118072a564",
      "protected_at": null,
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "resource_az": "br-iaas-odin1a",
      "resource_id": "1a503932-ee8f-4dd5-8248-8dfb57e584c5",
      "resource_name": "test001-02",
      "resource_size": 40,
      "resource_type": "OS::Nova::Server",
      "status": "available",
      "updated_at": "2020-02-21T07:07:25.113761",
      "vault_id": "cca85ea5-00a4-418d-9222-bd83985bc515"
    },
    {
      "checkpoint_id": "f64c351f-769f-4c04-8806-fd90a59e9b12",
      "children": [],
      "created_at": "2020-02-21T07:00:34.882174",
      "description": "",
      "expired_at": "2020-03-22T07:00:34.877896",
      "extend_info": {
        "auto_trigger": true,
        "bootable": true,
        "encrypted": false,
        "os_images_data": null,
        "progress": 100,
        "snapshot_id": "e3def9a8-e4b4-4c12-b132-f4ba8ce9a34f",
        "support_lld": true,
        "supported_restore_mode": null,
        "system_disk": false
      },
      "id": "5606aab5-2dc2-4498-8144-dc848d099af5",
      "image_type": "backup",
      "name": "autobk_6809",
      "parent_id": null,
      "project_id": "0605767b5780d5762fc5c0118072a564",
      "protected_at": null,
      "provider_id": "d1603440-187d-4516-af25-121250c7cc97",
      "resource_az": "br-iaas-odin1a",
      "resource_id": "54f7ccbc-072f-4ec5-a7b7-b24dabdb4539",
      "resource_name": "qsy_000",
      "resource_size": 40,
      "resource_type": "OS::Cinder::Volume",
      "status": "available",
      "updated_at": "2020-02-21T07:09:37.767084",
      "vault_id": "79bd9daa-884f-4f84-b8fe-235d58cd927d"
    }
  ],
  "count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
