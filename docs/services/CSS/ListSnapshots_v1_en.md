# ListSnapshots

This API is used to query all the snapshots of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshots`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose snapshots you want to query.
```

## Examples

```bash
hcloud CSS ListSnapshots/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].created
    string    Snapshot creation time
  backups.[N].datastore.type
    string    Engine type. Currently, only Elasticsearch is supported.
  backups.[N].datastore.version
    string    Esasticsearch engine version. For details, see CSS [Supported Cluster Versions](css_03_0056.xml).
  backups.[N].description
    string    Snapshot description
  backups.[N].id
    string    Snapshot ID
  backups.[N].clusterId
    string    Cluster ID
  backups.[N].clusterName
    string    Cluster name
  backups.[N].name
    string    Snapshot name
  backups.[N].status
    string    Snapshot status
  backups.[N].backupType
    string    Snapshot creation type. The options are as follows:
    - **0**: Automatic creation.
    - **1**: Manual creation.
  backups.[N].backupMethod
    string    Snapshot creation mode
  backups.[N].backupFrequency
    string    Cluster snapshot frequency.
  backups.[N].indices
    string    Index you want to back up
  backups.[N].totalShards
    integer    Total number of shards of the index you want to back up
  backups.[N].failedShards
    integer    Number of shards that fail to be backed up
  backups.[N].restoreStatus
    string    Snapshot restoration status
  backups.[N].startTime
    integer    Snapshot start timestamp
  backups.[N].endTime
    integer    Snapshot end timestamp
  backups.[N].bucketName
    string    Name of the bucket that stores snapshot data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "backupExpectedStartTime": null,
      "backupKeepDay": null,
      "backupMethod": "manual",
      "backupPeriod": null,
      "backupType": "1",
      "bucketName": "obs-b8ed",
      "clusterId": "37cb1075-c38e-4cd8-81df-442d52df3786",
      "clusterName": "Es-xfx",
      "created": "2018-03-07T07:34:47",
      "datastore": {
        "type": "elasticsearch",
        "version": "x.x.x"
      },
      "description": "",
      "endTime": 1520408412219,
      "failedShards": 0,
      "id": "e29d99c1-3d19-4ea4-ae8d-f252df76cbe9",
      "indices": ".kibanawebsite2",
      "name": "snapshot-002",
      "restoreStatus": "success",
      "startTime": 1520408087099,
      "status": "COMPLETED",
      "totalShards": 6,
      "updated": "2018-03-07T07:40:12",
      "version": "x.x.x"
    },
    {
      "backupExpectedStartTime": null,
      "backupKeepDay": null,
      "backupMethod": "manual",
      "backupPeriod": null,
      "backupType": "1",
      "bucketName": "obs-b8ed",
      "clusterId": "37cb1075-c38e-4cd8-81df-442d52df3786",
      "clusterName": "Es-xfx",
      "created": "2018-03-06T15:42:37",
      "datastore": {
        "type": "elasticsearch",
        "version": "x.x.x"
      },
      "description": "",
      "endTime": 1520351284357,
      "failedShards": 0,
      "id": "29a2254e-947f-4463-b65a-5f0b17515fae",
      "indices": ".kibana",
      "name": "snapshot-001",
      "restoreStatus": "none",
      "startTime": 1520350957275,
      "status": "COMPLETED",
      "totalShards": 1,
      "updated": "2018-03-06T15:48:04",
      "version": "x.x.x"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
