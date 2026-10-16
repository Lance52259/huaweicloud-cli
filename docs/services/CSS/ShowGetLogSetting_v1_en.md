# ShowGetLogSetting

This API is used to query basic log configurations.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
```

## Examples

```bash
hcloud CSS ShowGetLogSetting/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  logConfiguration.id
    string    Log backup ID, which is generated using the system UUID.
  logConfiguration.clusterId
    string    Cluster ID.
  logConfiguration.obsBucket
    string    Name of the OBS bucket for storing logs.
  logConfiguration.agency
    string    Agency name. You can create an agency to allow CSS to call other cloud services.
  logConfiguration.updateAt
    integer    Update time. Format: Unix timestamp.
  logConfiguration.basePath
    string    Storage path of backed up logs in the OBS bucket.
  logConfiguration.autoEnable
    boolean    Whether to enable automatic backup.
    - **true**: Automatic backup is enabled.
    - **false**: Automatic backup is disabled.
  logConfiguration.period
    string    Start time of automatic log backup. If **autoEnable** is set to **false**, the value of this parameter is **null**. Format: GMT
  logConfiguration.logSwitch
    boolean    Whether to enable the log function.
    - **true**: The log function is enabled.
    - **false**: The log function is disabled.
  realTimeLogCollectRecord.id
    string    Log collection ID is generated through the system UUID.
  realTimeLogCollectRecord.clusterId
    string    Cluster ID.
  realTimeLogCollectRecord.indexPrefix
    string    The prefix for saving log indexes.
  realTimeLogCollectRecord.keepDays
    integer    Log retention period.
  realTimeLogCollectRecord.targetClusterId
    string    The target cluster ID for saving logs.
  realTimeLogCollectRecord.status
    string    The log real-time collection task status.
  realTimeLogCollectRecord.createAt
    integer    The time when the real-time log collection task was activated.
  realTimeLogCollectRecord.updateAt
    integer    The log real-time collection task update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logConfiguration": {
    "agency": "css_obs_agency",
    "autoEnable": false,
    "basePath": "css/log",
    "clusterId": "4213d908-f5dc-4633-8401-cfd7175fca0c",
    "id": "d455a541-597e-4846-a6be-baad0ea361b1",
    "logSwitch": true,
    "obsBucket": "css-auto-test",
    "period": "00:00 GMT+08:00",
    "updateAt": 1633663681055
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
