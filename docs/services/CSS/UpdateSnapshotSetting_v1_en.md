# UpdateSnapshotSetting

This API is used to modify the basic configurations for a cluster snapshot, including OBS buckets and IAM agency.

You can also use this API to enable the snapshot function.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/setting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose snapshot basic configuration you want to modify.
  --agency
    required    string    body    IAM agency used to access OBS.
  --bucket
    required    string    body    Name of the OBS bucket used for backup.
  --base_path
    optional    string    body    Storage path of the snapshot in the OBS bucket.
  --delete_auto
    optional    string    body    Indicates whether to clear all automatically created snapshots when disabling the automatic snapshot creation policy.
  --enable
    optional    string    body    Whether to enable the automatic snapshot creation policy.
  --frequency
    optional    string    body    The execution frequency of automatically creating snapshots.
  --indices
    optional    string    body    The name of the index that needs to be backed up.
  --keepday
    optional    integer    body    Customize the number of snapshots to retain. The system will automatically delete snapshots that exceed the retention limit at half-past-the-hour. The expiration deletion policy applies only to automatic snapshots that are created at the same frequency as the current automatic snapshot policy.
  --max_restore_bytes_per_seconds
    optional    string    body    Configure the maximum recovery rate (per second) for each node, which means that when the recovery rate exceeds this value, 
    it will be rate-limited to prevent excessive resource consumption due to high rates, thereby affecting system stability. 
    The actual recovery rate may not always reach this value and can be influenced by factors such as OBS and disk performance.
  --max_snapshot_bytes_per_seconds
    optional    string    body    Configure the maximum backup rate (per second) for each node, which means that when the backup rate exceeds this value, 
    it will be throttled to prevent excessive resource consumption due to high rates, thereby affecting system stability. 
    The actual backup rate may not always reach this value and can be influenced by factors such as OBS and disk performance.
  --period
    optional    string    body    The moment to create a snapshot every day.
  --prefix
    optional    string    body    Specifies the name prefix of the snapshot that is automatically created. You need to manually enter the prefix.
```

## Examples

1. Run `hcloud CSS UpdateSnapshotSetting/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateSnapshotSetting/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency": "value",
    "base_path": "value",
    "bucket": "value",
    "delete_auto": "value",
    "enable": "value",
    "frequency": "value",
    "indices": "value",
    "keepday": 1,
    "max_restore_bytes_per_seconds": "value",
    "max_snapshot_bytes_per_seconds": "value",
    "period": "value",
    "prefix": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateSnapshotSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
