# ListOpLogs

This API is used to query the task list.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/operation-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    End time of a task, in %YYYY-%mm-%ddT%HH:%MM:%SSZ format. For example, **2018-02-01T12:00:00Z**.
  --enterprise_project_id
    optional    string    query    Enterprise project ID or **all_granted_eps. all_granted_eps** indicates querying the IDs of all enterprise projects on which the user has permissions.
  --limit
    optional    integer    query    Number of records displayed per page. The value must be a positive integer.
  --offset
    optional    integer    query    Offset value. The value must be a positive integer.
  --operation_type
    optional    string    query    Task type
  --provider_id
    optional    string    query    Backup provider ID, which specifies whether the backup object is a server or disk
  --resource_id
    optional    string    query    Backup resource ID
  --resource_name
    optional    string    query    Backup resource name
  --start_time
    optional    string    query    Start time of a task, in %YYYY-%mm-%ddT%HH:%MM:%SSZ format. For example, **2018-01-01T12:00:00Z**.
  --status
    optional    string    query    Task status
  --vault_id
    optional    string    query    ID of the vault with which the target resource is associated
  --vault_name
    optional    string    query    Name of the vault with which the target resource is associated
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ListOpLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ListOpLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_type": "value",
    "provider_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "start_time": "value",
    "status": "value",
    "vault_id": "value",
    "vault_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ListOpLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operation_logs.[N].checkpoint_id
    string    Backup record ID
  operation_logs.[N].created_at
    string    Creation time, for example, **2020-02-23T01:00:32Z**
  operation_logs.[N].ended_at
    string    Task end time, for example, **2020-02-23T01:00:32Z**
  operation_logs.[N].error_info.code
    string    For details, see [Error Codes](ErrorCode.xml).
  operation_logs.[N].error_info.message
    string    Error message
  operation_logs.[N].extra_info.backup.app_consistency_error_code
    string    Error code returned if application-consistent backup fails. For details, see [Error Codes](ErrorCode.xml).
  operation_logs.[N].extra_info.backup.app_consistency_error_message
    string    Error message returned if application-consistent backup fails
  operation_logs.[N].extra_info.backup.app_consistency_status
    string    Application-consistent backup status, which can be set to **0** (non-application-consistent backup) or **1** (application-consistent backup)
  operation_logs.[N].extra_info.backup.backup_id
    string    Backup ID
  operation_logs.[N].extra_info.backup.backup_name
    string    Backup name
  operation_logs.[N].extra_info.backup.incremental
    string    Whether incremental backup is used
  operation_logs.[N].extra_info.common.progress
    integer    Progress of the query task. The value ranges from **0** to **100**.
  operation_logs.[N].extra_info.common.request_id
    string    Request ID
  operation_logs.[N].extra_info.common.task_id
    string    Backup task ID
  operation_logs.[N].extra_info.delete.backup_id
    string    Backup ID
  operation_logs.[N].extra_info.delete.backup_name
    string    Backup name
  operation_logs.[N].extra_info.sync.sync_backup_num
    integer    Number of synchronized backups
  operation_logs.[N].extra_info.sync.delete_backup_num
    integer    Number of deleted backups
  operation_logs.[N].extra_info.sync.err_sync_backup_num
    integer    Number of backups that fail to be synchronized
  operation_logs.[N].extra_info.remove_resources.fail_count
    integer    Number of resources that fail to be deleted
  operation_logs.[N].extra_info.remove_resources.total_count
    integer    Number of deleted backups
  operation_logs.[N].extra_info.remove_resources.resources.[N].extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  operation_logs.[N].extra_info.remove_resources.resources.[N].extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  operation_logs.[N].extra_info.remove_resources.resources.[N].extra_info.include_volumes.[N].os_version
    string    OS type
  operation_logs.[N].extra_info.remove_resources.resources.[N].id
    string    ID of the resource to be backed up
  operation_logs.[N].extra_info.remove_resources.resources.[N].name
    string    Name of the resource to be backed up. The value consists of 0 to 255 characters.
  operation_logs.[N].extra_info.remove_resources.resources.[N].type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,hk-g42,sbc,g42)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  operation_logs.[N].extra_info.replication.destination_backup_id
    string    Destination backup ID
  operation_logs.[N].extra_info.replication.destination_checkpoint_id
    string    Destination restore point ID
  operation_logs.[N].extra_info.replication.destination_project_id
    string    Destination project ID
  operation_logs.[N].extra_info.replication.destination_region
    string    Destination region
  operation_logs.[N].extra_info.replication.source_backup_id
    string    Source backup ID
  operation_logs.[N].extra_info.replication.source_checkpoint_id
    string    Source restore point ID
  operation_logs.[N].extra_info.replication.source_project_id
    string    Source project ID
  operation_logs.[N].extra_info.replication.source_region
    string    Source region
  operation_logs.[N].extra_info.replication.source_backup_name
    string    Source backup name
  operation_logs.[N].extra_info.replication.destination_backup_name
    string    Destination backup name
  operation_logs.[N].extra_info.resource.extra_info.exclude_volumes.[N]
    array<string>    ID of the disk that will not be backed up. This parameter is used when servers are added to a vault, which include all server disks. But some disks do not need to be backed up. Or in case that a server was previously added and some disks on this server do not need to be backed up.
  operation_logs.[N].extra_info.resource.extra_info.include_volumes.[N].id
    string    EVS disk ID. Only UUID is supported.
  operation_logs.[N].extra_info.resource.extra_info.include_volumes.[N].os_version
    string    OS type
  operation_logs.[N].extra_info.resource.id
    string    ID of the resource to be backed up
  operation_logs.[N].extra_info.resource.name
    string    Name of the resource to be backed up. The value consists of 0 to 255 characters.
  operation_logs.[N].extra_info.resource.type
    string    [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, **OS::Native::Server**, or **OS::Sfs::Turbo**](tag:hws,hws_hk)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, or **OS::Sfs::Turbo**](tag:dt,hk-g42,sbc,g42)
     [Type of the resource to be backed up, which can be **OS::Nova::Server**, **OS::Cinder::Volume**, **OS::Ironic::BareMetalServer**, or **OS::Sfs::Turbo**](tag:fcs_vm,ctc,ocb,tm)
     [Type of the resource to be backed up, which can be **OS::Nova::Server** or **OS::Cinder::Volume**](tag:tlf,cmcc)
  operation_logs.[N].extra_info.restore.backup_id
    string    Backup ID
  operation_logs.[N].extra_info.restore.backup_name
    string    Backup name
  operation_logs.[N].extra_info.restore.target_resource_id
    string    ID of the resource to be restored
  operation_logs.[N].extra_info.restore.target_resource_name
    string    Name of the resource to be restored
  operation_logs.[N].extra_info.vault_delete.fail_count
    integer    Number of resources that fail to be deleted
  operation_logs.[N].extra_info.vault_delete.total_count
    integer    Number of deleted backups
  operation_logs.[N].extra_info.update_expiration_time.affected_backups_count
    integer    Number of affected backups in this task.
  operation_logs.[N].extra_info.update_expiration_time.expiration_day
    string    Expected expiration time of this task. The format is YYYY-MM-DD.
  operation_logs.[N].id
    string    Task ID
  operation_logs.[N].operation_type
    string    Task type
  operation_logs.[N].policy_id
    string    Policy ID
  operation_logs.[N].project_id
    string    Project ID
  operation_logs.[N].provider_id
    string    Backup provider ID, which specifies whether the backup object is a server or disk
  operation_logs.[N].started_at
    string    Task start time, for example, **2020-02-23T01:00:32Z**
  operation_logs.[N].status
    string    Task status
  operation_logs.[N].updated_at
    string    Modification time, for example, **2020-02-23T01:00:32Z**
  operation_logs.[N].vault_id
    string    ID of the vault with which the target resource is associated
  operation_logs.[N].vault_name
    string    Name of the vault with which the target resource is associated
  count
    integer    Number of tasks
  limit
    integer    Number of records displayed on each page
  offset
    integer    Offset where the query starts
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "operation_logs": [
    {
      "checkpoint_id": "b432511f-d889-428f-8b0e-5f47c524c6b6",
      "created_at": "2019-05-23T14:31:36.039365",
      "ended_at": "2019-05-23T14:35:23.511155",
      "error_info": {
        "code": "",
        "message": ""
      },
      "extra_info": {
        "backup": {
          "backup_id": "0e5d0ef6-7f0a-4890-b98c-cb12490e31c1",
          "backup_name": "manualbk_backup"
        },
        "common": {
          "progress": 100,
          "request_id": "req-cdb98cc4-e87b-4f40-9b4a-57ec036620bc"
        },
        "resource": {
          "id": "1dab32fa-ebf2-415a-ab0b-eabe6353bc86",
          "name": "ECS-0001",
          "type": "OS::Nova::Server"
        }
      },
      "id": "4827f2da-b008-4507-ab7d-42d0df5ed912",
      "operation_type": "backup",
      "policy_id": null,
      "project_id": "04f1829c788037ac2fb8c01eb2b04b95",
      "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
      "started_at": "2019-05-23T14:31:36.007230",
      "status": "success",
      "updated_at": "2019-05-23T14:35:23.584418",
      "vault_id": null,
      "vault_name": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
