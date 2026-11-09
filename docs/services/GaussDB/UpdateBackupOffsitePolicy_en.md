# UpdateBackupOffsitePolicy

This API is used to configure a cross-region backup policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/offsite-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --backup_policy.destination_project_id
    required    string    body    Target project ID for the cross-region backup policy.
    
    Project ID of a tenant in a region.
    
    To obtain the value, see [Obtaining a Project ID] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/taurusdb_10_0004.html).
  --backup_policy.destination_region
    required    string    body    Destination region for the cross-region backup policy.
  --backup_policy.keep_days
    required    integer    body    Backup retention days.
    
    Value range: 1–1825.
  --backup_policy.open_auto_backup
    required    boolean    body    Whether to enable cross-region full backup.
    - **true**: Cross-region full backup is enabled.
    - **false**: Cross-region full backup is disabled.
  --backup_policy.open_incremental_backup
    required    boolean    body    Whether to enable cross-region incremental backup.
    - **true**: Cross-region incremental backup is enabled. This function can only be enabled when **open_auto_backup** is enabled.
    - **false**: Cross-region incremental backup is disabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateBackupOffsitePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateBackupOffsitePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "destination_project_id": "string",
      "destination_region": "string",
      "keep_days": 0,
      "open_auto_backup": true,
      "open_incremental_backup": true
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB UpdateBackupOffsitePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
