# ListSnapshotDetails

This API is used to query snapshot details by using the snapshot ID.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/snapshots/{{snapshot_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    Snapshot ID
```

## Examples

```bash
hcloud DWS ListSnapshotDetails --cli-profile=profileName --project_id=value --snapshot_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  snapshot.id
    string    Snapshot ID
  snapshot.name
    string    Snapshot name
  snapshot.description
    string    Snapshot description
  snapshot.started
    string    Time when a snapshot starts to be created.Format: ISO8601: YYYY-MM-DDThh:mm:ssZ
  snapshot.finished
    string    Time when a snapshot is complete. Format:ISO8601: YYYY-MM-DDThh:mm:ssZ
  snapshot.size
    number    Snapshot size, in GB
  snapshot.status
    string    Snapshot status:
    
    - CREATING
    - AVAILABLE
    - UNAVAILABLE
  snapshot.type
    string    Snapshot type
  snapshot.cluster_id
    string    ID of the cluster for which snapshots are created
  snapshot.datastore.type
    string    Database type
  snapshot.datastore.version
    string    Database version
  snapshot.cluster_name
    string    Name of the cluster for which the snapshot is created
  snapshot.updated
    string    **Parameter Explanation**:
    Snapshot update time.
    **Value Range**:
    Not applicable.
  snapshot.bak_expected_start_time
    string    Estimated snapshot start time
  snapshot.bak_keep_day
    integer    Backup retention days
  snapshot.bak_period
    string    Cluster policy
  snapshot.db_user
    string    Backup user
  snapshot.progress
    string    Backup progress
  snapshot.backup_key
    string    Key generated during backup.
  snapshot.prior_backup_key
    string    Backup key of the previous snapshot used by the incremental backup The value FULL indicates a full snapshot.
  snapshot.base_backup_key
    string    Backup key of a full snapshot
  snapshot.backup_device
    string    Backup media
  snapshot.total_backup_size
    integer    Accumulated size of a snapshot, from the full backup to the incremental backup.
  snapshot.base_backup_name
    string    Name of a full snapshot
  snapshot.support_inplace_restore
    boolean    Whether data can be restored to the original cluster
  snapshot.fine_grained_backup
    boolean    Whether the backup is a fine-grained backup
  snapshot.backup_level
    string    Backup level
  snapshot.fine_grained_backup_detail.database
    string    Database backup
  snapshot.fine_grained_backup_detail.schema_list.[N]
    array<string>    Backup schema set
  snapshot.fine_grained_backup_detail.table_list.[N]
    array<string>    Backup table set
  snapshot.guest_agent_version
    string    GuestAgent version
  snapshot.cluster_status
    string    Cluster status
  snapshot.cluster_task_status
    string    **Parameter Description**:
    Cluster task status.
    **Value Range**:
    Not applicable.
  snapshot.support_fine_grained_cross_version_restore
    boolean    **Parameter Description**:
    Whether fine-grained cross-version recovery is supported.
    **Value Range**:
    Not applicable.
  snapshot.support_fine_grained_asymmetric_restore
    boolean    **Parameter Description**:
    Whether fine-grained heterogeneous recovery is supported.
    **Value Range**:
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "snapshot": {
    "backup_device": "obs",
    "backup_key": "backup20160823_035923",
    "backup_level": "cluster",
    "bak_expected_start_time": "1471895963000",
    "bak_keep_day": 7,
    "bak_period": "0 0 2/8 ? * 2,3,4,5,6",
    "base_backup_key": "backup20160823_035923",
    "base_backup_name": "manual-snapshot",
    "cluster_id": "4f87d3c4-9e33-482f-b962-e23b30d1a18c",
    "cluster_name": "dwstest-813-320",
    "cluster_status": "AVAILABLE",
    "cluster_task_status": null,
    "datastore": {
      "type": "dws",
      "version": "8.2.1"
    },
    "db_user": "dbadmin",
    "description": "snapshot description",
    "fine_grained_backup": true,
    "fine_grained_backup_detail": {
      "database": "postgres",
      "schema_list": [
        "public",
        "test"
      ],
      "table_list": [
        "t1",
        "t2",
        "t3"
      ]
    },
    "finished": "2016-08-23T04:01:40Z",
    "guest_agent_version": "8.2.1.300",
    "id": "2a4d0f86-67cd-408a-8b66-017454fb7793",
    "name": "snapshot-1",
    "prior_backup_key": "FULL",
    "progress": "0",
    "size": 500,
    "started": "2016-08-23T03:59:23Z",
    "status": "AVAILABLE",
    "support_fine_grained_asymmetric_restore": true,
    "support_fine_grained_cross_version_restore": true,
    "support_inplace_restore": true,
    "total_backup_size": 21759308,
    "type": "MANUAL",
    "updated": "2016-08-23T04:01:23Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
