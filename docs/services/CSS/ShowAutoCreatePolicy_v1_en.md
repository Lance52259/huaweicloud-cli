# ShowAutoCreatePolicy

This API is used to query the automatic snapshot creation policy.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster where snapshots are to be automatically created.
```

## Examples

```bash
hcloud CSS ShowAutoCreatePolicy/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keepday
    integer    Number of days for retaining a snapshot.
  period
    string    Time when a snapshot is created every day.
  frequency
    string    How often automatic snapshot creation is performed.
  prefix
    string    Snapshot name prefix, which needs to be manually entered.
  bucket
    string    Name of the OBS bucket where snapshots are stored.
  basePath
    string    Storage path of the snapshot in the OBS bucket.
  agency
    string    Agency used to access OBS buckets.
  enable
    string    Whether to enable the automatic snapshot creation policy.
    - **true**: The automatic snapshot creation policy is enabled.
    - **false**: The automatic snapshot creation policy is disabled.
  indices
    string    The name of the index that needs to be backed up.
  snapshotCmkId
    string    Snapshot ID.
  maxSnapshotBytesPerSeconds
    string    Configure the maximum backup rate (per second) for each node, 
    which means that when the backup rate exceeds this value, it will be throttled to prevent excessive resource consumption due to high rates, thereby affecting system stability. The actual backup rate may not always reach this value and can be influenced by factors such as OBS and disk performance.
  maxRestoreBytesPerSeconds
    string    Configure the maximum recovery rate (per second) for each node, which means that when the recovery rate exceeds this value, it will be rate-limited to prevent excessive resource consumption due to high rates, 
    thereby affecting system stability. The actual recovery rate may not always reach this value and can be influenced by factors such as OBS and disk performance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency": "usearch",
  "basePath": "css_repository/tests",
  "bucket": "es-backup",
  "enable": "true",
  "keepday": 2,
  "period": "16:00 GMT+08:00",
  "prefix": "snapshot"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
